package v1

import (
	"context"
	"database/sql/driver"
	"fmt"
	"runtime"
	"sort"
	"time"

	"github.com/GHKyle/ignite3-go-client/binary/errors"
	ignite3 "github.com/GHKyle/ignite3-go-client/binary/v1"
	"github.com/GHKyle/ignite3-go-client/debug"
	"github.com/GHKyle/ignite3-go-client/sql/common"
)

// cursorCloseTimeout bounds the explicit close of a server cursor.
const cursorCloseTimeout = 30 * time.Second

// SQL connection struct
type conn struct {
	debugID string
	info    common.ConnInfo
	client  ignite3.Client
}

// conn must implement every driver capability it advertises at compile time. Embedding the
// driver interfaces instead would hide a missing method behind a nil field.
var (
	_ driver.Conn               = (*conn)(nil)
	_ driver.ExecerContext      = (*conn)(nil)
	_ driver.QueryerContext     = (*conn)(nil)
	_ driver.Pinger             = (*conn)(nil)
	_ driver.NamedValueChecker  = (*conn)(nil)
)

// isConnected return true if connection to the cluster is active
func (c *conn) isConnected() bool {
	return c.client != nil && c.client.Connected()
}

// resourceClose closes a resource, such as query cursor.
func (c *conn) resourceClose(ctx context.Context, id int64) error {
	if !c.isConnected() {
		return driver.ErrBadConn
	}
	return c.client.ResourceCloseContext(ctx, id)
}

// <driver.Conn>

// Prepare returns a prepared statement, bound to this connection.
func (c *conn) Prepare(query string) (driver.Stmt, error) {
	if !c.isConnected() {
		return nil, driver.ErrBadConn
	}
	return newStmt(c, query), nil
}

// Close invalidates and potentially stops any current
// prepared statements and transactions, marking this
// connection as no longer in use.
//
// Because the sql package maintains a free pool of
// connections and only calls Close when there's a surplus of
// idle connections, it shouldn't be necessary for drivers to
// do their own connection caching.
func (c *conn) Close() error {
	if c.client != nil {
		defer func() {
			c.client = nil
		}()
		return c.client.Close()
	}
	return nil
}

// Begin starts and returns a new transaction.
//
// Deprecated: Drivers should implement ConnBeginTx instead (or additionally).
func (c *conn) Begin() (driver.Tx, error) {
	return nil, errors.Errorf("Transactions are currently not supported by Ignite3 driver")
}

// </driver.Conn>

// <driver.ExecerContext>

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if !c.isConnected() {
		return nil, driver.ErrBadConn
	}

	d := ignite3.QuerySQLFieldsData{
		Schema:   c.info.Schema,
		PageSize: c.info.PageSize,
		Query:    query,
		Timeout:  c.info.Timeout,
	}
	if args != nil {
		l := len(args)
		d.QueryArgs = make([]interface{}, 0, l)
		if l > 0 {
			// sort slice
			tmp := make([]driver.NamedValue, l)
			copy(tmp, args)
			sort.Slice(tmp, func(i, j int) bool {
				return tmp[i].Ordinal < tmp[j].Ordinal
			})
			for i := 0; i < l; i++ {
				d.QueryArgs = append(d.QueryArgs, tmp[i].Value)
			}
		}
	}

	res, err := c.client.QuerySQLFieldsContext(ctx, d)
	if err != nil {
		if ctx.Err() != nil {
			// The socket was aborted by the ctx watchdog: the response stream is no longer
			// usable, so the connection must be dropped instead of returned to the pool.
			return nil, driver.ErrBadConn
		}
		return nil, errors.Wrapf(err, "failed to execute query")
	}

	if res.HasMore {
		if ctx.Err() != nil {
			// Same as above: the cursor dies with the connection, database/sql drops it.
			return nil, driver.ErrBadConn
		}
		// ResourceId is the server cursor id. ResponseId is the id of the request that produced
		// the result and closing a cursor with it leaves the server cursor open.
		if err = c.resourceClose(ctx, res.ResourceId); err != nil {
			return nil, errors.Wrapf(err, "failed to close server cursor")
		}
	}

	if res.AffectedRows > 0 {
		return newResult(res.AffectedRows)
	}

	if !res.HasRowSet {
		return driver.ResultNoRows, nil
	}

	if len(res.Rows) == 0 {
		return driver.ResultNoRows, nil
	}

	return driver.ResultNoRows, nil
}

// </driver.ExecerContext>

// <driver.Pinger>

func (c *conn) Ping(ctx context.Context) error {
	r, err := c.QueryContext(ctx, "SELECT 1", nil)
	if err != nil {
		return errors.Wrapf(err, "failed to execute ping query")
	}
	var dest [1]driver.Value
	if err = r.Next(dest[:]); err != nil {
		return errors.Wrapf(err, "failed to read ping query response")
	}
	if "1" != fmt.Sprintf("%v", dest[0]) {
		return errors.Wrapf(err, "ping query returned unexpected value: %v", dest[0])
	}
	return nil
}

// </driver.Pinger>

// <driver.QueryerContext>

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if !c.isConnected() {
		return nil, driver.ErrBadConn
	}

	d := ignite3.QuerySQLFieldsData{
		Schema:            c.info.Schema,
		PageSize:          c.info.PageSize,
		Query:             query,
		Timeout:           c.info.Timeout,
	}

	if args != nil {
		l := len(args)
		d.QueryArgs = make([]interface{}, 0, l)
		if l > 0 {
			// sort slice
			tmp := make([]driver.NamedValue, l)
			copy(tmp, args)
			sort.Slice(tmp, func(i, j int) bool {
				return tmp[i].Ordinal < tmp[j].Ordinal
			})
			for i := 0; i < l; i++ {
				d.QueryArgs = append(d.QueryArgs, tmp[i].Value)
			}
		}
	}

	r, err := c.client.QuerySQLFieldsRawContext(ctx, d)
	if err != nil {
		if ctx.Err() != nil {
			return nil, driver.ErrBadConn
		}
		return nil, errors.Wrapf(err, "failed to execute query")
	}

	return newRows(ctx, c, r)
}

// </driver.QueryerContext>

// <driver.NamedValueChecker>

func (c *conn) CheckNamedValue(val *driver.NamedValue) error {
	// Ignore and handle later
	return nil
}

// </driver.NamedValueChecker>

func (c *conn) QueryNexPageContext(ctx context.Context, cursorID int64) (*ignite3.ResponseOperation, error) {
	if !c.isConnected() {
		return nil, driver.ErrBadConn
	}
	return c.client.QuerySQLFieldsCursorGetPageRawContext(ctx, cursorID)
}

// Connect opens connection with protocol version v1
func Connect(ci common.ConnInfo) (driver.Conn, error) {
	if ci.Timeout > 0 {
		ci.ConnInfo.Dialer.Timeout = time.Duration(ci.Timeout) * time.Millisecond
	}

	client, err := ignite3.Connect(ci.ConnInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %v", err)
	}

	c := &conn{info: ci, client: client, debugID: ci.URL}
	runtime.SetFinalizer(c, connFinalizer)
	return c, nil
}

// connFinalizer is memory leak spy
func connFinalizer(c *conn) {
	if c.isConnected() {
		debug.ResourceLeakLogger.Printf("connection \"%s\" is not closed", c.debugID)
		c.Close()
	}
}
