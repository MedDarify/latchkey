#!/bin/sh
# Looks at the files of the deployment. Jenkins runs this for every build.
set -eu
cd "$(dirname "$0")"
helm lint --quiet chart
helm template latchkey chart | kubeconform -strict -summary -schema-location default
terraform fmt -check -recursive terraform
state=$(mktemp -d)
cp terraform/*.tf terraform/.terraform.lock.hcl "$state"
terraform -chdir="$state" init -backend=false -input=false >/dev/null
terraform -chdir="$state" validate -no-color
for book in up down; do ansible-playbook --syntax-check "ansible/$book.yml" >/dev/null && echo "$book.yml is fine"; done
