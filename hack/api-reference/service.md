<p>Packages:</p>
<ul>
<li>
<a href="#service.cert.extensions.gardener.cloud%2fv1alpha1">service.cert.extensions.gardener.cloud/v1alpha1</a>
</li>
</ul>

<h2 id="service.cert.extensions.gardener.cloud/v1alpha1">service.cert.extensions.gardener.cloud/v1alpha1</h2>
<p>

</p>

<h3 id="acmeexternalaccountbinding">ACMEExternalAccountBinding
</h3>


<p>
(<em>Appears on:</em><a href="#issuerconfig">IssuerConfig</a>)
</p>

<p>
ACMEExternalAccountBinding is a reference to a CA external account of the ACME server.
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>keyID</code></br>
<em>
string
</em>
</td>
<td>
<p>keyID is the ID of the CA key that the External Account is bound to.</p>
</td>
</tr>
<tr>
<td>
<code>keySecretName</code></br>
<em>
string
</em>
</td>
<td>
<p>KeySecretName is the secret name of the<br />Secret which holds the symmetric MAC key of the External Account Binding with data key 'hmacKey'.<br />The secret key stored in the Secret **must** be un-padded, base64 URL<br />encoded data.</p>
</td>
</tr>

</tbody>
</table>


<h3 id="alerting">Alerting
</h3>


<p>
(<em>Appears on:</em><a href="#certconfig">CertConfig</a>)
</p>

<p>
Alerting contains configuration for alerting of certificate expiration.
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>certExpirationAlertDays</code></br>
<em>
integer
</em>
</td>
<td>
<em>(Optional)</em>
<p>CertExpirationAlertDays are the number of days before the certificate expiration date an alert is triggered.</p>
</td>
</tr>

</tbody>
</table>


<h3 id="cainjector">CAInjector
</h3>


<p>
(<em>Appears on:</em><a href="#certconfig">CertConfig</a>)
</p>

<p>
CAInjector holds enablement for the CA injector controllers.
When enabled, the cert-controller-manager runs additional controllers that automatically
populate the caBundle field of ValidatingWebhookConfiguration, MutatingWebhookConfiguration,
CustomResourceDefinition (conversion webhooks), and APIService resources.
The CA source is determined by annotations on these resources:
  - cert.gardener.cloud/inject-ca-from: <namespace>/<certificate> — injects from a Certificate resource
  - cert.gardener.cloud/inject-ca-from-secret: <namespace>/<secret> — injects directly from a Secret
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>enabled</code></br>
<em>
boolean
</em>
</td>
<td>
<p></p>
</td>
</tr>

</tbody>
</table>


<h3 id="certconfig">CertConfig
</h3>


<p>
CertConfig configuration resource
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>issuers</code></br>
<em>
<a href="#issuerconfig">IssuerConfig</a> array
</em>
</td>
<td>
<p>Issuers is the configuration for certificate issuers.</p>
</td>
</tr>
<tr>
<td>
<code>dnsChallengeOnShoot</code></br>
<em>
<a href="#dnschallengeonshoot">DNSChallengeOnShoot</a>
</em>
</td>
<td>
<em>(Optional)</em>
<p>DNSChallengeOnShoot controls where the DNS entries for DNS01 challenges are created.<br />If not specified the DNS01 challenges are written to the control plane namespace on the seed.</p>
</td>
</tr>
<tr>
<td>
<code>shootIssuers</code></br>
<em>
<a href="#shootissuers">ShootIssuers</a>
</em>
</td>
<td>
<em>(Optional)</em>
<p>ShootIssuers contains enablement for issuers on shoot cluster<br />If specified, it overwrites the ShootIssuers settings of the service configuration.</p>
</td>
</tr>
<tr>
<td>
<code>precheckNameservers</code></br>
<em>
string
</em>
</td>
<td>
<em>(Optional)</em>
<p>PrecheckNameservers is used to specify a comma-separated list of DNS servers for checking availability for DNS<br />challenge before calling ACME CA. Please consider to specify nameservers per issuer instead.</p>
</td>
</tr>
<tr>
<td>
<code>alerting</code></br>
<em>
<a href="#alerting">Alerting</a>
</em>
</td>
<td>
<em>(Optional)</em>
<p>Alerting contains configuration for alerting of certificate expiration.</p>
</td>
</tr>
<tr>
<td>
<code>generateControlPlaneCertificate</code></br>
<em>
boolean
</em>
</td>
<td>
<em>(Optional)</em>
<p>GenerateControlPlaneCertificate is a boolean flag to indicate if the control plane certificate should be generated.<br />This is only relevant for the Garden runtime or seed cluster.<br />If not specified, the default value is false.</p>
</td>
</tr>
<tr>
<td>
<code>caInjector</code></br>
<em>
<a href="#cainjector">CAInjector</a>
</em>
</td>
<td>
<p>CAInjector holds enablement for the CA injector feature.</p>
</td>
</tr>
<tr>
<td>
<code>namespaceRestriction</code></br>
<em>
<a href="#namespacerestriction">NamespaceRestriction</a>
</em>
</td>
<td>
<em>(Optional)</em>
<p>NamespaceRestriction restricts the namespace of the certificate secret and issuer on the target cluster<br />and disables reuse of existing certificate secrets of the controller issuer across namespaces.<br />If enabled, a certificate can no longer reference an issuer in another namespace, and can only store<br />its secret in its own namespace or in one listed in AllowedTargetNamespaces.</p>
</td>
</tr>

</tbody>
</table>


<h3 id="dnschallengeonshoot">DNSChallengeOnShoot
</h3>


<p>
(<em>Appears on:</em><a href="#certconfig">CertConfig</a>)
</p>

<p>
DNSChallengeOnShoot is used to create DNS01 challenges on shoot and not on seed.
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>enabled</code></br>
<em>
boolean
</em>
</td>
<td>
<p></p>
</td>
</tr>
<tr>
<td>
<code>namespace</code></br>
<em>
string
</em>
</td>
<td>
<p></p>
</td>
</tr>
<tr>
<td>
<code>dnsClass</code></br>
<em>
string
</em>
</td>
<td>
<em>(Optional)</em>
<p></p>
</td>
</tr>

</tbody>
</table>


<h3 id="dnsselection">DNSSelection
</h3>


<p>
(<em>Appears on:</em><a href="#issuerconfig">IssuerConfig</a>)
</p>

<p>
DNSSelection is a restriction on the domains to be allowed or forbidden for certificate requests
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>include</code></br>
<em>
string array
</em>
</td>
<td>
<p>Include are domain names for which certificate requests are allowed (including any subdomains)</p>
</td>
</tr>
<tr>
<td>
<code>exclude</code></br>
<em>
string array
</em>
</td>
<td>
<p>Exclude are domain names for which certificate requests are forbidden (including any subdomains)</p>
</td>
</tr>

</tbody>
</table>


<h3 id="issuerconfig">IssuerConfig
</h3>


<p>
(<em>Appears on:</em><a href="#certconfig">CertConfig</a>)
</p>

<p>
IssuerConfig contains information for certificate issuers.
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>name</code></br>
<em>
string
</em>
</td>
<td>
<p></p>
</td>
</tr>
<tr>
<td>
<code>server</code></br>
<em>
string
</em>
</td>
<td>
<p></p>
</td>
</tr>
<tr>
<td>
<code>email</code></br>
<em>
string
</em>
</td>
<td>
<p></p>
</td>
</tr>
<tr>
<td>
<code>requestsPerDayQuota</code></br>
<em>
integer
</em>
</td>
<td>
<em>(Optional)</em>
<p>RequestsPerDayQuota sets quota for certificate requests per day</p>
</td>
</tr>
<tr>
<td>
<code>privateKeySecretName</code></br>
<em>
string
</em>
</td>
<td>
<em>(Optional)</em>
<p>PrivateKeySecretName is the secret name for the ACME private key.<br />If not provided, a new private key is generated.</p>
</td>
</tr>
<tr>
<td>
<code>externalAccountBinding</code></br>
<em>
<a href="#acmeexternalaccountbinding">ACMEExternalAccountBinding</a>
</em>
</td>
<td>
<em>(Optional)</em>
<p>ACMEExternalAccountBinding is a reference to a CA external account of the ACME server.</p>
</td>
</tr>
<tr>
<td>
<code>skipDNSChallengeValidation</code></br>
<em>
boolean
</em>
</td>
<td>
<em>(Optional)</em>
<p>SkipDNSChallengeValidation marks that this issuer does not validate DNS challenges.<br />In this case no DNS entries/records are created for a DNS Challenge and DNS propagation<br />is not checked.</p>
</td>
</tr>
<tr>
<td>
<code>domains</code></br>
<em>
<a href="#dnsselection">DNSSelection</a>
</em>
</td>
<td>
<em>(Optional)</em>
<p>Domains optionally specifies domains allowed or forbidden for certificate requests</p>
</td>
</tr>
<tr>
<td>
<code>precheckNameservers</code></br>
<em>
string array
</em>
</td>
<td>
<em>(Optional)</em>
<p>PrecheckNameservers overwrites the default precheck nameservers used for checking DNS propagation.<br />Format `host` or `host:port`, e.g. "8.8.8.8" same as "8.8.8.8:53" or "google-public-dns-a.google.com:53".</p>
</td>
</tr>

</tbody>
</table>


<h3 id="namespacerestriction">NamespaceRestriction
</h3>


<p>
(<em>Appears on:</em><a href="#certconfig">CertConfig</a>)
</p>

<p>
NamespaceRestriction restricts the namespace of the certificate secret and issuer on the target cluster
and disables reuse of existing certificate secrets of the controller issuer across namespaces.
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>enabled</code></br>
<em>
boolean
</em>
</td>
<td>
<p>Enabled enables the namespace restriction.</p>
</td>
</tr>
<tr>
<td>
<code>allowedTargetNamespaces</code></br>
<em>
string array
</em>
</td>
<td>
<em>(Optional)</em>
<p>AllowedTargetNamespaces are additional namespaces allowed for storing the certificate secrets when enabled.</p>
</td>
</tr>

</tbody>
</table>


<h3 id="shootissuers">ShootIssuers
</h3>


<p>
(<em>Appears on:</em><a href="#certconfig">CertConfig</a>)
</p>

<p>
ShootIssuers holds enablement for issuers on shoot cluster
If specified, it overwrites the ShootIssuers settings of the service configuration.
</p>

<table>
<thead>
<tr>
<th>Field</th>
<th>Description</th>
</tr>
</thead>
<tbody>

<tr>
<td>
<code>enabled</code></br>
<em>
boolean
</em>
</td>
<td>
<p></p>
</td>
</tr>

</tbody>
</table>


