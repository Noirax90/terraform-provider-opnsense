package tailscale

import (
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const authenticationID = "tailscale_authentication"

type authenticationResourceModel struct {
	LoginServer types.String `tfsdk:"login_server"`
	PreAuthKey  types.String `tfsdk:"pre_auth_key"`

	Id types.String `tfsdk:"id"`
}

func authenticationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Tailscale authentication (VPN > Tailscale > Authentication): the control server and the key " +
			"this firewall joins with. Requires the `os-tailscale` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + authenticationID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"login_server": keepString("URL of the control server: `https://controlplane.tailscale.com`, or a Headscale server."),
			"pre_auth_key": schema.StringAttribute{
				MarkdownDescription: "Pre-auth key to join with. Write-only here: it is sent when set and never read back, " +
					"so a key changed outside Terraform is not detected. Unset leaves the stored key alone.",
				Optional:  true,
				Sensitive: true,
			},
			"id": idAttribute("Always `" + authenticationID + "`."),
		},
	}
}

func convertAuthenticationSchemaToStruct(d *authenticationResourceModel) (*tailscale.Authentication, error) {
	return &tailscale.Authentication{
		LoginServer: d.LoginServer.ValueString(),
		PreAuthKey:  d.PreAuthKey.ValueString(),
	}, nil
}

// The key OPNsense returns is not put in state; MergeWriteOnly carries the
// configured one over instead.
func convertAuthenticationStructToSchema(d *tailscale.Authentication) (*authenticationResourceModel, error) {
	return &authenticationResourceModel{
		LoginServer: types.StringValue(d.LoginServer),
		PreAuthKey:  types.StringNull(),
		Id:          types.StringValue(authenticationID),
	}, nil
}
