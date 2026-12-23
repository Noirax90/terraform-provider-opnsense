package tailscale

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// subnetDefinition is opnsense_tailscale_subnet. The client applies each add,
// update and delete with /tailscale/service/reconfigure.
var subnetDefinition = generic.Definition[tailscale.Subnet, subnetResourceModel]{
	ServiceName: "tailscale",
	TypeName:    "subnet",

	ResourceSchema:   subnetResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(subnetResourceSchema(), "id"),

	FromModel: convertSubnetSchemaToStruct,
	ToModel:   convertSubnetStructToSchema,

	GetID: func(m *subnetResourceModel) types.String { return m.Id },
	SetID: func(m *subnetResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *tailscale.Subnet) (string, error) {
		return c.Tailscale().AddSubnet(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*tailscale.Subnet, error) {
		return c.Tailscale().GetSubnet(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *tailscale.Subnet) error {
		return c.Tailscale().UpdateSubnet(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Tailscale().DeleteSubnet(ctx, id)
	},
}
