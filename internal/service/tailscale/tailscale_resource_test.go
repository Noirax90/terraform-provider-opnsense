package tailscale_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func tailscalePreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-tailscale", "/api/tailscale/settings/get")
}

// Tailscale stays disabled throughout: enabled, it would try to log in to a
// real control server. The last step puts the plugin defaults back.
func TestAccTailscaleSettingsResource(t *testing.T) {
	tailscalePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_tailscale_settings" "test" {}`,
				ResourceName:       "opnsense_tailscale_settings.test",
				ImportState:        true,
				ImportStateId:      "tailscale_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccTailscaleSettingsConfig(17, 41642, false, true, true, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "login_timeout", "17"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "listen_port", "41642"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "accept_dns", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "advertise_exit_node", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "accept_subnet_routes", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "disable_snat", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "use_exit_node", ""),
					resource.TestCheckResourceAttrPair("data.opnsense_tailscale_settings.test", "listen_port", "opnsense_tailscale_settings.test", "listen_port"),
					resource.TestCheckResourceAttrPair("data.opnsense_tailscale_settings.test", "id", "opnsense_tailscale_settings.test", "id"),
				),
			},
			{
				Config: testAccTailscaleSettingsConfig(10, 41641, true, false, false, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "login_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "listen_port", "41641"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "accept_dns", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "advertise_exit_node", "false"),
				),
			},
		},
	})
}

func TestAccTailscaleSettingsResource_CreateBlocked(t *testing.T) {
	tailscalePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_tailscale_settings" "test" {}`,
			ExpectError: regexp.MustCompile("Import Required"),
		}},
	})
}

func testAccTailscaleSettingsConfig(timeout, port int, acceptDNS, exitNode, acceptRoutes, disableSNAT bool) string {
	return fmt.Sprintf(`
resource "opnsense_tailscale_settings" "test" {
  enabled              = false
  login_timeout        = %d
  listen_port          = %d
  accept_dns           = %t
  advertise_exit_node  = %t
  accept_subnet_routes = %t
  disable_snat         = %t
}

data "opnsense_tailscale_settings" "test" {
  depends_on = [opnsense_tailscale_settings.test]
}
`, timeout, port, acceptDNS, exitNode, acceptRoutes, disableSNAT)
}

// The pre-auth key is write-only: set, kept in state as configured, and the
// plan after each apply is empty although OPNsense is not asked for it.
func TestAccTailscaleAuthenticationResource(t *testing.T) {
	tailscalePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_tailscale_authentication" "test" {}`,
				ResourceName:       "opnsense_tailscale_authentication.test",
				ImportState:        true,
				ImportStateId:      "tailscale_authentication",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_tailscale_authentication" "test" {
  login_server = "https://hs.example.test"
  pre_auth_key = "tskey-auth-acctest-0123456789"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_authentication.test", "login_server", "https://hs.example.test"),
					resource.TestCheckResourceAttr("opnsense_tailscale_authentication.test", "pre_auth_key", "tskey-auth-acctest-0123456789"),
				),
			},
			{
				Config: `
resource "opnsense_tailscale_authentication" "test" {
  login_server = "https://controlplane.tailscale.com"
}

data "opnsense_tailscale_authentication" "test" {
  depends_on = [opnsense_tailscale_authentication.test]
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_authentication.test", "login_server", "https://controlplane.tailscale.com"),
					resource.TestCheckNoResourceAttr("opnsense_tailscale_authentication.test", "pre_auth_key"),
					resource.TestCheckNoResourceAttr("data.opnsense_tailscale_authentication.test", "pre_auth_key"),
				),
			},
		},
	})
}

func TestAccTailscaleSubnetResource(t *testing.T) {
	tailscalePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTailscaleSubnetConfig("10.123.0.0/24", "acctest"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_subnet.test", "subnet", "10.123.0.0/24"),
					resource.TestCheckResourceAttr("opnsense_tailscale_subnet.test", "description", "acctest"),
					resource.TestCheckResourceAttrSet("opnsense_tailscale_subnet.test", "id"),
					resource.TestCheckResourceAttrPair("data.opnsense_tailscale_subnet.test", "subnet", "opnsense_tailscale_subnet.test", "subnet"),
				),
			},
			{
				ResourceName:      "opnsense_tailscale_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTailscaleSubnetConfig("10.124.0.0/16", "acctest, updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_subnet.test", "subnet", "10.124.0.0/16"),
					resource.TestCheckResourceAttr("opnsense_tailscale_subnet.test", "description", "acctest, updated"),
				),
			},
			{
				Config: `
resource "opnsense_tailscale_subnet" "test" {
  subnet = "10.124.0.0/16"
}`,
				Check: resource.TestCheckResourceAttr("opnsense_tailscale_subnet.test", "description", ""),
			},
		},
	})
}

func testAccTailscaleSubnetConfig(subnet, desc string) string {
	return fmt.Sprintf(`
resource "opnsense_tailscale_subnet" "test" {
  subnet      = %q
  description = %q
}

data "opnsense_tailscale_subnet" "test" {
  id = opnsense_tailscale_subnet.test.id
}
`, subnet, desc)
}
