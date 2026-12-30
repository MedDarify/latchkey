# Everything the deployment needs, with fixed versions.
FROM hashicorp/terraform:1.17.3 AS terraform
WORKDIR /pin
COPY terraform/versions.tf terraform/.terraform.lock.hcl* ./
# The providers are kept in the image, so "up" does not download them every time.
RUN terraform providers mirror /plugins

FROM docker:29-cli AS docker

FROM python:3.14-alpine
ARG HELM=v4.3.3 KUBECTL=v1.37.0 KUBECONFORM=v0.8.0
RUN apk add --no-cache git openssh-client \
    && arch=$(uname -m | sed 's/aarch64/arm64/; s/x86_64/amd64/') \
    && wget -qO- "https://get.helm.sh/helm-$HELM-linux-$arch.tar.gz" | tar -xz -C /usr/local/bin --strip-components=1 "linux-$arch/helm" \
    && wget -qO- "https://github.com/yannh/kubeconform/releases/download/$KUBECONFORM/kubeconform-linux-$arch.tar.gz" | tar -xz -C /usr/local/bin kubeconform \
    && wget -qO /usr/local/bin/kubectl "https://dl.k8s.io/release/$KUBECTL/bin/linux/$arch/kubectl" \
    && chmod +x /usr/local/bin/kubectl
COPY tools/requirements.txt tools/requirements.yml /tmp/
RUN pip install --no-cache-dir --root-user-action=ignore -r /tmp/requirements.txt \
    && ansible-galaxy collection install --no-deps -r /tmp/requirements.yml -p /usr/share/ansible/collections
COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins /usr/local/libexec/docker/cli-plugins
COPY --from=terraform /bin/terraform /usr/local/bin/terraform
COPY --from=terraform /plugins /usr/share/terraform/plugins
ENV ANSIBLE_CONFIG=/etc/ansible/ansible.cfg CHECKPOINT_DISABLE=1 TF_IN_AUTOMATION=1 PYTHONWARNINGS=ignore
COPY tools/ansible.cfg tools/hosts /etc/ansible/
