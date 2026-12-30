output "site" {
  value = "http://localhost:${var.web_port}"
}
output "argocd" {
  value = "http://localhost:${var.argocd_port}"
}
