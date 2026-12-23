package tailscale

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/tailscale"
)

func TestConvertStatusRunning(t *testing.T) {
	m := convertStatus(&tailscale.Status{
		BackendState: "Running", TailscaleIPs: []string{"100.64.0.10"},
		CurrentTailnet: tailscale.StatusTailnet{Name: "example.test", MagicDNSEnabled: true},
		Self:           tailscale.StatusPeer{HostName: "fw", PrimaryRoutes: []string{"192.0.2.0/24"}, ExitNodeOption: true},
		Peer: tailscale.StatusPeers{
			"nodekey:c": {HostName: "nas", DNSName: "nas-2.ts.example.test."},
			"nodekey:a": {HostName: "laptop"},
			"nodekey:b": {HostName: "nas", DNSName: "nas.ts.example.test."},
		},
	})
	if !m.Running || m.TailnetName != "example.test" || !m.MagicDNSEnabled || m.Self.HostName != "fw" || !m.Self.ExitNodeOption {
		t.Fatalf("top level: %+v", m)
	}
	got := []string{}
	for _, p := range m.Peers {
		got = append(got, p.HostName+"/"+p.DNSName)
	}
	want := "laptop/ nas/nas-2.ts.example.test. nas/nas.ts.example.test."
	if s := join(got); s != want {
		t.Fatalf("peers in order %q, want %q", s, want)
	}
	if m.Peers[0].TailscaleIPs == nil || m.Peers[0].PrimaryRoutes == nil {
		t.Fatal("absent lists should be empty, not nil")
	}
}

func TestConvertStatusStopped(t *testing.T) {
	m := convertStatus(&tailscale.Status{Error: "Unable to determine Tailscale status, is the service running?"})
	if m.Running || m.Error == "" || len(m.Peers) != 0 || m.Peers == nil || m.TailscaleIPs == nil {
		t.Fatalf("stopped: %+v", m)
	}
}

func join(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += " "
		}
		out += x
	}
	return out
}
