{{/*
Environment shared by every identity container: everything under .Values.env
(application, listen addresses, OpenTelemetry settings), the release version
taken from the image tag, and the OIDC configuration path.
*/}}
{{- define "identity.env" -}}
{{- range $key, $val := .Values.env }}
- name: {{ $key }}
  value: {{ $val | quote }}
{{- end }}
- name: ENV_APP_VERSION
  value: {{ .Values.image.tag | quote }}
- name: ENV_OIDC_CONFIG_PATH
  value: /app/config/oidc.yaml
{{- end -}}
