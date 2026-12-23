package netbird

import (
	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const authenticationID = "netbird_authentication"

type authenticationResourceModel struct {
	ManagementURL types.String `tfsdk:"management_url"`
	SetupKey      types.String `tfsdk:"setup_key"`

	Id types.String `tfsdk:"id"`
}

func authenticationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "NetBird authentication (VPN > NetBird > Authentication): the management server and the setup key " +
			"this firewall joins with. Requires the `os-netbird` plugin. Bringing the connection up or down (the page's " +
			"Up/Down buttons) is not part of this resource. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + authenticationID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"management_url": keepString("URL of the management server (`https://api.netbird.io` by default)."),
			"setup_key": schema.StringAttribute{
				MarkdownDescription: "Setup key to join with. OPNsense stores it write-only and never returns it, so a key " +
					"changed outside Terraform is not detected. Unset leaves the stored key alone.",
				Optional:  true,
				Sensitive: true,
			},
			"id": idAttribute("Always `" + authenticationID + "`."),
		},
	}
}

func convertAuthenticationSchemaToStruct(d *authenticationResourceModel) (*netbird.Authentication, error) {
	return &netbird.Authentication{
		ManagementURL: d.ManagementURL.ValueString(),
		SetupKey:      d.SetupKey.ValueString(),
	}, nil
}

func convertAuthenticationStructToSchema(d *netbird.Authentication) (*authenticationResourceModel, error) {
	return &authenticationResourceModel{
		ManagementURL: types.StringValue(d.ManagementURL),
		SetupKey:      types.StringNull(),
		Id:            types.StringValue(authenticationID),
	}, nil
}
