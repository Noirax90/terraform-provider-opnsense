package netbird

import (
	"context"
	"fmt"
	"sort"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &statusDataSource{}
var _ datasource.DataSourceWithConfigure = &statusDataSource{}

func newStatusDataSource() datasource.DataSource { return &statusDataSource{} }

// statusDataSource is opnsense_netbird_status: read-only, what the NetBird
// daemon reports right now.
type statusDataSource struct {
	client opnsense.Client
}

type statusPeerModel struct {
	FQDN           string `tfsdk:"fqdn"`
	NetbirdIP      string `tfsdk:"netbird_ip"`
	Status         string `tfsdk:"status"`
	ConnectionType string `tfsdk:"connection_type"`
}

type statusModel struct {
	Running               bool              `tfsdk:"running"`
	DaemonStatus          string            `tfsdk:"daemon_status"`
	DaemonVersion         string            `tfsdk:"daemon_version"`
	ManagementURL         string            `tfsdk:"management_url"`
	ManagementConnected   bool              `tfsdk:"management_connected"`
	SignalURL             string            `tfsdk:"signal_url"`
	SignalConnected       bool              `tfsdk:"signal_connected"`
	RelaysTotal           int64             `tfsdk:"relays_total"`
	RelaysAvailable       int64             `tfsdk:"relays_available"`
	NetbirdIP             string            `tfsdk:"netbird_ip"`
	FQDN                  string            `tfsdk:"fqdn"`
	WireguardPort         int64             `tfsdk:"wireguard_port"`
	Networks              []string          `tfsdk:"networks"`
	QuantumResistance     bool              `tfsdk:"quantum_resistance"`
	LazyConnectionEnabled bool              `tfsdk:"lazy_connection_enabled"`
	PeersTotal            int64             `tfsdk:"peers_total"`
	PeersConnected        int64             `tfsdk:"peers_connected"`
	Peers                 []statusPeerModel `tfsdk:"peers"`
}

func (d *statusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_netbird_status"
}

func (d *statusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, MarkdownDescription: desc}
	}
	boolean := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Computed: true, MarkdownDescription: desc}
	}
	num := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{Computed: true, MarkdownDescription: desc}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "The NetBird status of the firewall (VPN > NetBird > Status), as the daemon reports it when read. " +
			"Requires the `os-netbird` plugin. With the service stopped every attribute is empty and `running` is false.",
		Attributes: map[string]schema.Attribute{
			"running":                 boolean("Whether the daemon reports itself `Connected`."),
			"daemon_status":           str("The daemon's status, e.g. `Connected`, `NeedsLogin`; empty while the service is not running."),
			"daemon_version":          str("The daemon's version."),
			"management_url":          str("The management server it talks to."),
			"management_connected":    boolean("Whether it is connected to the management server."),
			"signal_url":              str("The signal server it talks to."),
			"signal_connected":        boolean("Whether it is connected to the signal server."),
			"relays_total":            num("Relays (STUN/TURN) it knows of."),
			"relays_available":        num("Relays it can reach."),
			"netbird_ip":              str("The firewall's NetBird address, with prefix length."),
			"fqdn":                    str("The firewall's NetBird DNS name."),
			"wireguard_port":          num("The WireGuard port in use."),
			"networks":                schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "Networks routed through NetBird."},
			"quantum_resistance":      boolean("Whether Rosenpass is in use."),
			"lazy_connection_enabled": boolean("Whether peers connect only on demand - `peers_connected` stays low until traffic flows."),
			"peers_total":             num("Peers known to the daemon."),
			"peers_connected":         num("Peers connected right now."),
			"peers": schema.ListNestedAttribute{Computed: true, MarkdownDescription: "The peers, by FQDN.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"fqdn":            str("The peer's NetBird DNS name."),
					"netbird_ip":      str("The peer's NetBird address."),
					"status":          str("`Connected`, `Idle`, `Connecting`, ..."),
					"connection_type": str("`P2P`, `Relayed`, or `-` when not connected."),
				}}},
		},
	}
}

func (d *statusDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}
	d.client = opnsense.NewClient(apiClient)
}

func (d *statusDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	s, err := d.client.Netbird().StatusGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read the NetBird status, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, convertStatus(s))...)
}

func convertStatus(s *netbird.Status) *statusModel {
	m := &statusModel{
		Running:               s.DaemonStatus == "Connected",
		DaemonStatus:          s.DaemonStatus,
		DaemonVersion:         s.DaemonVersion,
		ManagementURL:         s.Management.URL,
		ManagementConnected:   s.Management.Connected,
		SignalURL:             s.Signal.URL,
		SignalConnected:       s.Signal.Connected,
		RelaysTotal:           int64(s.Relays.Total),
		RelaysAvailable:       int64(s.Relays.Available),
		NetbirdIP:             s.NetbirdIP,
		FQDN:                  s.FQDN,
		WireguardPort:         int64(s.WireguardPort),
		Networks:              s.Networks,
		QuantumResistance:     s.QuantumResistance,
		LazyConnectionEnabled: s.LazyConnectionEnabled,
		PeersTotal:            int64(s.Peers.Total),
		PeersConnected:        int64(s.Peers.Connected),
		Peers:                 []statusPeerModel{},
	}
	if m.Networks == nil {
		m.Networks = []string{}
	}
	for _, p := range s.Peers.Details {
		m.Peers = append(m.Peers, statusPeerModel{FQDN: p.FQDN, NetbirdIP: p.NetbirdIP, Status: p.Status, ConnectionType: p.ConnectionType})
	}
	sort.Slice(m.Peers, func(i, j int) bool { return m.Peers[i].FQDN < m.Peers[j].FQDN })
	return m
}
