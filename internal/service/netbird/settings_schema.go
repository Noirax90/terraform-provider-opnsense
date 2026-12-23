package netbird

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "netbird_settings"

// OPNsense keeps these in sections (general, firewall, ssh, dns, routing,
// postquantum, syslog); here they are flat, prefixed by section where the name
// would be ambiguous.
type settingsResourceModel struct {
	Enabled                   types.Bool   `tfsdk:"enabled"`
	WireguardPort             types.Int64  `tfsdk:"wireguard_port"`
	IPMapping                 types.String `tfsdk:"ip_mapping"`
	FirewallAllowConfig       types.Bool   `tfsdk:"firewall_allow_config"`
	FirewallBlockInbound      types.Bool   `tfsdk:"firewall_block_inbound"`
	SSHEnabled                types.Bool   `tfsdk:"ssh_enabled"`
	SSHEnableRoot             types.Bool   `tfsdk:"ssh_enable_root"`
	SSHEnableSFTP             types.Bool   `tfsdk:"ssh_enable_sftp"`
	SSHLocalPortForwarding    types.Bool   `tfsdk:"ssh_local_port_forwarding"`
	SSHRemotePortForwarding   types.Bool   `tfsdk:"ssh_remote_port_forwarding"`
	SSHEnableAuth             types.Bool   `tfsdk:"ssh_enable_auth"`
	DNSEnabled                types.Bool   `tfsdk:"dns_enabled"`
	RoutingAccessLan          types.Bool   `tfsdk:"routing_access_lan"`
	RoutingAcceptClientRoutes types.Bool   `tfsdk:"routing_accept_client_routes"`
	RoutingAcceptServerRoutes types.Bool   `tfsdk:"routing_accept_server_routes"`
	RosenpassEnabled          types.Bool   `tfsdk:"rosenpass_enabled"`
	RosenpassPermissive       types.Bool   `tfsdk:"rosenpass_permissive"`
	LogLevel                  types.String `tfsdk:"log_level"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	logLevel := keepString("Log level of the NetBird client. One of `fatal`, `error`, `warn`, `info`, `debug`, `trace`.")
	logLevel.Validators = []validator.String{stringvalidator.OneOf("fatal", "error", "warn", "info", "debug", "trace")}
	return schema.Schema{
		MarkdownDescription: "NetBird settings (VPN > NetBird > Settings). Requires the `os-netbird` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                      keepBool("Enable NetBird."),
			"wireguard_port":               keepInt64("UDP port of the WireGuard interface (`51820` by default)."),
			"ip_mapping":                   keepString("Public IP mapping for NAT traversal (NetBird's `--external-ip-map`); empty for none."),
			"firewall_allow_config":        keepBool("Let NetBird manage its own firewall rules."),
			"firewall_block_inbound":       keepBool("Block inbound connections from NetBird peers to this firewall."),
			"ssh_enabled":                  keepBool("Run NetBird's SSH server on this firewall."),
			"ssh_enable_root":              keepBool("Allow root logins over NetBird SSH."),
			"ssh_enable_sftp":              keepBool("Allow SFTP over NetBird SSH."),
			"ssh_local_port_forwarding":    keepBool("Allow local port forwarding over NetBird SSH."),
			"ssh_remote_port_forwarding":   keepBool("Allow remote port forwarding over NetBird SSH."),
			"ssh_enable_auth":              keepBool("Require authentication for NetBird SSH."),
			"dns_enabled":                  keepBool("Use NetBird's DNS configuration."),
			"routing_access_lan":           keepBool("Let NetBird peers reach this firewall's networks."),
			"routing_accept_client_routes": keepBool("Accept routes advertised by NetBird clients."),
			"routing_accept_server_routes": keepBool("Accept routes pushed by the management server."),
			"rosenpass_enabled":            keepBool("Enable Rosenpass post-quantum key exchange."),
			"rosenpass_permissive":         keepBool("Allow peers without Rosenpass when it is enabled."),
			"log_level":                    logLevel,
			"id":                           idAttribute("Always `" + settingsID + "`."),
		},
	}
}

func b(v types.Bool) string { return tools.BoolToString(v.ValueBool()) }

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*netbird.Settings, error) {
	return &netbird.Settings{
		General: netbird.SettingsGeneral{
			Enable:        b(d.Enabled),
			WireguardPort: tools.Int64ToString(d.WireguardPort.ValueInt64()),
			IPMapping:     d.IPMapping.ValueString(),
		},
		Firewall: netbird.SettingsFirewall{
			AllowConfig:            b(d.FirewallAllowConfig),
			BlockInboundConnection: b(d.FirewallBlockInbound),
		},
		SSH: netbird.SettingsSSH{
			Enable:                     b(d.SSHEnabled),
			EnableRoot:                 b(d.SSHEnableRoot),
			EnableSFTP:                 b(d.SSHEnableSFTP),
			EnableLocalPortForwarding:  b(d.SSHLocalPortForwarding),
			EnableRemotePortForwarding: b(d.SSHRemotePortForwarding),
			EnableAuth:                 b(d.SSHEnableAuth),
		},
		DNS: netbird.SettingsDNS{Enable: b(d.DNSEnabled)},
		Routing: netbird.SettingsRouting{
			AccessLan:          b(d.RoutingAccessLan),
			AcceptClientRoutes: b(d.RoutingAcceptClientRoutes),
			AcceptServerRoutes: b(d.RoutingAcceptServerRoutes),
		},
		Postquantum: netbird.SettingsPostquantum{
			EnableRosenpass:     b(d.RosenpassEnabled),
			RosenpassPermissive: b(d.RosenpassPermissive),
		},
		Syslog: netbird.SettingsSyslog{LogLevel: api.SelectedMap(d.LogLevel.ValueString())},
	}, nil
}

func bv(s string) types.Bool { return types.BoolValue(tools.StringToBool(s)) }

func convertSettingsStructToSchema(d *netbird.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:                   bv(d.General.Enable),
		WireguardPort:             types.Int64Value(tools.StringToInt64(d.General.WireguardPort)),
		IPMapping:                 types.StringValue(d.General.IPMapping),
		FirewallAllowConfig:       bv(d.Firewall.AllowConfig),
		FirewallBlockInbound:      bv(d.Firewall.BlockInboundConnection),
		SSHEnabled:                bv(d.SSH.Enable),
		SSHEnableRoot:             bv(d.SSH.EnableRoot),
		SSHEnableSFTP:             bv(d.SSH.EnableSFTP),
		SSHLocalPortForwarding:    bv(d.SSH.EnableLocalPortForwarding),
		SSHRemotePortForwarding:   bv(d.SSH.EnableRemotePortForwarding),
		SSHEnableAuth:             bv(d.SSH.EnableAuth),
		DNSEnabled:                bv(d.DNS.Enable),
		RoutingAccessLan:          bv(d.Routing.AccessLan),
		RoutingAcceptClientRoutes: bv(d.Routing.AcceptClientRoutes),
		RoutingAcceptServerRoutes: bv(d.Routing.AcceptServerRoutes),
		RosenpassEnabled:          bv(d.Postquantum.EnableRosenpass),
		RosenpassPermissive:       bv(d.Postquantum.RosenpassPermissive),
		LogLevel:                  types.StringValue(d.Syslog.LogLevel.String()),
		Id:                        types.StringValue(settingsID),
	}, nil
}
