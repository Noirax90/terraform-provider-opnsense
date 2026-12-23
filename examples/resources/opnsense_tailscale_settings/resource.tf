resource "opnsense_tailscale_settings" "this" {
  enabled              = true
  listen_port          = 41641
  accept_dns           = false
  advertise_exit_node  = true
  accept_subnet_routes = true
}
