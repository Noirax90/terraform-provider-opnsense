data "opnsense_netbird_status" "fw" {}

output "netbird_management_connected" {
  value = data.opnsense_netbird_status.fw.management_connected
}
