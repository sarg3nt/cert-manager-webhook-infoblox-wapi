package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func boolPtr(b bool) *bool { return &b }

func writeTestCA(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600))
	return path
}

func TestLoadOperatorConfig_Defaults(t *testing.T) {
	op, err := loadOperatorConfig(envMap(nil))

	require.NoError(t, err)
	assert.Empty(t, op.Host)
	assert.Empty(t, op.Port)
	assert.True(t, op.SSLVerify, "TLS verification must default to on")
	assert.Equal(t, DefaultCredentialsDir, op.CredentialsDir)
}

func TestLoadOperatorConfig_PinnedHostGetsDefaults(t *testing.T) {
	op, err := loadOperatorConfig(envMap(map[string]string{envHost: "grid.example.com"}))

	require.NoError(t, err)
	assert.Equal(t, "grid.example.com", op.Host)
	assert.Equal(t, "443", op.Port)
	assert.Equal(t, "2.10", op.Version)
}

func TestLoadOperatorConfig_Errors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		msg  string
	}{
		{"bad ssl verify", map[string]string{envSSLVerify: "maybe"}, "must be true or false"},
		{"port without host", map[string]string{envPort: "443"}, "require INFOBLOX_HOST"},
		{"host with path", map[string]string{envHost: "evil.example.com/x"}, "not a valid hostname"},
		{"host with userinfo", map[string]string{envHost: "user@grid.example.com"}, "not a valid hostname"},
		{"bad port", map[string]string{envHost: "grid.example.com", envPort: "70000"}, "not a valid TCP port"},
		{"bad version", map[string]string{envHost: "grid.example.com", envWapiVersion: "2.10/../x"}, "not a valid WAPI version"},
		{"missing CA file", map[string]string{envCAFile: "/nonexistent/ca.crt"}, "cannot read Infoblox CA bundle"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadOperatorConfig(envMap(tt.env))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.msg)
		})
	}
}

func TestLoadOperatorConfig_InvalidCAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(path, []byte("not a certificate"), 0o600))

	_, err := loadOperatorConfig(envMap(map[string]string{envCAFile: path}))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "contains no PEM certificates")
}

func TestLoadOperatorConfig_ValidCAFile(t *testing.T) {
	path := writeTestCA(t)

	op, err := loadOperatorConfig(envMap(map[string]string{envCAFile: path, envSSLVerify: "true"}))

	require.NoError(t, err)
	assert.Equal(t, path, op.CAFile)
}

func pinnedOp() operatorConfig {
	return operatorConfig{Host: "grid.example.com", Port: "443", Version: "2.10", SSLVerify: true}
}

func TestResolveConnection(t *testing.T) {
	refs := secretRefConfig("infoblox-credentials")

	tests := []struct {
		name         string
		cfg          customDNSProviderConfig
		op           operatorConfig
		allowAmbient bool
		wantErr      error
		wantErrText  string
		check        func(t *testing.T, cs connectionSettings)
	}{
		{
			name:         "volume credentials on a namespaced issuer are refused",
			cfg:          customDNSProviderConfig{GetUserFromVolume: true},
			op:           pinnedOp(),
			allowAmbient: false,
			wantErr:      errAmbientNotAllowed,
		},
		{
			name:         "volume credentials require a pinned host",
			cfg:          customDNSProviderConfig{GetUserFromVolume: true, Host: "grid.example.com"},
			op:           operatorConfig{SSLVerify: true},
			allowAmbient: true,
			wantErr:      errVolumeNeedsPinnedHost,
		},
		{
			name:         "volume credentials cannot be sent to another host",
			cfg:          customDNSProviderConfig{GetUserFromVolume: true, Host: "attacker.example.net"},
			op:           pinnedOp(),
			allowAmbient: true,
			wantErrText:  "does not match the Infoblox host pinned",
		},
		{
			name:         "volume credentials cannot use another port",
			cfg:          customDNSProviderConfig{GetUserFromVolume: true, Port: "8443"},
			op:           pinnedOp(),
			allowAmbient: true,
			wantErrText:  "does not match the Infoblox port pinned",
		},
		{
			name:         "volume credentials cannot turn off TLS verification",
			cfg:          customDNSProviderConfig{GetUserFromVolume: true, SslVerify: boolPtr(false)},
			op:           pinnedOp(),
			allowAmbient: true,
			wantErr:      errVolumeSSLVerify,
		},
		{
			name:         "volume credentials on a ClusterIssuer use the pinned endpoint",
			cfg:          customDNSProviderConfig{GetUserFromVolume: true, Host: "GRID.example.com", Port: "443", SslVerify: boolPtr(true)},
			op:           pinnedOp(),
			allowAmbient: true,
			check: func(t *testing.T, cs connectionSettings) {
				assert.True(t, cs.UseVolumeCredentials)
				assert.Equal(t, "grid.example.com", cs.Host)
				assert.Equal(t, "443", cs.Port)
				assert.True(t, cs.SSLVerify)
			},
		},
		{
			name:    "both credential sources is an error",
			cfg:     func() customDNSProviderConfig { c := refs; c.GetUserFromVolume = true; return c }(),
			op:      pinnedOp(),
			wantErr: errBothCredentialSources,
		},
		{
			name: "only one secret ref is an error",
			cfg: func() customDNSProviderConfig {
				c := refs
				c.PasswordSecretRef.Key = ""
				c.Host = "grid.example.com"
				return c
			}(),
			op:      operatorConfig{SSLVerify: true},
			wantErr: errPartialSecretRefs,
		},
		{
			name:    "no credentials is an error",
			cfg:     customDNSProviderConfig{Host: "grid.example.com"},
			op:      operatorConfig{SSLVerify: true},
			wantErr: errNoCredentials,
		},
		{
			name:    "secret refs without any host is an error",
			cfg:     refs,
			op:      operatorConfig{SSLVerify: true},
			wantErr: errNoHost,
		},
		{
			name: "secret refs with unpinned host use issuer host and defaults",
			cfg: func() customDNSProviderConfig {
				c := refs
				c.Host = "tenant-grid.example.com"
				c.View = "tenant"
				return c
			}(),
			op: operatorConfig{SSLVerify: true},
			check: func(t *testing.T, cs connectionSettings) {
				assert.False(t, cs.UseVolumeCredentials)
				assert.Equal(t, "tenant-grid.example.com", cs.Host)
				assert.Equal(t, "443", cs.Port)
				assert.Equal(t, "2.10", cs.Version)
				assert.Equal(t, "tenant", cs.View)
				assert.True(t, cs.SSLVerify)
			},
		},
		{
			name:        "secret refs with an invalid issuer host are rejected",
			cfg:         func() customDNSProviderConfig { c := refs; c.Host = "a.example.com:8443/x?"; return c }(),
			op:          operatorConfig{SSLVerify: true},
			wantErrText: "not a valid hostname",
		},
		{
			name:        "pinned host also applies to secret refs",
			cfg:         func() customDNSProviderConfig { c := refs; c.Host = "attacker.example.net"; return c }(),
			op:          pinnedOp(),
			wantErrText: "does not match the Infoblox host pinned",
		},
		{
			name: "pinned view applies and mismatching view is refused",
			cfg:  func() customDNSProviderConfig { c := refs; c.View = "other"; return c }(),
			op: func() operatorConfig {
				o := pinnedOp()
				o.View = "default"
				return o
			}(),
			wantErrText: "does not match the DNS view pinned",
		},
		{
			name: "pinned view is used when issuer sets none",
			cfg:  refs,
			op: func() operatorConfig {
				o := pinnedOp()
				o.View = "default"
				return o
			}(),
			check: func(t *testing.T, cs connectionSettings) {
				assert.Equal(t, "default", cs.View)
				assert.Equal(t, "grid.example.com", cs.Host)
			},
		},
		{
			name: "secret refs may turn off TLS verification for their own credentials",
			cfg: func() customDNSProviderConfig {
				c := refs
				c.Host = "grid.example.com"
				c.SslVerify = boolPtr(false)
				return c
			}(),
			op: func() operatorConfig { o := operatorConfig{SSLVerify: true, CAFile: "/ca.crt"}; return o }(),
			check: func(t *testing.T, cs connectionSettings) {
				assert.False(t, cs.SSLVerify)
				assert.Empty(t, cs.CAFile, "CA file is only used when verifying")
			},
		},
		{
			name: "operator CA bundle is used when verifying",
			cfg:  func() customDNSProviderConfig { c := refs; c.Host = "grid.example.com"; return c }(),
			op:   operatorConfig{SSLVerify: true, CAFile: "/ca.crt"},
			check: func(t *testing.T, cs connectionSettings) {
				assert.True(t, cs.SSLVerify)
				assert.Equal(t, "/ca.crt", cs.CAFile)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			op := tt.op
			cs, err := resolveConnection(&cfg, &op, tt.allowAmbient)
			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
			case tt.wantErrText != "":
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrText)
				assert.NotContains(t, err.Error(), "grid.example.com", "errors must not echo the pinned host")
			default:
				require.NoError(t, err)
				tt.check(t, cs)
			}
		})
	}
}

func TestReadVolumeCredentials(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "username"), []byte("user\r\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "password"), []byte("p@ss word\n"), 0o600))

	u, p, err := readVolumeCredentials(dir)

	require.NoError(t, err)
	assert.Equal(t, "user", u)
	assert.Equal(t, "p@ss word", p)
}

func TestReadVolumeCredentials_Empty(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "username"), []byte("user"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "password"), []byte("\n"), 0o600))

	_, _, err := readVolumeCredentials(dir)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "is empty")
}

// TestNewTransportConfig_FailsClosed guards against ibclient's fail-open
// behavior: an unusable CA bundle must be an error, never an unverified
// connection.
func TestNewTransportConfig_FailsClosed(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(bad, []byte("garbage"), 0o600))

	for _, path := range []string{bad, filepath.Join(t.TempDir(), "missing.crt")} {
		cs := connectionSettings{SSLVerify: true, CAFile: path}
		_, err := newTransportConfig(&cs, 60, 10)
		require.Error(t, err, path)
	}
}

func TestNewTransportConfig(t *testing.T) {
	ca := writeTestCA(t)

	tc, err := newTransportConfig(&connectionSettings{SSLVerify: true, CAFile: ca}, 60, 10)
	require.NoError(t, err)
	assert.True(t, tc.SslVerify)

	tc, err = newTransportConfig(&connectionSettings{SSLVerify: true}, 60, 10)
	require.NoError(t, err)
	assert.True(t, tc.SslVerify)

	tc, err = newTransportConfig(&connectionSettings{SSLVerify: false}, 60, 10)
	require.NoError(t, err)
	assert.False(t, tc.SslVerify)
}

func TestFormatHost(t *testing.T) {
	assert.Equal(t, "grid.example.com", formatHost("grid.example.com"))
	assert.Equal(t, "10.0.0.1", formatHost("10.0.0.1"))
	assert.Equal(t, "[2001:db8::1]", formatHost("2001:db8::1"))
}

func TestReadVolumeCredentials_LegacyJSON(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "creds.json"), []byte(`{"username":"legacy-user","password":"legacy pass\n"}`), 0o600))

	u, p, err := readVolumeCredentials(dir)

	require.NoError(t, err)
	assert.Equal(t, "legacy-user", u)
	assert.Equal(t, "legacy pass\n", p, "3.x used JSON values exactly as written")
}

func TestReadVolumeCredentials_LegacyJSONErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		msg     string
	}{
		{"invalid JSON", `{"username": "u", "password": "secret-value"`, "not valid JSON"},
		{"missing password", `{"username": "u"}`, "must set both username and password"},
		{"empty username", `{"username": "", "password": "p"}`, "must set both username and password"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "creds.json"), []byte(tt.content), 0o600))

			_, _, err := readVolumeCredentials(dir)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.msg)
			assert.NotContains(t, err.Error(), "secret-value", "errors must not quote the credentials file")
		})
	}
}

func TestReadVolumeCredentials_BothFormats(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "creds.json"), []byte(`{"username":"a","password":"b"}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "username"), []byte("c"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "password"), []byte("d"), 0o600))

	_, _, err := readVolumeCredentials(dir)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "keep only one format")
}
