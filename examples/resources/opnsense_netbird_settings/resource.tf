resource "opnsense_netbird_settings" "this" {
  enabled            = true
  wireguard_port     = 51820
  routing_access_lan = true
  log_level          = "info"
}
