#!/bin/sh
# Terraform, Ansible, Helm and kubectl live in an image, so nothing is installed on this computer. It needs Docker only.
#   deploy/run.sh up       make or repair everything: git server, registry, Jenkins, cluster, Argo CD, Latchkey
#   deploy/run.sh check    look at the files without changing anything
#   deploy/run.sh stop     stop the containers and keep what is in them ("up" starts them again)
#   deploy/run.sh down     take the cluster and the containers away, with their data
#   deploy/run.sh kubectl get pods     or helm, or terraform
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
what=${1:-help}
[ $# -gt 0 ] && shift
case "$what" in
    up) set -- ansible-playbook ansible/up.yml "$@" ;;
    down) set -- ansible-playbook ansible/down.yml "$@" ;;
    check) set -- sh check.sh ;;
    stop) docker stop latchkey-control-plane; exec docker compose --env-file "$root/.env" -f "$root/deploy/platform/docker-compose.yml" stop ;;
    kubectl | helm | terraform) set -- "$what" "$@" ;;
    *) sed -n '2,8s/^# \{0,1\}//p' "$0"; exit 1 ;;
esac
docker build -q -t latchkey-tools -f "$root/deploy/tools/Dockerfile" "$root/deploy" >/dev/null
docker network inspect kind >/dev/null 2>&1 || docker network create kind >/dev/null
[ -t 1 ] && tty=-t || tty=
# The folder has the same path inside, because Docker reads the paths that Terraform and Compose hand on.
exec docker run --rm -i $tty --name "latchkey-tools-$$" --network kind -v /var/run/docker.sock:/var/run/docker.sock \
    -v "$root:$root" -w "$root/deploy" -e KUBECONFIG="$root/deploy/state/kubeconfig" latchkey-tools "$@"
