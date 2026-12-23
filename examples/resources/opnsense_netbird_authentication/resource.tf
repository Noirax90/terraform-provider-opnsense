resource "opnsense_netbird_authentication" "this" {
  management_url = "https://netbird.example.com"
  setup_key      = var.netbird_setup_key
}
