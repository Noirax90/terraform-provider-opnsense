package netbird_test

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckStoredSetupKey checks the setup key OPNsense holds, past the
// provider. OPNsense never returns it, only a mask (%setupKey) of its first
// five characters, so that prefix is what can be compared.
func testAccCheckStoredSetupKey(wantPrefix string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api/netbird/authentication/get", nil)
		if err != nil {
			return err
		}
		req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
		client := &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
		}}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			Authentication map[string]string `json:"authentication"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return err
		}
		if masked := out.Authentication["%setupKey"]; !strings.HasPrefix(masked, wantPrefix) {
			return fmt.Errorf("OPNsense holds a setup key masked %q, want one starting %q", masked, wantPrefix)
		}
		return nil
	}
}

func netbirdPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-netbird", "/api/netbird/settings/get")
}

// NetBird stays disabled throughout: enabled, it would try to reach a real
// management server. One setting per section changes, then the plugin
// defaults go back.
func TestAccNetbirdSettingsResource(t *testing.T) {
	netbirdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_netbird_settings" "test" {}`,
				ResourceName:       "opnsense_netbird_settings.test",
				ImportState:        true,
				ImportStateId:      "netbird_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccNetbirdSettingsConfig(netbirdChanged),
				Check:  testAccCheckNetbirdSettings(netbirdChanged),
			},
			{
				Config: testAccNetbirdSettingsConfig(netbirdDefaults),
				Check:  testAccCheckNetbirdSettings(netbirdDefaults),
			},
		},
	})
}

func TestAccNetbirdSettingsResource_CreateBlocked(t *testing.T) {
	netbirdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_netbird_settings" "test" {}`,
			ExpectError: regexp.MustCompile("Import Required"),
		}},
	})
}

func TestAccNetbirdSettingsResource_BadLogLevel(t *testing.T) {
	netbirdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_netbird_settings" "test" { log_level = "verbose" }`,
			ExpectError: regexp.MustCompile(`value must be one of`),
		}},
	})
}

type netbirdSettings struct {
	port                                                            int
	ipMap, logLevel                                                 string
	allowConfig, blockInbound, sshEnabled, sshRoot, sshSFTP         bool
	sshLocalFwd, sshRemoteFwd, sshAuth, dns, accessLan              bool
	acceptClientRoutes, acceptServerRoutes, rosenpass, rpPermissive bool
}

// Every attribute but enabled, which stays false (see the test above).
func testAccNetbirdSettingsConfig(v netbirdSettings) string {
	return fmt.Sprintf(`
resource "opnsense_netbird_settings" "test" {
  enabled                      = false
  wireguard_port               = %d
  ip_mapping                   = %q
  firewall_allow_config        = %t
  firewall_block_inbound       = %t
  ssh_enabled                  = %t
  ssh_enable_root              = %t
  ssh_enable_sftp              = %t
  ssh_local_port_forwarding    = %t
  ssh_remote_port_forwarding   = %t
  ssh_enable_auth              = %t
  dns_enabled                  = %t
  routing_access_lan           = %t
  routing_accept_client_routes = %t
  routing_accept_server_routes = %t
  rosenpass_enabled            = %t
  rosenpass_permissive         = %t
  log_level                    = %q
}

data "opnsense_netbird_settings" "test" {
  depends_on = [opnsense_netbird_settings.test]
}
`, v.port, v.ipMap, v.allowConfig, v.blockInbound, v.sshEnabled, v.sshRoot, v.sshSFTP, v.sshLocalFwd, v.sshRemoteFwd,
		v.sshAuth, v.dns, v.accessLan, v.acceptClientRoutes, v.acceptServerRoutes, v.rosenpass, v.rpPermissive, v.logLevel)
}

// testAccCheckNetbirdSettings checks every attribute against v.
func testAccCheckNetbirdSettings(v netbirdSettings) resource.TestCheckFunc {
	r := "opnsense_netbird_settings.test"
	b := func(x bool) string { return fmt.Sprintf("%t", x) }
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(r, "enabled", "false"),
		resource.TestCheckResourceAttr(r, "wireguard_port", fmt.Sprintf("%d", v.port)),
		resource.TestCheckResourceAttr(r, "ip_mapping", v.ipMap),
		resource.TestCheckResourceAttr(r, "firewall_allow_config", b(v.allowConfig)),
		resource.TestCheckResourceAttr(r, "firewall_block_inbound", b(v.blockInbound)),
		resource.TestCheckResourceAttr(r, "ssh_enabled", b(v.sshEnabled)),
		resource.TestCheckResourceAttr(r, "ssh_enable_root", b(v.sshRoot)),
		resource.TestCheckResourceAttr(r, "ssh_enable_sftp", b(v.sshSFTP)),
		resource.TestCheckResourceAttr(r, "ssh_local_port_forwarding", b(v.sshLocalFwd)),
		resource.TestCheckResourceAttr(r, "ssh_remote_port_forwarding", b(v.sshRemoteFwd)),
		resource.TestCheckResourceAttr(r, "ssh_enable_auth", b(v.sshAuth)),
		resource.TestCheckResourceAttr(r, "dns_enabled", b(v.dns)),
		resource.TestCheckResourceAttr(r, "routing_access_lan", b(v.accessLan)),
		resource.TestCheckResourceAttr(r, "routing_accept_client_routes", b(v.acceptClientRoutes)),
		resource.TestCheckResourceAttr(r, "routing_accept_server_routes", b(v.acceptServerRoutes)),
		resource.TestCheckResourceAttr(r, "rosenpass_enabled", b(v.rosenpass)),
		resource.TestCheckResourceAttr(r, "rosenpass_permissive", b(v.rpPermissive)),
		resource.TestCheckResourceAttr(r, "log_level", v.logLevel),
		resource.TestCheckResourceAttrPair("data."+r, "wireguard_port", r, "wireguard_port"),
		resource.TestCheckResourceAttrPair("data."+r, "ssh_enable_root", r, "ssh_enable_root"),
		resource.TestCheckResourceAttrPair("data."+r, "log_level", r, "log_level"),
	)
}

// Every boolean the opposite of the plugin's default, then the defaults back.
var (
	netbirdChanged = netbirdSettings{port: 51888, ipMap: "203.0.113.7", logLevel: "debug",
		allowConfig: false, blockInbound: true, sshEnabled: true, sshRoot: true, sshSFTP: true,
		sshLocalFwd: true, sshRemoteFwd: true, sshAuth: false, dns: false, accessLan: false,
		acceptClientRoutes: false, acceptServerRoutes: false, rosenpass: true, rpPermissive: true}
	netbirdDefaults = netbirdSettings{port: 51820, ipMap: "", logLevel: "info",
		allowConfig: true, blockInbound: false, sshEnabled: false, sshRoot: false, sshSFTP: false,
		sshLocalFwd: false, sshRemoteFwd: false, sshAuth: true, dns: true, accessLan: true,
		acceptClientRoutes: true, acceptServerRoutes: true, rosenpass: false, rpPermissive: false}
)

// The setup key is write-only in OPNsense itself: get returns it empty. Set,
// it stays in state as configured, and the plan after each apply is empty.
func TestAccNetbirdAuthenticationResource(t *testing.T) {
	netbirdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_netbird_authentication" "test" {}`,
				ResourceName:       "opnsense_netbird_authentication.test",
				ImportState:        true,
				ImportStateId:      "netbird_authentication",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_netbird_authentication" "test" {
  management_url = "https://nb.example.test"
  setup_key      = "A1B2C3D4-0000-1111-2222-333333333333"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_netbird_authentication.test", "management_url", "https://nb.example.test"),
					resource.TestCheckResourceAttr("opnsense_netbird_authentication.test", "setup_key", "A1B2C3D4-0000-1111-2222-333333333333"),
					testAccCheckStoredSetupKey("A1B2C"),
				),
			},
			{
				// A different key replaces the stored one.
				Config: `
resource "opnsense_netbird_authentication" "test" {
  management_url = "https://nb.example.test"
  setup_key      = "B2C3D4E5-4444-5555-6666-777777777777"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_netbird_authentication.test", "setup_key", "B2C3D4E5-4444-5555-6666-777777777777"),
					testAccCheckStoredSetupKey("B2C3D"),
				),
			},
			{
				Config: `
resource "opnsense_netbird_authentication" "test" {
  management_url = "https://api.netbird.io"
}

data "opnsense_netbird_authentication" "test" {
  depends_on = [opnsense_netbird_authentication.test]
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_netbird_authentication.test", "management_url", "https://api.netbird.io"),
					resource.TestCheckNoResourceAttr("opnsense_netbird_authentication.test", "setup_key"),
					resource.TestCheckResourceAttrPair("data.opnsense_netbird_authentication.test", "management_url", "opnsense_netbird_authentication.test", "management_url"),
					// Unset in the configuration: not sent, so the stored key stays.
					testAccCheckStoredSetupKey("B2C3D"),
				),
			},
		},
	})
}

func TestAccNetbirdAuthenticationResource_BadSetupKey(t *testing.T) {
	netbirdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_netbird_authentication" "test" { setup_key = "not-a-setup-key" }`,
			ExpectError: regexp.MustCompile(`must be a NetBird setup key`),
		}},
	})
}

// The status data source only reads: run on its own (-run Status) it can be
// pointed at a real firewall. In CI NetBird is stopped; either way the
// attributes have to agree with each other.
func TestAccNetbirdStatusDataSource(t *testing.T) {
	netbirdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "opnsense_netbird_status" "test" {}`,
			Check: func(s *terraform.State) error {
				rs, ok := s.RootModule().Resources["data.opnsense_netbird_status.test"]
				if !ok {
					return fmt.Errorf("data source not in state")
				}
				a := rs.Primary.Attributes
				running := a["daemon_status"] == "Connected"
				if a["running"] != fmt.Sprintf("%t", running) {
					return fmt.Errorf("running = %s with daemon_status %q", a["running"], a["daemon_status"])
				}
				if running && (a["management_url"] == "" || a["netbird_ip"] == "" || a["wireguard_port"] == "0") {
					return fmt.Errorf("connected, but management %q, ip %q, port %s", a["management_url"], a["netbird_ip"], a["wireguard_port"])
				}
				if a["daemon_status"] == "" && (a["peers_total"] != "0" || a["peers.#"] != "0") {
					return fmt.Errorf("no daemon status, but %s peers", a["peers_total"])
				}
				t.Logf("daemon %q, management %s, %s/%s peers connected", a["daemon_status"], a["management_connected"], a["peers_connected"], a["peers_total"])
				return nil
			},
		}},
	})
}
