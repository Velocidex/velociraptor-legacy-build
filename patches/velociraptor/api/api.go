package api

import (
	"context"
	"sync"

	config_proto "www.velocidex.com/golang/velociraptor/config/proto"
	"www.velocidex.com/golang/velociraptor/utils"
)

type Builder struct{}

func (self *Builder) StartServer(ctx context.Context, wg *sync.WaitGroup) error {
	return utils.NotImplementedError
}

func (self *Builder) WithAPIServer(ctx context.Context, wg *sync.WaitGroup) error {
	return utils.NotImplementedError
}

func NewServerBuilder(ctx context.Context,
	config_obj *config_proto.Config,
	wg *sync.WaitGroup) (*Builder, error) {
	return nil, utils.NotImplementedError
}
