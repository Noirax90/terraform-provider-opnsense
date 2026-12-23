package tailscale

import (
	"context"
	"fmt"
	"sort"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

var _ datasource.DataSource = &statusDataSource{}
var _ datasource.DataSourceWithConfigure = &statusDataSource{}

func newStatusDataSource() datasource.DataSource { return &statusDataSource{} }

// statusDataSource is opnsense_tailscale_status: read-only, what tailscaled
// reports right now.
type statusDataSource struct {
	client opnsense.Client
}

type statusNodeModel struct {
	HostName       string   `tfsdk:"host_name"`
	DNSName        string   `tfsdk:"dns_name"`
	OS             string   `tfsdk:"os"`
	TailscaleIPs   []string `tfsdk:"tailscale_ips"`
	PrimaryRoutes  []string `tfsdk:"primary_routes"`
	Online         bool     `tfsdk:"online"`
	ExitNode       bool     `tfsdk:"exit_node"`
	ExitNodeOption bool     `tfsdk:"exit_node_option"`
}

type statusModel struct {
	Running         bool              `tfsdk:"running"`
	BackendState    string            `tfsdk:"backend_state"`
	Error           string            `tfsdk:"error"`
	Version         string            `tfsdk:"version"`
	TailscaleIPs    []string          `tfsdk:"tailscale_ips"`
	TailnetName     string            `tfsdk:"tailnet_name"`
	MagicDNSSuffix  string            `tfsdk:"magic_dns_suffix"`
	MagicDNSEnabled bool              `tfsdk:"magic_dns_enabled"`
	Self            statusNodeModel   `tfsdk:"self"`
	Peers           []statusNodeModel `tfsdk:"peers"`
}

func statusNodeAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"host_name":        schema.StringAttribute{Computed: true, MarkdownDescription: "Host name of the node."},
		"dns_name":         schema.StringAttribute{Computed: true, MarkdownDescription: "MagicDNS name of the node, with the trailing dot."},
		"os":               schema.StringAttribute{Computed: true, MarkdownDescription: "Operating system the node reports."},
		"tailscale_ips":    schema.ListAttribute{Computed: true, ElementType: stringType, MarkdownDescription: "The node's tailnet addresses."},
		"primary_routes":   schema.ListAttribute{Computed: true, ElementType: stringType, MarkdownDescription: "Subnet routes this node is the primary router for."},
		"online":           schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the control server sees the node online."},
		"exit_node":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether traffic currently leaves through this node."},
		"exit_node_option": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the node offers itself as an exit node."},
	}
}

func (d *statusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tailscale_status"
}

func (d *statusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The Tailscale status of the firewall (VPN > Tailscale > Status), as tailscaled reports it when read. " +
			"Requires the `os-tailscale` plugin. With the service stopped, `running` is false and `error` says why.",
		Attributes: map[string]schema.Attribute{
			"running":           schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether tailscaled is up and logged in (`backend_state` is `Running`)."},
			"backend_state":     schema.StringAttribute{Computed: true, MarkdownDescription: "tailscaled's state: `Running`, `NeedsLogin`, `Stopped`, ...; empty while the service is not running."},
			"error":             schema.StringAttribute{Computed: true, MarkdownDescription: "The plugin's message when it could not read the status, e.g. with the service stopped."},
			"version":           schema.StringAttribute{Computed: true, MarkdownDescription: "tailscaled's version."},
			"tailscale_ips":     schema.ListAttribute{Computed: true, ElementType: stringType, MarkdownDescription: "The firewall's tailnet addresses."},
			"tailnet_name":      schema.StringAttribute{Computed: true, MarkdownDescription: "Name of the tailnet."},
			"magic_dns_suffix":  schema.StringAttribute{Computed: true, MarkdownDescription: "The tailnet's MagicDNS suffix."},
			"magic_dns_enabled": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether MagicDNS is on in the tailnet."},
			"self":              schema.SingleNestedAttribute{Computed: true, Attributes: statusNodeAttributes(), MarkdownDescription: "The firewall itself."},
			"peers": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: statusNodeAttributes()},
				MarkdownDescription: "The other nodes in the tailnet, by host name and then DNS name."},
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
	s, err := d.client.Tailscale().StatusGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read the Tailscale status, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, convertStatus(s))...)
}

func convertNode(p tailscale.StatusPeer) statusNodeModel {
	return statusNodeModel{
		HostName: p.HostName, DNSName: p.DNSName, OS: p.OS,
		TailscaleIPs: nonNil(p.TailscaleIPs), PrimaryRoutes: nonNil(p.PrimaryRoutes),
		Online: p.Online, ExitNode: p.ExitNode, ExitNodeOption: p.ExitNodeOption,
	}
}

func convertStatus(s *tailscale.Status) *statusModel {
	m := &statusModel{
		Running:         s.BackendState == "Running",
		BackendState:    s.BackendState,
		Error:           s.Error,
		Version:         s.Version,
		TailscaleIPs:    nonNil(s.TailscaleIPs),
		TailnetName:     s.CurrentTailnet.Name,
		MagicDNSSuffix:  s.MagicDNSSuffix,
		MagicDNSEnabled: s.CurrentTailnet.MagicDNSEnabled,
		Self:            convertNode(s.Self),
		Peers:           []statusNodeModel{},
	}
	for _, p := range s.Peer {
		m.Peers = append(m.Peers, convertNode(p))
	}
	// tailscaled keys peers by node key; sorted, the list keeps its order.
	sort.Slice(m.Peers, func(i, j int) bool {
		if m.Peers[i].HostName != m.Peers[j].HostName {
			return m.Peers[i].HostName < m.Peers[j].HostName
		}
		return m.Peers[i].DNSName < m.Peers[j].DNSName
	})
	return m
}

// nonNil turns an absent list into an empty one, so the attribute is [] rather than null.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
