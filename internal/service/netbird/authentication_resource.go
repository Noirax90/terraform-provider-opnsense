package netbird

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// authenticationDefinition is opnsense_netbird_authentication, a singleton.
var authenticationDefinition = generic.Definition[netbird.Authentication, authenticationResourceModel]{
	ServiceName: "netbird",
	TypeName:    "authentication",

	ResourceSchema:   authenticationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(authenticationResourceSchema()),

	FromModel: convertAuthenticationSchemaToStruct,
	ToModel:   convertAuthenticationStructToSchema,

	GetID: func(*authenticationResourceModel) types.String { return types.StringValue(authenticationID) },
	SetID: func(m *authenticationResourceModel, id types.String) { m.Id = id },

	MergeWriteOnly: func(prior, read *authenticationResourceModel) {
		if prior != nil {
			read.SetupKey = prior.SetupKey
		}
	},

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*netbird.Authentication, error) {
		result, err := c.Netbird().AuthenticationGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Authentication, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, a *netbird.Authentication) error {
		res, err := c.Netbird().AuthenticationSet(ctx, a)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the NetBird authentication: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Netbird().Client().ReconfigureService(ctx, reconfigureEndpoint)
	},
}
