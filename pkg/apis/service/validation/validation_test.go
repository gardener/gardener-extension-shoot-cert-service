// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation_test

import (
	"github.com/gardener/gardener/extensions/pkg/controller"
	gardencorev1beta1 "github.com/gardener/gardener/pkg/apis/core/v1beta1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	gomegatypes "github.com/onsi/gomega/types"
	autoscalingv1 "k8s.io/api/autoscaling/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/gardener/gardener-extension-shoot-cert-service/pkg/apis/service"
	"github.com/gardener/gardener-extension-shoot-cert-service/pkg/apis/service/validation"
)

var _ = Describe("Validation", func() {
	var (
		zero         = 0
		one          = 1
		tru          = true
		testref      = "testref"
		wrongtestref = "not-existing-ref"
		empty        = ""
		nameservers  = "10.0.0.53:53,1.1.1.1,[2001:0db8:85a3:08d3::0370:7344]:8080,dns.server.test,dns.server.test.:53"
		invalid_ns   = "dns.server.te%st,dns.server.test:123456"
		cluster      = &controller.Cluster{
			Shoot: &gardencorev1beta1.Shoot{
				Spec: gardencorev1beta1.ShootSpec{
					Resources: []gardencorev1beta1.NamedResourceReference{
						{
							Name: "testref",
							ResourceRef: autoscalingv1.CrossVersionObjectReference{
								Kind:       "Secret",
								Name:       "referenced-secret",
								APIVersion: "v1",
							},
						},
					},
				},
			},
		}
	)
	DescribeTable("#ValidateCertConfigShoot",
		func(config service.CertConfig, match gomegatypes.GomegaMatcher) {
			err := validation.ValidateCertConfig(&config, cluster, "default-issuer")
			Expect(err).To(match)
		},
		Entry("No issuers", service.CertConfig{}, BeEmpty()),
		Entry("Invalid issuer", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:   "",
					Server: "",
					Email:  "",
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].name"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].server"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].email"),
			})),
		)),
		Entry("Duplicate issuer", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:   "issuer",
					Server: "https://acme-v02.api.letsencrypt.org/directory",
					Email:  "john@example.com",
				},
				{
					Name:   "issuer",
					Server: "https://acme-v02.api.acme.org",
					Email:  "john.doe@example.com",
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeDuplicate),
				"Field": Equal("issuers[1].name"),
			})),
		)),
		Entry("Issuer colliding with default issuer name", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:   "default-issuer",
					Server: "https://acme-v02.api.letsencrypt.org/directory",
					Email:  "john@example.com",
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].name"),
			})),
		)),
		Entry("Issuer colliding with default CA issuer secret name", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:   "default-issuer-ca",
					Server: "https://acme-v02.api.letsencrypt.org/directory",
					Email:  "john@example.com",
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].name"),
			})),
		)),
		Entry("Valid configuration", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:   "issuer",
					Server: "https://acme-v02.api.letsencrypt.org/directory",
					Email:  "john@example.com",
				},
			},
		}, BeEmpty()),
		Entry("Valid configuration with private key", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                 "issuer",
					Server:               "https://acme-v02.api.letsencrypt.org/directory",
					Email:                "john@example.com",
					PrivateKeySecretName: &testref,
				},
			},
		}, BeEmpty()),
		Entry("Invalid configuration with unmatched private key ref", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                 "issuer",
					Server:               "https://acme-v02.api.letsencrypt.org/directory",
					Email:                "john@example.com",
					PrivateKeySecretName: &wrongtestref,
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].privateKeySecretName"),
			})),
		)),
		Entry("Invalid request quota", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                "issuer",
					Server:              "https://acme-v02.api.letsencrypt.org/directory",
					Email:               "john@example.com",
					RequestsPerDayQuota: &zero,
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].requestsPerDayQuota"),
			})),
		)),
		Entry("Valid configuration with request quota", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                "issuer",
					Server:              "https://acme-v02.api.letsencrypt.org/directory",
					Email:               "john@example.com",
					RequestsPerDayQuota: &one,
				},
			},
		}, BeEmpty()),
		Entry("Valid configuration with external account binding and domains", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                "issuer",
					Server:              "https://acme-v02.api.letsencrypt.org/directory",
					Email:               "john@example.com",
					RequestsPerDayQuota: &one,
					ExternalAccountBinding: &service.ACMEExternalAccountBinding{
						KeyID:         "mykey",
						KeySecretName: testref,
					},
					SkipDNSChallengeValidation: &tru,
					Domains: &service.DNSSelection{
						Include: []string{"my.domain.com"},
					},
				},
			},
		}, BeEmpty()),
		Entry("Invalid configuration with incomplete external account binding", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                "issuer",
					Server:              "https://acme-v02.api.letsencrypt.org/directory",
					Email:               "john@example.com",
					RequestsPerDayQuota: &one,
					ExternalAccountBinding: &service.ACMEExternalAccountBinding{
						KeyID:         "",
						KeySecretName: "foo",
					},
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].externalAccountBinding.keyID"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].externalAccountBinding.keySecretName"),
			})),
		)),
		Entry("Invalid configuration with skipDNSChallengeValidation without EAB", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                       "issuer",
					Server:                     "https://acme-v02.api.letsencrypt.org/directory",
					Email:                      "john@example.com",
					RequestsPerDayQuota:        &one,
					SkipDNSChallengeValidation: &tru,
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].skipDNSChallengeValidation"),
			})),
		)),
		Entry("Valid configuration with precheck nameservers", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                "issuer",
					Server:              "https://acme-v02.api.letsencrypt.org/directory",
					Email:               "john@example.com",
					PrecheckNameservers: []string{"8.8.8.8", "8.8.4.4:53", "some.special.dns.server.:53", "2001:db8::1428:57ab", "[2001:db8::1428:57ab]:53"},
				},
			},
		}, BeEmpty()),
		Entry("Invalid configuration with invalid precheck nameservers", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:                "issuer",
					Server:              "https://acme-v02.api.letsencrypt.org/directory",
					Email:               "john@example.com",
					PrecheckNameservers: []string{"8.8.8", "8.8.4.4:100053", "some.special!.dns.server.:53", "2001:db8:1428:57ab"},
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].precheckNameservers[0]"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].precheckNameservers[1]"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].precheckNameservers[2]"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("issuers[0].precheckNameservers[3]"),
			})),
		)),
		Entry("DNSChallengeOnShoot", service.CertConfig{
			DNSChallengeOnShoot: &service.DNSChallengeOnShoot{
				Enabled:   true,
				Namespace: "",
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeRequired),
				"Field": Equal("dnsChallengeOnShoot.namespace"),
			})),
		)),
		Entry("Valid DNSChallengeOnShoot", service.CertConfig{
			DNSChallengeOnShoot: &service.DNSChallengeOnShoot{
				Enabled:   true,
				Namespace: "kube-system",
			},
		}, BeEmpty()),
		Entry("Valid PrecheckNameservers", service.CertConfig{
			PrecheckNameservers: &nameservers,
		}, BeEmpty()),
		Entry("Invalid PrecheckNameservers", service.CertConfig{
			PrecheckNameservers: &invalid_ns,
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":     Equal(field.ErrorTypeInvalid),
				"Field":    Equal("precheckNameservers[0]"),
				"BadValue": Equal("dns.server.te%st"),
				"Detail":   ContainSubstring("'dns.server.te%st' is no valid IP address or domain name"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":     Equal(field.ErrorTypeInvalid),
				"Field":    Equal("precheckNameservers[1]"),
				"BadValue": Equal("dns.server.test:123456"),
				"Detail":   Equal("'123456' is no valid port number"),
			})),
		)),
		Entry("Empty PrecheckNameservers", service.CertConfig{
			PrecheckNameservers: &empty,
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":   Equal(field.ErrorTypeInvalid),
				"Field":  Equal("precheckNameservers"),
				"Detail": Equal("must contain at least one DNS server address"),
			})),
		)),
		Entry("Valid NamespaceRestriction", service.CertConfig{
			NamespaceRestriction: &service.NamespaceRestriction{Enabled: true, AllowedTargetNamespaces: []string{"foo", "bar"}},
		}, BeEmpty()),
		Entry("AllowedTargetNamespaces set but disabled", service.CertConfig{
			NamespaceRestriction: &service.NamespaceRestriction{AllowedTargetNamespaces: []string{"foo"}},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeForbidden),
				"Field": Equal("namespaceRestriction.allowedTargetNamespaces"),
			})),
		)),
		Entry("Invalid and duplicate AllowedTargetNamespaces", service.CertConfig{
			NamespaceRestriction: &service.NamespaceRestriction{Enabled: true, AllowedTargetNamespaces: []string{"Invalid_NS", "foo", "foo"}},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeInvalid),
				"Field": Equal("namespaceRestriction.allowedTargetNamespaces[0]"),
			})),
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeDuplicate),
				"Field": Equal("namespaceRestriction.allowedTargetNamespaces[2]"),
			})),
		)),
	)
	DescribeTable("#ValidateCertConfigRuntimeCluster",
		func(config service.CertConfig, match gomegatypes.GomegaMatcher) {
			err := validation.ValidateCertConfig(&config, nil, "")
			Expect(err).To(match)
		},
		Entry("No issuers", service.CertConfig{}, BeEmpty()),
		Entry("Unsupported issuer", service.CertConfig{
			Issuers: []service.IssuerConfig{
				{
					Name:   "issuer",
					Server: "https://acme-v02.api.letsencrypt.org/directory",
					Email:  "john@example.com",
				},
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeForbidden),
				"Field": Equal("issuers"),
			})),
		)),
		Entry("Unsupported DNSChallengeOnShoot", service.CertConfig{
			DNSChallengeOnShoot: &service.DNSChallengeOnShoot{
				Enabled:   true,
				Namespace: "kube-system",
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeForbidden),
				"Field": Equal("dnsChallengeOnShoot"),
			})),
		)),
		Entry("Unsupported PrecheckNameservers", service.CertConfig{
			PrecheckNameservers: &nameservers,
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeForbidden),
				"Field": Equal("precheckNameservers"),
			})),
		)),
		Entry("Unsupported ShootIssuer", service.CertConfig{
			ShootIssuers: &service.ShootIssuers{
				Enabled: true,
			},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeForbidden),
				"Field": Equal("shootIssuers"),
			})),
		)),
		Entry("Unsupported Alerting", service.CertConfig{
			Alerting: &service.Alerting{},
		}, ConsistOf(
			PointTo(MatchFields(IgnoreExtras, Fields{
				"Type":  Equal(field.ErrorTypeForbidden),
				"Field": Equal("alerting"),
			})),
		)),
	)
})
