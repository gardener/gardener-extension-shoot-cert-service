// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	"net/url"
	"strings"

	"github.com/gardener/gardener/extensions/pkg/controller"
	"github.com/gardener/gardener/pkg/utils"
	"k8s.io/apimachinery/pkg/util/sets"
	apimachineryvalidation "k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/gardener/gardener-extension-shoot-cert-service/pkg/apis/config/validation"
	"github.com/gardener/gardener-extension-shoot-cert-service/pkg/apis/service"
)

// ValidateCertConfig validates the passed configuration instance. reservedIssuerName is the operator's
// default issuer name, which tenant issuers must not collide with.
func ValidateCertConfig(config *service.CertConfig, cluster *controller.Cluster, reservedIssuerName string) field.ErrorList {
	allErrs := field.ErrorList{}

	if cluster == nil {
		if len(config.Issuers) > 0 {
			allErrs = append(allErrs, field.Forbidden(field.NewPath("issuers"), "issuers are not allowed in extension on runtime cluster. You can only specify the default issuer in the 'runtimeClusterValues' of the gardener-extension-shoot-cert-service extension"))
		}
		if config.PrecheckNameservers != nil {
			allErrs = append(allErrs, field.Forbidden(field.NewPath("precheckNameservers"), "precheckNameservers are not allowed in extension on runtime cluster."))
		}
		if config.DNSChallengeOnShoot != nil {
			allErrs = append(allErrs, field.Forbidden(field.NewPath("dnsChallengeOnShoot"), "dnsChallengeOnShoot is not allowed in extension on runtime cluster."))
		}
		if config.ShootIssuers != nil {
			allErrs = append(allErrs, field.Forbidden(field.NewPath("shootIssuers"), "shootIssuers is not allowed in extension on runtime cluster."))
		}
		if config.Alerting != nil {
			allErrs = append(allErrs, field.Forbidden(field.NewPath("alerting"), "alerting is not allowed in extension on runtime cluster."))
		}
		return allErrs
	}

	allErrs = append(allErrs, validateIssuers(cluster, config.Issuers, reservedIssuerName, field.NewPath("issuers"))...)

	allErrs = append(allErrs, validateDNSChallengeOnShoot(config.DNSChallengeOnShoot, field.NewPath("dnsChallengeOnShoot"))...)

	allErrs = append(allErrs, validatePrecheckNameservers(config.PrecheckNameservers, field.NewPath("precheckNameservers"))...)

	allErrs = append(allErrs, validateNamespaceRestriction(config.NamespaceRestriction, field.NewPath("namespaceRestriction"))...)

	return allErrs
}

func validateNamespaceRestriction(nr *service.NamespaceRestriction, fldPath *field.Path) field.ErrorList {
	allErrs := field.ErrorList{}
	if nr == nil {
		return allErrs
	}
	if !nr.Enabled && len(nr.AllowedTargetNamespaces) > 0 {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("allowedTargetNamespaces"), "must not be set when namespace restriction is disabled"))
	}
	seen := sets.NewString()
	for i, ns := range nr.AllowedTargetNamespaces {
		nsFldPath := fldPath.Child("allowedTargetNamespaces").Index(i)
		for _, msg := range apimachineryvalidation.IsDNS1123Label(ns) {
			allErrs = append(allErrs, field.Invalid(nsFldPath, ns, msg))
		}
		if seen.Has(ns) {
			allErrs = append(allErrs, field.Duplicate(nsFldPath, ns))
		}
		seen.Insert(ns)
	}
	return allErrs
}

func validateIssuers(cluster *controller.Cluster, issuers []service.IssuerConfig, reservedIssuerName string, fldPath *field.Path) field.ErrorList {
	var (
		allErrs = field.ErrorList{}
		names   = sets.NewString()
	)

	for i, issuer := range issuers {
		indexFldPath := fldPath.Index(i)
		if issuer.Name == "" {
			allErrs = append(allErrs, field.Invalid(indexFldPath.Child("name"), issuer.Name, "must not be empty"))
		}
		// Collision with the operator's default issuer. The "-ca" variant collides
		// with the CA issuer's secret name.
		if reservedIssuerName != "" && (issuer.Name == reservedIssuerName || issuer.Name == reservedIssuerName+"-ca") {
			allErrs = append(allErrs, field.Invalid(indexFldPath.Child("name"), issuer.Name, "must not collide with the default issuer name or its CA secret"))
		}
		if names.Has(issuer.Name) {
			allErrs = append(allErrs, field.Duplicate(indexFldPath.Child("name"), issuer.Name))
		}
		if _, err := url.ParseRequestURI(issuer.Server); err != nil {
			allErrs = append(allErrs, field.Invalid(indexFldPath.Child("server"), issuer.Server, "must be a valid url"))
		}
		if !utils.TestEmail(issuer.Email) {
			allErrs = append(allErrs, field.Invalid(indexFldPath.Child("email"), issuer.Email, "must a valid email address"))
		}
		if issuer.PrivateKeySecretName != nil {
			detail := checkReferencedResource(cluster, *issuer.PrivateKeySecretName)
			if detail != "" {
				allErrs = append(allErrs, field.Invalid(indexFldPath.Child("privateKeySecretName"),
					*issuer.PrivateKeySecretName, detail))
			}
		}
		if issuer.ExternalAccountBinding != nil {
			if issuer.ExternalAccountBinding.KeyID == "" {
				allErrs = append(allErrs, field.Invalid(indexFldPath.Child("externalAccountBinding").Child("keyID"),
					issuer.ExternalAccountBinding.KeyID, "must not be empty"))
			}
			detail := checkReferencedResource(cluster, issuer.ExternalAccountBinding.KeySecretName)
			if detail != "" {
				allErrs = append(allErrs, field.Invalid(indexFldPath.Child("externalAccountBinding").Child("keySecretName"),
					issuer.ExternalAccountBinding.KeySecretName, detail))
			}
		}
		if issuer.SkipDNSChallengeValidation != nil && *issuer.SkipDNSChallengeValidation &&
			issuer.ExternalAccountBinding == nil {
			allErrs = append(allErrs, field.Invalid(indexFldPath.Child("skipDNSChallengeValidation"),
				*issuer.SkipDNSChallengeValidation, "is only allowed for external account binding"))
		}
		if issuer.RequestsPerDayQuota != nil && *issuer.RequestsPerDayQuota < 1 {
			allErrs = append(allErrs, field.Invalid(indexFldPath.Child("requestsPerDayQuota"), *issuer.RequestsPerDayQuota, "must be >= 1"))
		}
		if len(issuer.PrecheckNameservers) > 0 {
			for j, server := range issuer.PrecheckNameservers {
				if err := validation.ValidateNameserver(server); err != nil {
					allErrs = append(allErrs, field.Invalid(indexFldPath.Child("precheckNameservers").Index(j), server, err.Error()))
				}
			}
		}
		names.Insert(issuer.Name)
	}

	return allErrs
}

func checkReferencedResource(cluster *controller.Cluster, refname string) string {
	if cluster.Shoot == nil {
		return "shoot spec not set"
	}
	for _, ref := range cluster.Shoot.Spec.Resources {
		if ref.Name == refname {
			if ref.ResourceRef.Kind != "Secret" {
				return "expected secret resource"
			}
			return "" // ok
		}
	}
	return "referenced resource not found"
}

func validateDNSChallengeOnShoot(dnsChallenge *service.DNSChallengeOnShoot, fldPath *field.Path) field.ErrorList {
	allErrs := field.ErrorList{}

	if dnsChallenge != nil && dnsChallenge.Enabled {
		if dnsChallenge.Namespace == "" {
			allErrs = append(allErrs, field.Required(fldPath.Child("namespace"), "must provide namespace for writing DNS entries"))
		}
	}

	return allErrs
}

func validatePrecheckNameservers(precheckNameservers *string, fldPath *field.Path) field.ErrorList {
	allErrs := field.ErrorList{}
	if precheckNameservers != nil {
		servers := strings.Split(*precheckNameservers, ",")
		if len(servers) == 1 && len(servers[0]) == 0 {
			allErrs = append(allErrs, field.Invalid(fldPath, *precheckNameservers, "must contain at least one DNS server address"))
		} else {
			for i, server := range servers {
				if err := validation.ValidateNameserver(server); err != nil {
					allErrs = append(allErrs, field.Invalid(fldPath.Index(i), server, err.Error()))
				}
			}
		}
	}
	return allErrs
}
