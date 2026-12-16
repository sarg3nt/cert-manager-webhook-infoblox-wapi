// Package main implements a cert-manager ACME DNS01 webhook for Infoblox WAPI.
// This webhook allows cert-manager to use Infoblox DNS for ACME DNS01 challenges.
//
// Based on the webhook example: https://github.com/cert-manager/webhook-example
package main

// cspell:ignore cmapi cmacme klog
import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	ibclient "github.com/infobloxopen/infoblox-go-client/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	webhook "github.com/cert-manager/cert-manager/pkg/acme/webhook"
	whapi "github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"github.com/cert-manager/cert-manager/pkg/acme/webhook/cmd"
	cmmeta "github.com/cert-manager/cert-manager/pkg/apis/meta/v1"
	apiextensionsv1 "k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
	"k8s.io/klog/v2"
)

// GroupName is the API group name for the webhook, set via GROUP_NAME environment variable.
var GroupName = os.Getenv("GROUP_NAME")

func main() {
	if GroupName == "" {
		panic("GROUP_NAME must be specified")
	}

	klog.InfoS("CMI: GroupName is", "GroupName", GroupName)

	op, err := loadOperatorConfig(os.Getenv)
	if err != nil {
		klog.ErrorS(err, "CMI: Invalid operator configuration")
		os.Exit(1)
	}
	klog.InfoS("CMI: Operator configuration loaded",
		"hostPinned", op.Host != "",
		"viewPinned", op.View != "",
		"sslVerify", op.SSLVerify,
		"customCABundle", op.CAFile != "")
	if !op.SSLVerify {
		klog.InfoS("CMI: WARNING: TLS verification of the Infoblox server is disabled (infoblox.sslVerify=false)")
	}
	// This will register our custom DNS provider with the webhook serving
	// library, making it available as an API under the provided groupName.
	// You can register multiple DNS provider implementations with a single
	// webhook, where the Name() method will be used to disambiguate between
	// the different implementations.

	cmd.RunWebhookServer(GroupName, &customDNSProviderSolver{op: op})
}

// Validate the customDNSProviderSolver satisfies the interface that cert manager expects.
var _ webhook.Solver = (*customDNSProviderSolver)(nil)

// customDNSProviderSolver implements the provider-specific logic needed to
// 'present' an ACME challenge TXT record for your own DNS provider.
// To do so, it must implement the `github.com/cert-manager/cert-manager/pkg/acme/webhook.Solver`
// interface.
type customDNSProviderSolver struct {
	// If a Kubernetes 'clientset' is needed, you must:
	// 1. uncomment the additional `client` field in this structure below
	// 2. uncomment the "k8s.io/client-go/kubernetes" import at the top of the file
	// 3. uncomment the relevant code in the Initialize method below
	// 4. ensure your webhook's service account has the required RBAC role
	//    assigned to it for interacting with the Kubernetes APIs you need.
	client kubernetes.Interface

	// op is the operator configuration from the Helm chart. It is trusted;
	// the per-challenge Issuer config is not.
	op operatorConfig
}

// customDNSProviderConfig is a structure that is used to decode into when
// solving a DNS01 challenge.
// This information is provided by cert-manager, and may be a reference to
// additional configuration that's needed to solve the challenge for this
// particular certificate or issuer.
// This typically includes references to Secret resources containing DNS
// provider credentials, in cases where a 'multi-tenant' DNS solver is being
// created.
// If you do *not* require per-issuer or per-certificate configuration to be
// provided to your webhook, you can skip decoding altogether in favour of
// using CLI flags or similar to provide configuration.
//
// Anyone who can create an Issuer controls this config, so nothing in it is
// trusted: see resolveConnection for how it is combined with the operator
// configuration.
type customDNSProviderConfig struct {
	Host              string                   `json:"host"`
	Port              string                   `json:"port"`
	Version           string                   `json:"version"`
	UsernameSecretRef cmmeta.SecretKeySelector `json:"usernameSecretRef"`
	PasswordSecretRef cmmeta.SecretKeySelector `json:"passwordSecretRef"`
	View              string                   `json:"view"`
	// SslVerify is a pointer so that "not set" can default to true.
	SslVerify           *bool  `json:"sslVerify"`
	HTTPRequestTimeout  int    `json:"httpRequestTimeout"`
	HTTPPoolConnections int    `json:"httpPoolConnections"`
	GetUserFromVolume   bool   `json:"getUserFromVolume"`
	TTL                 uint32 `json:"ttl"`
	UseTTL              bool   `json:"useTtl"`
}

// Name is used as the name for this DNS solver when referencing it on the ACME
// Issuer resource.
// This should be unique **within the group name**, i.e. you can have two
// solvers configured with the same Name() **so long as they do not co-exist
// within a single webhook deployment**.
// For example, `cloudflare` may be used as the name of a solver.
func (c *customDNSProviderSolver) Name() string {
	return "infoblox-wapi"
}

// Present is responsible for actually presenting the DNS record with the
// DNS provider.
// This method should tolerate being called multiple times with the same value.
// cert-manager itself will later perform a self check to ensure that the
// solver has correctly configured the DNS provider.
func (c *customDNSProviderSolver) Present(ch *whapi.ChallengeRequest) error {
	klog.InfoS("CMI: Presenting DNS record", "DNS", ch.DNSName)
	cfg, err := loadConfig(ch.Config)
	if err != nil {
		klog.InfoS("CMI: Error loading config", "error", err.Error())
		return err
	}

	// Initialize ibclient
	ib, cs, err := c.getIbClient(&cfg, ch.ResourceNamespace, ch.AllowAmbientCredentials)
	if err != nil {
		klog.InfoS("CMI: Error getting Infoblox client", "error", err.Error())
		return err
	}

	// Find or create TXT record
	recordName := c.DeDot(ch.ResolvedFQDN)
	klog.InfoS("CMI: Record name", "name", recordName)

	klog.InfoS("CMI: Getting current txt record.", "key", ch.Key)
	recordRef, err := c.GetTXTRecord(ib, recordName, ch.Key, cs.View)
	klog.InfoS("CMI: Record ref after getting current txt record", "recordRef", recordRef)

	if err != nil {
		klog.InfoS("CMI: Error getting TXT record", "name", recordName, "error", err.Error())
		return err
	}

	// GetTXTRecord filters by both name AND text (ch.Key), so a non-empty
	// recordRef means a TXT record with this exact name and value already
	// exists. cert-manager calls Present repeatedly while a challenge is
	// pending, so treat that as success and return immediately. Deleting and
	// recreating an identical record is not only pointless, it briefly removes
	// the TXT value on every reconcile. When an apex domain and its wildcard are
	// validated together (e.g. example.com + *.example.com), both challenges
	// publish different values at the SAME _acme-challenge.example.com name; the
	// delete-before-recreate window can hide a sibling value from cert-manager's
	// self-check or Let's Encrypt's validation, causing intermittent failures.
	if recordRef != "" {
		klog.InfoS("CMI: TXT record already exists with the correct value, nothing to do", "name", recordName, "ref", recordRef)
		klog.InfoS("CMI: Done presenting for DNS record", "DNS", ch.DNSName)
		return nil
	}

	// Create the TXT record
	klog.InfoS("CMI: Creating TXT record", "name", recordName)
	recordRef, err = c.CreateTXTRecord(ib, recordName, ch.Key, cs.View, cfg.TTL, cfg.UseTTL)
	klog.InfoS("CMI: Record ref after creating txt record", "recordRef", recordRef)

	if err != nil {
		klog.InfoS("CMI: Error creating TXT record", "name", recordName, "error", err.Error())
		return err
	}

	klog.InfoS("CMI: Successfully created TXT record", "name", recordName, "ref", recordRef)

	klog.InfoS("CMI: Done presenting for DNS record", "DNS", ch.DNSName)
	return nil
}

// CleanUp should delete the relevant TXT record from the DNS provider console.
// If multiple TXT records exist with the same record name (e.g.
// _acme-challenge.example.com) then **only** the record with the same `key`
// value provided on the ChallengeRequest should be cleaned up.
// This is in order to facilitate multiple DNS validations for the same domain
// concurrently.
func (c *customDNSProviderSolver) CleanUp(ch *whapi.ChallengeRequest) error {
	klog.InfoS("CMI: Cleaning up")
	cfg, err := loadConfig(ch.Config)
	if err != nil {
		return err
	}

	// Initialize ibclient
	ib, cs, err := c.getIbClient(&cfg, ch.ResourceNamespace, ch.AllowAmbientCredentials)
	if err != nil {
		return err
	}

	// Find and delete TXT record
	recordName := c.DeDot(ch.ResolvedFQDN)

	recordRef, err := c.GetTXTRecord(ib, recordName, ch.Key, cs.View)
	if err != nil {
		return err
	}

	if recordRef == "" {
		klog.InfoS("CMI: TXT record not found, skipping deletion", "name", recordName, "text", ch.Key)
		return nil
	}

	err = c.DeleteTXTRecord(ib, recordRef)
	if err != nil {
		return err
	}
	klog.InfoS("CMI: Deleted TXT record", "name", recordName, "ref", recordRef)

	return nil
}

// Initialize will be called when the webhook first starts.
// This method can be used to instantiate the webhook, i.e. initialising
// ibections or warming up caches.
// Typically, the kubeClientConfig parameter is used to build a Kubernetes
// client that can be used to fetch resources from the Kubernetes API, e.g.
// Secret resources containing credentials used to authenticate with DNS
// provider accounts.
// The stopCh can be used to handle early termination of the webhook, in cases
// where a SIGTERM or similar signal is sent to the webhook process.
func (c *customDNSProviderSolver) Initialize(kubeClientConfig *rest.Config, _ <-chan struct{}) error {
	klog.InfoS("CMI: Initializing k8s client")
	cl, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		klog.InfoS("CMI: Error initializing k8s client.", "error", err.Error())
		return err
	}
	klog.InfoS("CMI: Initialized k8s client")
	c.client = cl

	return nil
}

// loadConfig is a small helper function that decodes JSON configuration into
// the typed config struct.
func loadConfig(cfgJSON *apiextensionsv1.JSON) (customDNSProviderConfig, error) {
	klog.InfoS("CMI: Loading config")

	cfg := customDNSProviderConfig{}
	// handle the 'base case' where no configuration has been provided
	if cfgJSON == nil {
		return cfg, nil
	}
	if err := json.Unmarshal(cfgJSON.Raw, &cfg); err != nil {
		return cfg, fmt.Errorf("CMI: Error decoding solver config: %w", err)
	}

	// Apply default values for fields that weren't set
	applyDefaults(&cfg)

	return cfg, nil
}

// applyDefaults sets default values for configuration fields that are zero/empty.
// This follows Go best practice of explicit default handling.
func applyDefaults(cfg *customDNSProviderConfig) {
	// Host, port, version and view are resolved against the operator
	// configuration in resolveConnection, which applies their defaults.
	if cfg.HTTPRequestTimeout <= 0 {
		cfg.HTTPRequestTimeout = 60
	}
	if cfg.HTTPPoolConnections <= 0 {
		cfg.HTTPPoolConnections = 10
	}
	if cfg.TTL == 0 {
		cfg.TTL = 300
	}
	// UseTTL stays false unless set, so by default records use the zone's TTL.
}

// getIbClient resolves the connection settings for one challenge, loads the
// credentials they allow, and returns an Infoblox client.
//
// Platform credentials (getUserFromVolume) are only used when cert-manager
// allows ambient credentials for the issuer, and only against the host the
// operator pinned in the Helm chart. Secret credentials are read from the
// Issuer's own namespace (or cert-manager's cluster resource namespace for a
// ClusterIssuer).
func (c *customDNSProviderSolver) getIbClient(cfg *customDNSProviderConfig, namespace string, allowAmbient bool) (ibclient.IBConnector, connectionSettings, error) {
	cs, err := resolveConnection(cfg, &c.op, allowAmbient)
	if err != nil {
		return nil, cs, err
	}

	var username, password string
	if cs.UseVolumeCredentials {
		klog.InfoS("CMI: Using platform credentials from the mounted Secret")
		username, password, err = readVolumeCredentials(c.op.CredentialsDir)
		if err != nil {
			return nil, cs, err
		}
	} else {
		klog.InfoS("CMI: Using credentials from Secret references", "namespace", namespace)
		username, err = c.getSecret(cfg.UsernameSecretRef, namespace)
		if err != nil {
			return nil, cs, err
		}
		password, err = c.getSecret(cfg.PasswordSecretRef, namespace)
		if err != nil {
			return nil, cs, err
		}
	}

	transportConfig, err := newTransportConfig(&cs, cfg.HTTPRequestTimeout, cfg.HTTPPoolConnections)
	if err != nil {
		return nil, cs, err
	}

	hostConfig := ibclient.HostConfig{
		Scheme:  "https",
		Host:    formatHost(cs.Host),
		Version: cs.Version,
		Port:    cs.Port,
	}
	authConfig := ibclient.AuthConfig{
		Username: username,
		Password: password,
	}

	ib, err := ibclient.NewConnector(hostConfig, authConfig, transportConfig, &ibclient.WapiRequestBuilder{}, &ibclient.WapiHttpRequestor{})
	if err != nil {
		klog.InfoS("CMI: Error creating Infoblox client", "error", err.Error())
		return nil, cs, err
	}

	return ib, cs, nil
}

// newTransportConfig builds the ibclient transport configuration.
//
// ibclient's NewTransportConfig fails open: if the CA file it is given cannot
// be read or parsed it logs the problem and returns a config with TLS
// verification disabled. The CA bundle is therefore validated here first, and
// the result is checked before it is used.
func newTransportConfig(cs *connectionSettings, timeout, poolConnections int) (ibclient.TransportConfig, error) {
	sslVerify := strconv.FormatBool(cs.SSLVerify)
	if cs.SSLVerify && cs.CAFile != "" {
		if _, err := loadCAPool(cs.CAFile); err != nil {
			return ibclient.TransportConfig{}, err
		}
		sslVerify = cs.CAFile
	}

	tc := ibclient.NewTransportConfig(sslVerify, timeout, poolConnections)
	if tc.SslVerify != cs.SSLVerify {
		return ibclient.TransportConfig{}, errors.New("cannot build the TLS configuration for the Infoblox connection")
	}
	return tc, nil
}

// Resolve the value of a secret given a SecretKeySelector with name and key parameters
func (c *customDNSProviderSolver) getSecret(sel cmmeta.SecretKeySelector, namespace string) (string, error) {
	klog.InfoS("CMI: Getting secret", "name", sel.Name, "namespace", namespace)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	secret, err := c.client.CoreV1().Secrets(namespace).Get(ctx, sel.Name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get secret %s/%s: %w", namespace, sel.Name, err)
	}

	secretData, ok := secret.Data[sel.Key]
	if !ok {
		return "", fmt.Errorf("key %s not found in secret %s/%s", sel.Key, namespace, sel.Name)
	}

	return strings.TrimSuffix(string(secretData), "\n"), nil
}

// Get the ref for TXT record in InfoBlox given its name, text and view
func (c *customDNSProviderSolver) GetTXTRecord(ib ibclient.IBConnector, name string, text string, view string) (string, error) {
	klog.InfoS("CMI: Getting TXT record", "name", name)
	var records []ibclient.RecordTXT
	recordTXT := ibclient.NewEmptyRecordTXT()
	params := map[string]string{
		"name": name,
		"text": text,
		"view": view,
	}
	err := ib.GetObject(recordTXT, "", ibclient.NewQueryParams(false, params), &records)
	klog.InfoS("CMI: Number of records is", "number", strconv.Itoa(len(records)))

	if len(records) > 0 {
		klog.InfoS("CMI: Found TXT record")
		return records[0].Ref, nil
	}

	// No records found - check if it's a NotFoundError (expected) or real error
	if _, ok := errors.AsType[*ibclient.NotFoundError](err); ok {
		klog.InfoS("CMI: No TXT record found. This can be normal for the first run.")
		return "", nil
	}

	if err != nil {
		return "", err
	}

	return "", nil
}

// Create a TXT record in Infoblox
func (c *customDNSProviderSolver) CreateTXTRecord(ib ibclient.IBConnector, name string, text string, view string, ttl uint32, useTTL bool) (string, error) {
	klog.InfoS("CMI: Creating TXT record", "name", name)

	recordTXT := ibclient.NewRecordTXT(view, "", name, text, ttl, useTTL, "", nil)
	klog.InfoS("CMI: RecordTXT", "recordTXT", recordTXT)
	return ib.CreateObject(recordTXT)
}

// Delete a TXT record in Infoblox by ref
func (c *customDNSProviderSolver) DeleteTXTRecord(ib ibclient.IBConnector, ref string) error {
	klog.InfoS("CMI: Deleting TXT record", "ref", ref)
	_, err := ib.DeleteObject(ref)

	return err
}

// DeDot removes the trailing dot from a fully qualified domain name.
func (c *customDNSProviderSolver) DeDot(fqdn string) string {
	klog.InfoS("CMI: Removing trailing dot")
	return strings.TrimSuffix(fqdn, ".")
}
