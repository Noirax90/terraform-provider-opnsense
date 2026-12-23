package netbird_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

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
				Config: testAccNetbirdSettingsConfig(51888, "203.0.113.7", false, true, true, false, false, true, "debug"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "wireguard_port", "51888"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "ip_mapping", "203.0.113.7"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "firewall_allow_config", "false"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "firewall_block_inbound", "true"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "ssh_enable_sftp", "true"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "dns_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "routing_access_lan", "false"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "rosenpass_enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "log_level", "debug"),
					resource.TestCheckResourceAttrPair("data.opnsense_netbird_settings.test", "wireguard_port", "opnsense_netbird_settings.test", "wireguard_port"),
					resource.TestCheckResourceAttrPair("data.opnsense_netbird_settings.test", "log_level", "opnsense_netbird_settings.test", "log_level"),
				),
			},
			{
				Config: testAccNetbirdSettingsConfig(51820, "", true, false, false, true, true, false, "info"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "wireguard_port", "51820"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "ip_mapping", ""),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "log_level", "info"),
					resource.TestCheckResourceAttr("opnsense_netbird_settings.test", "rosenpass_enabled", "false"),
				),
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

func testAccNetbirdSettingsConfig(port int, ipMap string, allowConfig, blockInbound, sftp, dns, accessLan, rosenpass bool, logLevel string) string {
	return fmt.Sprintf(`
resource "opnsense_netbird_settings" "test" {
  enabled                = false
  wireguard_port         = %d
  ip_mapping             = %q
  firewall_allow_config  = %t
  firewall_block_inbound = %t
  ssh_enable_sftp        = %t
  dns_enabled            = %t
  routing_access_lan     = %t
  rosenpass_enabled      = %t
  log_level              = %q
}

data "opnsense_netbird_settings" "test" {
  depends_on = [opnsense_netbird_settings.test]
}
`, port, ipMap, allowConfig, blockInbound, sftp, dns, accessLan, rosenpass, logLevel)
}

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
