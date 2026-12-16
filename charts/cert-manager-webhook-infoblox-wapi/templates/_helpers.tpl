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
True when platform credentials are configured.
*/}}
{{- define "webhook.hasCredentials" -}}
{{- with .Values.infoblox.credentials -}}
{{- if or .existingSecret .hostPath.path .volume -}}true{{- end -}}
{{- end -}}
{{- end -}}

{{/*
Fail early on values that are unsafe or no longer supported.
*/}}
{{- define "webhook.validateValues" -}}
{{- if .Values.secretVolume.hostPath -}}
{{- fail "secretVolume.hostPath moved in chart 4.0.0: set infoblox.credentials.hostPath.path (and infoblox.host) instead. See docs/upgrading-to-v4.md" -}}
{{- end -}}
{{- $c := .Values.infoblox.credentials -}}
{{- $sources := 0 -}}
{{- if $c.existingSecret }}{{ $sources = add1 $sources }}{{ end -}}
{{- if $c.hostPath.path }}{{ $sources = add1 $sources }}{{ end -}}
{{- if $c.volume }}{{ $sources = add1 $sources }}{{ end -}}
{{- if gt $sources 1 -}}
{{- fail "set only one of infoblox.credentials.existingSecret, infoblox.credentials.hostPath.path and infoblox.credentials.volume" -}}
{{- end -}}
{{- if and (eq $sources 1) (not .Values.infoblox.host) -}}
{{- fail "platform credentials (infoblox.credentials) require infoblox.host: they are only ever sent to the host the operator pins here" -}}
{{- end -}}
{{- if and $c.hostPath.path (not (has $c.hostPath.type (list "File" "Directory"))) -}}
{{- fail "infoblox.credentials.hostPath.type must be File or Directory" -}}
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
