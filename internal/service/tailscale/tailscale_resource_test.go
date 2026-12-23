package tailscale_test

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func tailscalePreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-tailscale", "/api/tailscale/settings/get")
}

// testAccCheckStoredPreAuthKey reads the pre-auth key OPNsense holds, past
// the provider: the resource never reads it back, so its state alone cannot
// show that the key was sent - or that an unset key left the stored one alone.
func testAccCheckStoredPreAuthKey(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api/tailscale/authentication/get", nil)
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
			Authentication struct {
				PreAuthKey string `json:"preAuthKey"`
			} `json:"authentication"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return err
		}
		if got := out.Authentication.PreAuthKey; got != want {
			return fmt.Errorf("OPNsense holds pre-auth key %q, want %q", got, want)
		}
		return nil
	}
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
				Config: testAccTailscaleSettingsConfig(17, 41642, false, true, true, true, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "login_timeout", "17"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "listen_port", "41642"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "accept_dns", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "advertise_exit_node", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "accept_subnet_routes", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "disable_snat", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "enable_ssh", "true"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "use_exit_node", ""),
					resource.TestCheckResourceAttrPair("data.opnsense_tailscale_settings.test", "listen_port", "opnsense_tailscale_settings.test", "listen_port"),
					resource.TestCheckResourceAttrPair("data.opnsense_tailscale_settings.test", "id", "opnsense_tailscale_settings.test", "id"),
				),
			},
			{
				Config: testAccTailscaleSettingsConfig(10, 41641, true, false, false, false, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "accept_subnet_routes", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "disable_snat", "false"),
					resource.TestCheckResourceAttr("opnsense_tailscale_settings.test", "enable_ssh", "false"),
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

// use_exit_node stays empty: its options are the tailnet's exit nodes, and
// the test VM is in no tailnet.
func testAccTailscaleSettingsConfig(timeout, port int, acceptDNS, exitNode, acceptRoutes, disableSNAT, ssh bool) string {
	return fmt.Sprintf(`
resource "opnsense_tailscale_settings" "test" {
  enabled              = false
  login_timeout        = %d
  listen_port          = %d
  accept_dns           = %t
  advertise_exit_node  = %t
  accept_subnet_routes = %t
  disable_snat         = %t
  enable_ssh           = %t
}

data "opnsense_tailscale_settings" "test" {
  depends_on = [opnsense_tailscale_settings.test]
}
`, timeout, port, acceptDNS, exitNode, acceptRoutes, disableSNAT, ssh)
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
					testAccCheckStoredPreAuthKey("tskey-auth-acctest-0123456789"),
				),
			},
			{
				// A different key replaces the stored one.
				Config: `
resource "opnsense_tailscale_authentication" "test" {
  login_server = "https://hs.example.test"
  pre_auth_key = "tskey-auth-acctest-replaced-9876"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_tailscale_authentication.test", "pre_auth_key", "tskey-auth-acctest-replaced-9876"),
					testAccCheckStoredPreAuthKey("tskey-auth-acctest-replaced-9876"),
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
					// Unset in the configuration: not sent, so the stored key stays.
					testAccCheckStoredPreAuthKey("tskey-auth-acctest-replaced-9876"),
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

// The status data source only reads: run on its own (-run Status) it can be
// pointed at a real firewall. In CI Tailscale is stopped; either way the
// attributes have to agree with each other.
func TestAccTailscaleStatusDataSource(t *testing.T) {
	tailscalePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "opnsense_tailscale_status" "test" {}`,
			Check: func(s *terraform.State) error {
				rs, ok := s.RootModule().Resources["data.opnsense_tailscale_status.test"]
				if !ok {
					return fmt.Errorf("data source not in state")
				}
				a := rs.Primary.Attributes
				running := a["backend_state"] == "Running"
				if a["running"] != fmt.Sprintf("%t", running) {
					return fmt.Errorf("running = %s with backend_state %q", a["running"], a["backend_state"])
				}
				if running {
					if a["tailscale_ips.#"] == "0" || a["self.host_name"] == "" || a["error"] != "" {
						return fmt.Errorf("running, but ips %s, self %q, error %q", a["tailscale_ips.#"], a["self.host_name"], a["error"])
					}
				} else if a["backend_state"] == "" && a["error"] == "" {
					return fmt.Errorf("neither a backend state nor an error")
				}
				t.Logf("backend %q, %s IPs, %s peers, error %q", a["backend_state"], a["tailscale_ips.#"], a["peers.#"], a["error"])
				return nil
			},
		}},
	})
}
