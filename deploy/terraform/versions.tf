terraform {
  required_version = ">= 1.10"
  required_providers {
    kind       = { source = "tehcyx/kind", version = "0.13.0" }
    kubernetes = { source = "hashicorp/kubernetes", version = "~> 3.6" }
    helm       = { source = "hashicorp/helm", version = "~> 3.3" }
    local      = { source = "hashicorp/local", version = "~> 2.5" }
  }
}
