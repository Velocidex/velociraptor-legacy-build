package memcache

import (
	"context"

	config_proto "www.velocidex.com/golang/velociraptor/config/proto"
	"www.velocidex.com/golang/velociraptor/file_store/api"
	"www.velocidex.com/golang/velociraptor/utils"
)

type MemcacheFileStore struct{}

func NewMemcacheFileStore(ctx context.Context,
	config_obj *config_proto.Config) *MemcacheFileStore {
	return &MemcacheFileStore{}
}

func (self *MemcacheFileStore) ReadFile(filename api.FSPathSpec) (api.FileReader, error) {
	return nil, utils.NotImplementedError
}

// Async write - same as WriteFileWithCompletion with BackgroundWriter
func (self *MemcacheFileStore) WriteFile(filename api.FSPathSpec) (api.FileWriter, error) {
	return nil, utils.NotImplementedError
}

// Completion function will be called when the file is committed.
func (self *MemcacheFileStore) WriteFileWithCompletion(
	filename api.FSPathSpec,
	completion func()) (api.FileWriter, error) {
	return nil, utils.NotImplementedError
}

func (self *MemcacheFileStore) StatFile(filename api.FSPathSpec) (api.FileInfo, error) {
	return nil, utils.NotImplementedError
}
func (self *MemcacheFileStore) ListDirectory(dirname api.FSPathSpec) ([]api.FileInfo, error) {
	return nil, utils.NotImplementedError
}
func (self *MemcacheFileStore) Delete(filename api.FSPathSpec) error {
	return utils.NotImplementedError
}
func (self *MemcacheFileStore) Move(src, dest api.FSPathSpec) error {
	return utils.NotImplementedError
}

// Clean up any filestore connections
func (self *MemcacheFileStore) Close() error {
	return utils.NotImplementedError
}
