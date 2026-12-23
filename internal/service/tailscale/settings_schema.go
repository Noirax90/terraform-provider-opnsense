package tailscale

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "tailscale_settings"

type settingsResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	LoginTimeout       types.Int64  `tfsdk:"login_timeout"`
	ListenPort         types.Int64  `tfsdk:"listen_port"`
	AcceptDNS          types.Bool   `tfsdk:"accept_dns"`
	AdvertiseExitNode  types.Bool   `tfsdk:"advertise_exit_node"`
	UseExitNode        types.String `tfsdk:"use_exit_node"`
	AcceptSubnetRoutes types.Bool   `tfsdk:"accept_subnet_routes"`
	EnableSSH          types.Bool   `tfsdk:"enable_ssh"`
	DisableSNAT        types.Bool   `tfsdk:"disable_snat"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Tailscale settings (VPN > Tailscale > Settings). Requires the `os-tailscale` plugin. " +
			"The advertised subnets are `opnsense_tailscale_subnet` resources. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":              keepBool("Enable Tailscale."),
			"login_timeout":        keepInt64("Seconds to wait for the login to the control server."),
			"listen_port":          keepInt64("UDP port Tailscale listens on (`41641` by default)."),
			"accept_dns":           keepBool("Accept the DNS configuration from the control server."),
			"advertise_exit_node":  keepBool("Offer this firewall as an exit node."),
			"use_exit_node":        keepString("Tailscale IP of the exit node to route through; empty for none."),
			"accept_subnet_routes": keepBool("Accept subnet routes advertised by other nodes."),
			"enable_ssh":           keepBool("Run Tailscale SSH on this firewall."),
			"disable_snat":         keepBool("Disable source NAT for traffic to advertised subnets."),
			"id":                   idAttribute("Always `" + settingsID + "`."),
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*tailscale.Settings, error) {
	return &tailscale.Settings{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		LoginTimeout:       tools.Int64ToString(d.LoginTimeout.ValueInt64()),
		ListenPort:         tools.Int64ToString(d.ListenPort.ValueInt64()),
		AcceptDNS:          tools.BoolToString(d.AcceptDNS.ValueBool()),
		AdvertiseExitNode:  tools.BoolToString(d.AdvertiseExitNode.ValueBool()),
		UseExitNode:        api.SelectedMap(d.UseExitNode.ValueString()),
		AcceptSubnetRoutes: tools.BoolToString(d.AcceptSubnetRoutes.ValueBool()),
		EnableSSH:          tools.BoolToString(d.EnableSSH.ValueBool()),
		DisableSNAT:        tools.BoolToString(d.DisableSNAT.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *tailscale.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		LoginTimeout:       types.Int64Value(tools.StringToInt64(d.LoginTimeout)),
		ListenPort:         types.Int64Value(tools.StringToInt64(d.ListenPort)),
		AcceptDNS:          types.BoolValue(tools.StringToBool(d.AcceptDNS)),
		AdvertiseExitNode:  types.BoolValue(tools.StringToBool(d.AdvertiseExitNode)),
		UseExitNode:        types.StringValue(d.UseExitNode.String()),
		AcceptSubnetRoutes: types.BoolValue(tools.StringToBool(d.AcceptSubnetRoutes)),
		EnableSSH:          types.BoolValue(tools.StringToBool(d.EnableSSH)),
		DisableSNAT:        types.BoolValue(tools.StringToBool(d.DisableSNAT)),
		Id:                 types.StringValue(settingsID),
	}, nil
}
