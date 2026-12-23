data "opnsense_tailscale_status" "fw" {}

output "firewall_tailnet_ip" {
  value = data.opnsense_tailscale_status.fw.running ? data.opnsense_tailscale_status.fw.tailscale_ips[0] : null
}
