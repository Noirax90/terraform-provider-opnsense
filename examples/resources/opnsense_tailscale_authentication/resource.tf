resource "opnsense_tailscale_authentication" "this" {
  login_server = "https://headscale.example.com"
  pre_auth_key = var.tailscale_pre_auth_key
}
