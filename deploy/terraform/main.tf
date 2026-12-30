# The cluster on this computer and what must be in it before Argo CD can take over.
# After that, nothing is changed by hand: what stands in the git repository is what runs.
locals {
  name = "latchkey"
  # Terraform runs in a container next to the cluster, so it calls the cluster by its name.
  api = {
    host                   = "https://${kind_cluster.this.name}-control-plane:6443"
    client_certificate     = kind_cluster.this.client_certificate
    client_key             = kind_cluster.this.client_key
    cluster_ca_certificate = kind_cluster.this.cluster_ca_certificate
  }
}

provider "kubernetes" {
  host                   = local.api.host
  client_certificate     = local.api.client_certificate
  client_key             = local.api.client_key
  cluster_ca_certificate = local.api.cluster_ca_certificate
}
provider "helm" {
  kubernetes = local.api
}

# ---- Kubernetes in one Docker container ----

resource "kind_cluster" "this" {
  name            = local.name
  node_image      = "kindest/node:v1.37.0"
  wait_for_ready  = true
  kubeconfig_path = abspath("${path.module}/../state/kind-kubeconfig")

  kind_config {
    kind        = "Cluster"
    api_version = "kind.x-k8s.io/v1alpha4"
    node {
      role = "control-plane"
      # The only two doors from this computer into the cluster.
      extra_port_mappings {
        container_port = 30390
        host_port      = var.web_port
        listen_address = "127.0.0.1"
      }
      extra_port_mappings {
        container_port = 30395
        host_port      = var.argocd_port
        listen_address = "127.0.0.1"
      }
      # Tells the cluster that our own registry speaks http.
      extra_mounts {
        host_path      = abspath("${path.module}/../registry")
        container_path = "/etc/containerd/certs.d/registry.latchkey.local"
        read_only      = true
      }
    }
  }
}

# For kubectl from the tools container. The file that kind writes itself is for kubectl on this computer.
resource "local_sensitive_file" "kubeconfig" {
  filename        = abspath("${path.module}/../state/kubeconfig")
  file_permission = "0600"
  content         = replace(kind_cluster.this.kubeconfig, kind_cluster.this.endpoint, local.api.host)
}

# Counts CPU and memory, so the autoscaler knows when a service is busy.
resource "helm_release" "metrics" {
  name       = "metrics-server"
  namespace  = "kube-system"
  repository = "https://kubernetes-sigs.github.io/metrics-server/"
  chart      = "metrics-server"
  version    = "3.14.0"
  values     = [yamlencode({ args = ["--kubelet-insecure-tls"] })] # kind signs the kubelet itself
}

# ---- The room of Latchkey ----

resource "kubernetes_namespace_v1" "latchkey" {
  metadata {
    name = local.name
    # Kubernetes itself refuses a pod that asks for more than it needs.
    labels = { "pod-security.kubernetes.io/enforce" = "restricted" }
  }
}

resource "kubernetes_secret_v1" "latchkey" {
  metadata {
    name      = local.name
    namespace = kubernetes_namespace_v1.latchkey.metadata[0].name
  }
  data = var.secrets
}

# ---- Argo CD ----

# A password gets a new hash each time it is hashed. This keeps the first one until the password changes.
resource "terraform_data" "argocd_password" {
  input            = bcrypt(var.argocd_password)
  triggers_replace = sha256(var.argocd_password)
  lifecycle { ignore_changes = [input] }
}

resource "helm_release" "argocd" {
  name             = "argocd"
  namespace        = "argocd"
  create_namespace = true
  repository       = "https://argoproj.github.io/argo-helm"
  chart            = "argo-cd"
  version          = "10.21.1"
  timeout          = 600
  values = [yamlencode({
    global = { domain = "localhost:${var.argocd_port}" }
    configs = {
      params = {
        "server.insecure"                      = true # only this computer can open it
        "reposerver.revision.cache.expiration" = "20s"
      }
      # Looks for a new version every 30 seconds.
      cm = {
        "timeout.reconciliation"        = "30s"
        "timeout.reconciliation.jitter" = "0s"
      }
    }
    server = { service = { type = "NodePort", nodePortHttp = 30395 } }
    # Latchkey is one application with one way to sign in, so these parts can stay away.
    dex            = { enabled = false }
    notifications  = { enabled = false }
    applicationSet = { replicas = 0 }
  })]
  set_sensitive = [{ name = "configs.secret.argocdServerAdminPassword", value = terraform_data.argocd_password.output }]
}

# What Argo CD keeps the same as in git: the chart in our own git server.
resource "helm_release" "application" {
  name       = "latchkey-application"
  namespace  = helm_release.argocd.namespace
  repository = "https://argoproj.github.io/argo-helm"
  chart      = "argocd-apps"
  version    = "2.0.10"
  values = [yamlencode({
    projects = { latchkey = {
      namespace    = "argocd"
      description  = "Homes to rent across Morocco"
      sourceRepos  = [var.repository]
      destinations = [{ server = "https://kubernetes.default.svc", namespace = local.name }]
    } }
    applications = { latchkey = {
      namespace   = "argocd"
      project     = "latchkey"
      source      = { repoURL = var.repository, targetRevision = "main", path = "chart" }
      destination = { server = "https://kubernetes.default.svc", namespace = local.name }
      syncPolicy = {
        # A change by hand is put back, and what left git leaves the cluster.
        automated   = { prune = true, selfHeal = true }
        syncOptions = ["ServerSideApply=true"]
        retry       = { limit = 20, backoff = { duration = "5s", factor = 2, maxDuration = "30s" } }
      }
    } }
  })]
  depends_on = [kubernetes_secret_v1.latchkey, helm_release.metrics]
}
