// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package service

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// CertConfig configuration resource
type CertConfig struct {
	metav1.TypeMeta

	// Issuers is the configuration for certificate issuers.
	Issuers []IssuerConfig

	// DNSChallengeOnShoot controls where the DNS entries for DNS01 challenges are created.
	// If not specified the DNS01 challenges are written to the control plane namespace on the seed.
	DNSChallengeOnShoot *DNSChallengeOnShoot

	// ShootIssuers contains enablement for issuers on shoot cluster
	// If specified, it overwrites the ShootIssuers settings of the service configuration.
	ShootIssuers *ShootIssuers

	// PrecheckNameservers is used to specify a comma-separated list of DNS servers for checking availability for DNS
	// challenge before calling ACME CA. Please consider to specify nameservers per issuer instead.
	PrecheckNameservers *string

	// Alerting contains configuration for alerting of certificate expiration.
	Alerting *Alerting

	// GenerateControlPlaneCertificate is a boolean flag to indicate if the control plane certificate should be generated.
	// This is only relevant for the Garden runtime or seed cluster.
	// If not specified, the default value is false.
	GenerateControlPlaneCertificate *bool

	// CAInjector holds enablement for the CA injector feature.
	CAInjector *CAInjector

	// NamespaceRestriction restricts the namespace of the certificate secret and issuer on the target cluster
	// and disables reuse of existing certificate secrets of the controller issuer across namespaces.
	// If enabled, a certificate can no longer reference an issuer in another namespace, and can only store
	// its secret in its own namespace or in one listed in AllowedTargetNamespaces.
	NamespaceRestriction *NamespaceRestriction
}

// NamespaceRestriction restricts the namespace of the certificate secret and issuer on the target cluster
// and disables reuse of existing certificate secrets of the controller issuer across namespaces.
type NamespaceRestriction struct {
	// Enabled enables the namespace restriction.
	Enabled bool
	// AllowedTargetNamespaces are additional namespaces allowed for storing the certificate secrets when enabled.
	AllowedTargetNamespaces []string
}

// Alerting contains configuration for alerting of certificate expiration.
type Alerting struct {
	// CertExpirationAlertDays are the number of days before the certificate expiration date an alert is triggered.
	CertExpirationAlertDays *int
}

// IssuerConfig contains information for certificate issuers.
type IssuerConfig struct {
	Name   string
	Server string
	Email  string
	// RequestsPerDayQuota sets quota for certificate requests per day
	RequestsPerDayQuota *int

	// PrivateKeySecretName is the secret name for the ACME private key.
	// If not provided, a new private key is generated.
	PrivateKeySecretName *string

	// ACMEExternalAccountBinding is a reference to a CA external account of the ACME server.
	ExternalAccountBinding *ACMEExternalAccountBinding

	// SkipDNSChallengeValidation marks that this issuer does not validate DNS challenges.
	// In this case no DNS entries/records are created for a DNS Challenge and DNS propagation
	// is not checked.
	SkipDNSChallengeValidation *bool

	// Domains optionally specifies domains allowed or forbidden for certificate requests
	Domains *DNSSelection

	// PrecheckNameservers overwrites the default precheck nameservers used for checking DNS propagation.
	// Format `host` or `host:port`, e.g. "8.8.8.8" same as "8.8.8.8:53" or "google-public-dns-a.google.com:53".
	PrecheckNameservers []string
}

// DNSChallengeOnShoot is used to create DNS01 challenges on shoot and not on seed.
type DNSChallengeOnShoot struct {
	Enabled   bool
	Namespace string
	DNSClass  *string
}

// DNSSelection is a restriction on the domains to be allowed or forbidden for certificate requests
type DNSSelection struct {
	// Include are domain names for which certificate requests are allowed (including any subdomains)
	Include []string
	// Exclude are domain names for which certificate requests are forbidden (including any subdomains)
	Exclude []string
}

// ACMEExternalAccountBinding is a reference to a CA external account of the ACME server.
type ACMEExternalAccountBinding struct {
	// keyID is the ID of the CA key that the External Account is bound to.
	KeyID string

	// KeySecretName is the secret name of the
	// Secret which holds the symmetric MAC key of the External Account Binding with data key 'hmacKey'.
	// The secret key stored in the Secret **must** be un-padded, base64 URL
	// encoded data.
	KeySecretName string
}

// ShootIssuers holds enablement for issuers on shoot cluster
// If specified, it overwrites the ShootIssuers settings of the service configuration.
type ShootIssuers struct {
	Enabled bool
}

// CAInjector holds enablement for the CA injector controllers.
// When enabled, the cert-controller-manager runs additional controllers that automatically
// populate the caBundle field of ValidatingWebhookConfiguration, MutatingWebhookConfiguration,
// CustomResourceDefinition (conversion webhooks), and APIService resources.
// The CA source is determined by annotations on these resources:
//   - cert.gardener.cloud/inject-ca-from: <namespace>/<certificate> — injects from a Certificate resource
//   - cert.gardener.cloud/inject-ca-from-secret: <namespace>/<secret> — injects directly from a Secret
type CAInjector struct {
	Enabled bool
}
