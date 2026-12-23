package netbird

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/netbird"
)

func TestConvertStatusConnected(t *testing.T) {
	s := &netbird.Status{DaemonStatus: "Connected", WireguardPort: 51820, Networks: []string{"192.0.2.0/24"}}
	s.Management.Connected = true
	s.Relays.Total, s.Relays.Available = 2, 1
	s.Peers.Total, s.Peers.Connected = 2, 1
	s.Peers.Details = []netbird.StatusPeer{{FQDN: "nas.nb.example.test", Status: "Connected"}, {FQDN: "laptop.nb.example.test", Status: "Idle"}}
	m := convertStatus(s)
	if !m.Running || !m.ManagementConnected || m.WireguardPort != 51820 || m.RelaysAvailable != 1 || m.PeersConnected != 1 {
		t.Fatalf("top level: %+v", m)
	}
	if len(m.Peers) != 2 || m.Peers[0].FQDN != "laptop.nb.example.test" {
		t.Fatalf("peers not sorted by FQDN: %+v", m.Peers)
	}
}

func TestConvertStatusStopped(t *testing.T) {
	m := convertStatus(&netbird.Status{})
	if m.Running || m.DaemonStatus != "" || m.Peers == nil || m.Networks == nil {
		t.Fatalf("stopped: %+v", m)
	}
}
