{{/* What every pod gets: no root, no extra rights, and no list of the other services in its environment. */}}
{{- define "pod" -}}
automountServiceAccountToken: false
{{- /* Without this, Kubernetes sets KAFKA_PORT and the like, and the Kafka image reads them as its settings. */}}
enableServiceLinks: false
securityContext:
  runAsNonRoot: true
  runAsUser: {{ . }}
  runAsGroup: {{ . }}
  fsGroup: {{ . }}
  fsGroupChangePolicy: OnRootMismatch
  seccompProfile: { type: RuntimeDefault }
{{- end }}

{{- define "container" -}}
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities: { drop: [ALL] }
{{- end }}

{{/* More copies when the CPU is busy, and never all of them away at once. Give it (name, copies). */}}
{{- define "scale" -}}
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata: { name: {{ .name }} }
spec:
  scaleTargetRef: { apiVersion: apps/v1, kind: Deployment, name: {{ .name }} }
  minReplicas: {{ .copies.min }}
  maxReplicas: {{ .copies.max }}
  metrics:
    - type: Resource
      resource: { name: cpu, target: { type: Utilization, averageUtilization: 75 } }
{{- if gt (int .copies.min) 1 }}
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata: { name: {{ .name }} }
spec:
  minAvailable: 1
  selector: { matchLabels: { app: {{ .name }} } }
{{- end }}
{{- end }}
