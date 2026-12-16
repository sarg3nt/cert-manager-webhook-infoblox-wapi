{{/* vim: set filetype=mustache: */}}
{{/*
Expand the name of the chart.
*/}}
{{- define "webhook.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
*/}}
{{- define "webhook.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "webhook.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "webhook.selfSignedIssuer" -}}
{{ printf "%s-selfsign" (include "webhook.fullname" .) }}
{{- end -}}

{{- define "webhook.rootCAIssuer" -}}
{{ printf "%s-ca" (include "webhook.fullname" .) }}
{{- end -}}

{{- define "webhook.rootCACertificate" -}}
{{ printf "%s-ca" (include "webhook.fullname" .) }}
{{- end -}}

{{- define "webhook.servingCertificate" -}}
{{ printf "%s-tls" (include "webhook.fullname" .) }}
{{- end -}}

{{/*
Container image reference. A digest, when set, takes precedence over the tag.
*/}}
{{- define "webhook.image" -}}
{{- if .Values.image.digest -}}
{{ printf "%s@%s" .Values.image.repository .Values.image.digest }}
{{- else -}}
{{ printf "%s:%s" .Values.image.repository (.Values.image.tag | default .Chart.AppVersion) }}
{{- end -}}
{{- end -}}

{{/*
Name of the mounted CA bundle file, when one is configured.
*/}}
{{- define "webhook.caBundleKey" -}}
{{- if .Values.infoblox.caBundle.configMap.name -}}
{{ .Values.infoblox.caBundle.configMap.key }}
{{- else if .Values.infoblox.caBundle.secret.name -}}
{{ .Values.infoblox.caBundle.secret.key }}
{{- end -}}
{{- end -}}

{{/*
Fail early on values that are unsafe or no longer supported.
*/}}
{{- define "webhook.validateValues" -}}
{{- if .Values.secretVolume.hostPath -}}
{{- fail "secretVolume.hostPath was removed in chart 4.0.0: platform credentials must come from a Kubernetes Secret. Create one and set infoblox.credentials.existingSecret instead. See docs/upgrading-to-v4.md" -}}
{{- end -}}
{{- if and .Values.infoblox.credentials.existingSecret (not .Values.infoblox.host) -}}
{{- fail "infoblox.credentials.existingSecret requires infoblox.host: platform credentials are only ever sent to the host the operator pins here" -}}
{{- end -}}
{{- if and .Values.infoblox.caBundle.configMap.name .Values.infoblox.caBundle.secret.name -}}
{{- fail "set only one of infoblox.caBundle.configMap.name and infoblox.caBundle.secret.name" -}}
{{- end -}}
{{- if .Values.networkPolicy.enabled -}}
{{- if not .Values.networkPolicy.infobloxCIDRs -}}
{{- fail "networkPolicy.enabled requires networkPolicy.infobloxCIDRs (the Infoblox grid addresses)" -}}
{{- end -}}
{{- if not .Values.networkPolicy.apiServer.cidrs -}}
{{- fail "networkPolicy.enabled requires networkPolicy.apiServer.cidrs (the Kubernetes API server endpoint addresses)" -}}
{{- end -}}
{{- end -}}
{{- end -}}
