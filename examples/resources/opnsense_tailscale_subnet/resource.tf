resource "opnsense_tailscale_subnet" "home" {
  subnet      = "192.168.1.0/24"
  description = "Home LAN"
}
