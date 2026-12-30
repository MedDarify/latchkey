variable "web_port" {
  description = "Where the site in the cluster opens on this computer"
  type        = number
  default     = 3910
}
variable "argocd_port" {
  type    = number
  default = 8095
}
variable "argocd_password" {
  description = "Of the user admin"
  type        = string
  sensitive   = true
}
variable "secrets" {
  description = "What the pods may know: postgres-password, secret and sample-password"
  type        = map(string)
  sensitive   = true
}
variable "repository" {
  description = "The git repository that Argo CD follows"
  type        = string
  default     = "http://latchkey-gitea:3000/latchkey/deploy.git"
}
