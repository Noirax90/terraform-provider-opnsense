package tailscale

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// authenticationDefinition is opnsense_tailscale_authentication, a singleton.
var authenticationDefinition = generic.Definition[tailscale.Authentication, authenticationResourceModel]{
	ServiceName: "tailscale",
	TypeName:    "authentication",

	ResourceSchema:   authenticationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(authenticationResourceSchema()),

	FromModel: convertAuthenticationSchemaToStruct,
	ToModel:   convertAuthenticationStructToSchema,

	GetID: func(*authenticationResourceModel) types.String { return types.StringValue(authenticationID) },
	SetID: func(m *authenticationResourceModel, id types.String) { m.Id = id },

	MergeWriteOnly: func(prior, read *authenticationResourceModel) {
		if prior != nil {
			read.PreAuthKey = prior.PreAuthKey
		}
	},

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*tailscale.Authentication, error) {
		result, err := c.Tailscale().AuthenticationGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Authentication, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, a *tailscale.Authentication) error {
		res, err := c.Tailscale().AuthenticationSet(ctx, a)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Tailscale authentication: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Tailscale().Client().ReconfigureService(ctx, reconfigureEndpoint)
	},
}
