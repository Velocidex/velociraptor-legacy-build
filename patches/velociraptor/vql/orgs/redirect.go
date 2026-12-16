package orgs

import (
	"context"

	"github.com/Velocidex/ordereddict"
	config_proto "www.velocidex.com/golang/velociraptor/config/proto"
	"www.velocidex.com/golang/vfilter"
	"www.velocidex.com/golang/vfilter/types"
)

func RedirectPluginToOrg(
	ctx context.Context,
	config_obj *config_proto.Config,
	scope vfilter.Scope,
	org_id string,
	plugin types.PluginGeneratorInterface,
	args *ordereddict.Dict,
) <-chan vfilter.Row {
   return nil
}

func RedirectFunctionToOrg(
	ctx context.Context,
	config_obj *config_proto.Config,
	scope vfilter.Scope,
	org_id string,
	function types.FunctionInterface,
	args *ordereddict.Dict,
) types.Any {
   return nil
}
