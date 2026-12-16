package main

// cspell:ignore ibclient klog

import (
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Environment variables the Helm chart uses to pass operator configuration to
// the webhook. Values set here are controlled by whoever installs the chart,
// not by the authors of Issuers, and are therefore trusted.
const (
	envHost           = "INFOBLOX_HOST"
	envPort           = "INFOBLOX_PORT"
	envWapiVersion    = "INFOBLOX_WAPI_VERSION"
	envView           = "INFOBLOX_VIEW"
	envSSLVerify      = "INFOBLOX_SSL_VERIFY"
	envCAFile         = "INFOBLOX_CA_FILE"
	envCredentialsDir = "INFOBLOX_CREDENTIALS_DIR" //nolint:gosec // G101: environment variable name, not a credential
)

const (
	defaultPort        = "443"
	defaultWapiVersion = "2.10"
	// DefaultCredentialsDir is where the Helm chart mounts the platform
	// credentials: username and password files, or a 3.x creds.json file.
	DefaultCredentialsDir = "/etc/infoblox/credentials" //nolint:gosec // G101: mount path, not a credential
	usernameFile          = "username"
	passwordFile          = "password"
	// credsJSONFile is the 3.x credentials file format.
	credsJSONFile = "creds.json"
)

var (
	hostnamePattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$`)
	versionPattern  = regexp.MustCompile(`^[0-9]+\.[0-9]+(\.[0-9]+)?$`)
)

// operatorConfig is the configuration set by the platform operator through the
// Helm chart. It is read once at startup from environment variables.
type operatorConfig struct {
	// Host pins the Infoblox grid host. When set, every challenge connects to
	// this host, port and WAPI version, and Issuers may only repeat them.
	Host    string
	Port    string
	Version string
	// View, when set, pins the DNS view for every challenge.
	View string
	// SSLVerify is the TLS verification setting. It is the only setting used
	// with platform (volume) credentials and the default for Secret credentials.
	SSLVerify bool
	// CAFile is an optional PEM bundle used as the only trust roots for the
	// Infoblox connection.
	CAFile string
	// CredentialsDir holds the platform credentials mounted from a Secret.
	CredentialsDir string
}

// loadOperatorConfig reads and validates the operator configuration.
func loadOperatorConfig(getenv func(string) string) (operatorConfig, error) {
	op := operatorConfig{
		Host:           strings.TrimSpace(getenv(envHost)),
		Port:           strings.TrimSpace(getenv(envPort)),
		Version:        strings.TrimSpace(getenv(envWapiVersion)),
		View:           getenv(envView),
		SSLVerify:      true,
		CAFile:         strings.TrimSpace(getenv(envCAFile)),
		CredentialsDir: strings.TrimSpace(getenv(envCredentialsDir)),
	}

	if v := strings.TrimSpace(getenv(envSSLVerify)); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return op, fmt.Errorf("%s must be true or false, got %q", envSSLVerify, v)
		}
		op.SSLVerify = b
	}

	if op.CredentialsDir == "" {
		op.CredentialsDir = DefaultCredentialsDir
	}

	if op.Host == "" {
		if op.Port != "" || op.Version != "" {
			return op, fmt.Errorf("%s and %s require %s to be set", envPort, envWapiVersion, envHost)
		}
	} else {
		if op.Port == "" {
			op.Port = defaultPort
		}
		if op.Version == "" {
			op.Version = defaultWapiVersion
		}
		if err := validateEndpoint(op.Host, op.Port, op.Version); err != nil {
			return op, fmt.Errorf("invalid operator configuration: %w", err)
		}
	}

	if op.CAFile != "" {
		if _, err := loadCAPool(op.CAFile); err != nil {
			return op, err
		}
	}

	return op, nil
}

// validateEndpoint rejects values that could change the shape of the WAPI URL
// (for example a host containing a path, user info or query string).
func validateEndpoint(host, port, version string) error {
	if net.ParseIP(host) == nil && !hostnamePattern.MatchString(host) {
		return fmt.Errorf("host %q is not a valid hostname or IP address", host)
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("port %q is not a valid TCP port", port)
	}
	if !versionPattern.MatchString(version) {
		return fmt.Errorf("version %q is not a valid WAPI version (for example 2.10)", version)
	}
	return nil
}

// formatHost wraps IPv6 literals in brackets because ibclient builds the URL
// by concatenating host and port.
func formatHost(host string) string {
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		return "[" + host + "]"
	}
	return host
}

// loadCAPool reads a PEM bundle and fails if it contains no certificates.
func loadCAPool(path string) (*x509.CertPool, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("cannot read Infoblox CA bundle %s: %w", path, err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(data) {
		return nil, fmt.Errorf("infoblox CA bundle %s contains no PEM certificates", path)
	}
	return pool, nil
}

// connectionSettings is the fully resolved, validated set of values used to
// talk to Infoblox for one challenge.
type connectionSettings struct {
	Host      string
	Port      string
	Version   string
	View      string
	SSLVerify bool
	// CAFile is set only when SSLVerify is true and the operator supplied a bundle.
	CAFile string
	// UseVolumeCredentials selects the platform credentials mounted into the
	// webhook pod instead of a Secret in the Issuer's namespace.
	UseVolumeCredentials bool
}

// Errors returned to cert-manager (and therefore visible in the Challenge
// status) never echo operator-pinned values.
var (
	errAmbientNotAllowed = errors.New("getUserFromVolume uses the platform's Infoblox credentials, which cert-manager only allows for ClusterIssuers " +
		"(or for Issuers when cert-manager runs with --issuer-ambient-credentials). " +
		"Use usernameSecretRef and passwordSecretRef with a Secret in the Issuer's namespace instead")
	errVolumeNeedsPinnedHost = errors.New("getUserFromVolume requires the webhook operator to set infoblox.host in the Helm chart values")
	errBothCredentialSources = errors.New("set either getUserFromVolume or usernameSecretRef/passwordSecretRef, not both")
	errPartialSecretRefs     = errors.New("usernameSecretRef and passwordSecretRef must both be set")
	errNoCredentials         = errors.New("no Infoblox credentials configured: set usernameSecretRef and passwordSecretRef, or getUserFromVolume on a ClusterIssuer")
	errNoHost                = errors.New("no Infoblox host configured: set host in the issuer config")
	errVolumeSSLVerify       = errors.New("sslVerify cannot be changed in the issuer config when getUserFromVolume is used; it is set by the chart value infoblox.sslVerify")
)

// resolveConnection combines the Issuer configuration with the operator
// configuration and decides which credentials may be used.
//
// allowAmbient is ChallengeRequest.AllowAmbientCredentials, which cert-manager
// sets to true for ClusterIssuers (by default) and to false for namespaced
// Issuers (unless --issuer-ambient-credentials is set).
func resolveConnection(cfg *customDNSProviderConfig, op *operatorConfig, allowAmbient bool) (connectionSettings, error) {
	var cs connectionSettings

	useVolume, err := selectCredentialSource(cfg, op, allowAmbient)
	if err != nil {
		return cs, err
	}
	cs.UseVolumeCredentials = useVolume

	if err := resolveEndpoint(cfg, op, &cs); err != nil {
		return cs, err
	}

	if err := resolveView(cfg, op, &cs); err != nil {
		return cs, err
	}

	if err := resolveTLS(cfg, op, &cs); err != nil {
		return cs, err
	}

	return cs, nil
}

func selectCredentialSource(cfg *customDNSProviderConfig, op *operatorConfig, allowAmbient bool) (bool, error) {
	hasUser := cfg.UsernameSecretRef.Key != ""
	hasPass := cfg.PasswordSecretRef.Key != ""

	switch {
	case cfg.GetUserFromVolume && (hasUser || hasPass):
		return false, errBothCredentialSources
	case cfg.GetUserFromVolume:
		if !allowAmbient {
			return false, errAmbientNotAllowed
		}
		if op.Host == "" {
			return false, errVolumeNeedsPinnedHost
		}
		return true, nil
	case hasUser != hasPass:
		return false, errPartialSecretRefs
	case hasUser && hasPass:
		return false, nil
	default:
		return false, errNoCredentials
	}
}

func resolveEndpoint(cfg *customDNSProviderConfig, op *operatorConfig, cs *connectionSettings) error {
	if op.Host != "" {
		if cfg.Host != "" && !strings.EqualFold(cfg.Host, op.Host) {
			return errors.New("host in the issuer config does not match the Infoblox host pinned by the webhook operator; remove it from the issuer config")
		}
		if cfg.Port != "" && !samePort(cfg.Port, op.Port) {
			return errors.New("port in the issuer config does not match the Infoblox port pinned by the webhook operator; remove it from the issuer config")
		}
		if cfg.Version != "" && cfg.Version != op.Version {
			return errors.New("version in the issuer config does not match the WAPI version pinned by the webhook operator; remove it from the issuer config")
		}
		cs.Host, cs.Port, cs.Version = op.Host, op.Port, op.Version
		return nil
	}

	if cfg.Host == "" {
		return errNoHost
	}
	cs.Host, cs.Port, cs.Version = cfg.Host, cfg.Port, cfg.Version
	if cs.Port == "" {
		cs.Port = defaultPort
	}
	if cs.Version == "" {
		cs.Version = defaultWapiVersion
	}
	return validateEndpoint(cs.Host, cs.Port, cs.Version)
}

func samePort(a, b string) bool {
	pa, errA := strconv.Atoi(a)
	pb, errB := strconv.Atoi(b)
	return errA == nil && errB == nil && pa == pb
}

func resolveView(cfg *customDNSProviderConfig, op *operatorConfig, cs *connectionSettings) error {
	if op.View != "" {
		if cfg.View != "" && cfg.View != op.View {
			return errors.New("view in the issuer config does not match the DNS view pinned by the webhook operator; remove it from the issuer config")
		}
		cs.View = op.View
		return nil
	}
	cs.View = cfg.View
	return nil
}

func resolveTLS(cfg *customDNSProviderConfig, op *operatorConfig, cs *connectionSettings) error {
	cs.SSLVerify = op.SSLVerify
	if cfg.SslVerify != nil {
		if cs.UseVolumeCredentials && *cfg.SslVerify != op.SSLVerify {
			return errVolumeSSLVerify
		}
		cs.SSLVerify = *cfg.SslVerify
	}
	if cs.SSLVerify {
		cs.CAFile = op.CAFile
	}
	return nil
}

// readVolumeCredentials reads the platform credentials mounted into the
// webhook pod. The directory holds either:
//   - username and password files (a Kubernetes Secret, CSI volume, ...), or
//   - creds.json, the 3.x format: {"username": "...", "password": "..."}.
//
// Having both is an error, so it is always clear which credentials are used.
func readVolumeCredentials(dir string) (username, password string, err error) {
	jsonPath := filepath.Join(dir, credsJSONFile)
	_, jsonErr := os.Stat(jsonPath)
	_, userErr := os.Stat(filepath.Join(dir, usernameFile))
	hasJSON := jsonErr == nil
	hasFiles := userErr == nil

	switch {
	case hasJSON && hasFiles:
		return "", "", fmt.Errorf("platform credentials directory %s holds both %s and %s files; keep only one format", dir, credsJSONFile, usernameFile)
	case hasJSON:
		return readCredentialsJSON(jsonPath)
	}

	username, err = readCredentialFile(dir, usernameFile)
	if err != nil {
		return "", "", err
	}
	password, err = readCredentialFile(dir, passwordFile)
	if err != nil {
		return "", "", err
	}
	return username, password, nil
}

func readCredentialsJSON(path string) (username, password string, err error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return "", "", fmt.Errorf("cannot read platform credentials file %s: %w", path, err)
	}
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(data, &creds); err != nil {
		// Do not wrap the JSON error: it can quote part of the file.
		return "", "", fmt.Errorf("platform credentials file %s is not valid JSON with username and password fields", path)
	}
	if creds.Username == "" || creds.Password == "" {
		return "", "", fmt.Errorf("platform credentials file %s must set both username and password", path)
	}
	return creds.Username, creds.Password, nil
}

func readCredentialFile(dir, name string) (string, error) {
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("platform credentials are not mounted (%s is missing); set infoblox.credentials in the Helm chart values", path)
		}
		return "", fmt.Errorf("cannot read platform credentials file %s: %w", path, err)
	}
	value := strings.TrimRight(string(data), "\r\n")
	if value == "" {
		return "", fmt.Errorf("platform credentials file %s is empty", path)
	}
	return value, nil
}
