package ignite3

import (
	"github.com/GHKyle/ignite3-go-client/binary/errors"
)

// The Cache API does not exist in Apache Ignite 3: caches were replaced by tables and the thin
// client protocol only exposes the Table and SQL operations. The methods below are still declared
// on the Client interface, so they must have an implementation - without one the client struct
// used to satisfy the interface through an embedded nil Client value and every call panicked with
// a nil pointer dereference. They now return an explicit error so that a caller gets a diagnosable
// failure instead of a panic.
//
// Use GetTableByName / TableUpsertAll / TableDeleteAll for the Ignite 3 equivalents.

// errCacheAPIUnsupported is returned by every Cache* method of the client.
func errCacheAPIUnsupported(op string) error {
	return errors.Errorf("%s is not supported: Ignite 3 has no Cache API, use the Table or SQL operations instead", op)
}

func (c *client) CacheCreateWithName(cache string) error {
	return errCacheAPIUnsupported("CacheCreateWithName")
}

func (c *client) CacheGetOrCreateWithName(cache string) error {
	return errCacheAPIUnsupported("CacheGetOrCreateWithName")
}

func (c *client) CacheGetNames() ([]string, error) {
	return nil, errCacheAPIUnsupported("CacheGetNames")
}

func (c *client) CacheDestroy(cache string) error {
	return errCacheAPIUnsupported("CacheDestroy")
}

func (c *client) CacheGet(cache string, binary bool, key interface{}) (interface{}, error) {
	return nil, errCacheAPIUnsupported("CacheGet")
}

func (c *client) CacheGetAll(cache string, binary bool, keys []interface{}) (map[interface{}]interface{}, error) {
	return nil, errCacheAPIUnsupported("CacheGetAll")
}

func (c *client) CachePut(cache string, binary bool, key interface{}, value interface{}) error {
	return errCacheAPIUnsupported("CachePut")
}

func (c *client) CachePutAll(cache string, binary bool, data map[interface{}]interface{}) error {
	return errCacheAPIUnsupported("CachePutAll")
}

func (c *client) CacheContainsKey(cache string, binary bool, key interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CacheContainsKey")
}

func (c *client) CacheContainsKeys(cache string, binary bool, keys []interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CacheContainsKeys")
}

func (c *client) CacheGetAndPut(cache string, binary bool, key interface{}, value interface{}) (interface{}, error) {
	return nil, errCacheAPIUnsupported("CacheGetAndPut")
}

func (c *client) CacheGetAndReplace(cache string, binary bool, key interface{}, value interface{}) (interface{}, error) {
	return nil, errCacheAPIUnsupported("CacheGetAndReplace")
}

func (c *client) CacheGetAndRemove(cache string, binary bool, key interface{}) (interface{}, error) {
	return nil, errCacheAPIUnsupported("CacheGetAndRemove")
}

func (c *client) CachePutIfAbsent(cache string, binary bool, key interface{}, value interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CachePutIfAbsent")
}

func (c *client) CacheGetAndPutIfAbsent(cache string, binary bool, key interface{}, value interface{}) (interface{}, error) {
	return nil, errCacheAPIUnsupported("CacheGetAndPutIfAbsent")
}

func (c *client) CacheReplace(cache string, binary bool, key interface{}, value interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CacheReplace")
}

func (c *client) CacheReplaceIfEquals(cache string, binary bool, key interface{}, valueCompare interface{}, valueNew interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CacheReplaceIfEquals")
}

func (c *client) CacheClear(cache string, binary bool) error {
	return errCacheAPIUnsupported("CacheClear")
}

func (c *client) CacheClearKey(cache string, binary bool, key interface{}) error {
	return errCacheAPIUnsupported("CacheClearKey")
}

func (c *client) CacheClearKeys(cache string, binary bool, keys []interface{}) error {
	return errCacheAPIUnsupported("CacheClearKeys")
}

func (c *client) CacheRemoveKey(cache string, binary bool, key interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CacheRemoveKey")
}

func (c *client) CacheRemoveIfEquals(cache string, binary bool, key interface{}, value interface{}) (bool, error) {
	return false, errCacheAPIUnsupported("CacheRemoveIfEquals")
}

func (c *client) CacheGetSize(cache string, binary bool, modes []byte) (int64, error) {
	return 0, errCacheAPIUnsupported("CacheGetSize")
}

func (c *client) CacheRemoveKeys(cache string, binary bool, keys []interface{}) error {
	return errCacheAPIUnsupported("CacheRemoveKeys")
}

func (c *client) CacheRemoveAll(cache string, binary bool) error {
	return errCacheAPIUnsupported("CacheRemoveAll")
}
