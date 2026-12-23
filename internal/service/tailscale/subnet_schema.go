package tailscale

import (
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type subnetResourceModel struct {
	Subnet      types.String `tfsdk:"subnet"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func subnetResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A subnet this firewall advertises to the tailnet (VPN > Tailscale > Settings > Advertised Routes). " +
			"Requires the `os-tailscale` plugin.",
		Attributes: map[string]schema.Attribute{
			"subnet": schema.StringAttribute{MarkdownDescription: "The subnet in CIDR notation, e.g. `192.168.1.0/24`.", Required: true},
			"description": schema.StringAttribute{MarkdownDescription: "A description of the subnet.", Optional: true, Computed: true,
				Default: stringdefault.StaticString("")},
			"id": idAttribute("UUID of the subnet."),
		},
	}
}

func convertSubnetSchemaToStruct(d *subnetResourceModel) (*tailscale.Subnet, error) {
	return &tailscale.Subnet{Subnet: d.Subnet.ValueString(), Description: d.Description.ValueString()}, nil
}

func convertSubnetStructToSchema(d *tailscale.Subnet) (*subnetResourceModel, error) {
	return &subnetResourceModel{Subnet: types.StringValue(d.Subnet), Description: types.StringValue(d.Description)}, nil
}
