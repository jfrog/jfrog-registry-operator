# JFrog Secret Rotator Operator Chart Changelog
All changes to this chart will be documented in this file.

## [3.1.4] - Dec 02, 2026
* Resolve regional STS endpoints for IRSA and EKS Pod Identity request signing, including AWS China endpoints.
* Pass the selected AWS region to JFrog Access when requesting tokens so validation uses the matching regional STS endpoint, fixing AWS China token exchange.

## [3.1.3] - Aug 25, 2026
* Bumping Golang (`1.26.0` to `1.26.7`) and dependency versions
* Fixed SCA findings:
  * CVE-2026-56865, CVE-2026-56864 (`golang.org/x/mod`)
  * CVE-2026-56852 (`golang.org/x/text`)
  * CVE-2026-46600 (`golang.org/x/net`)
  * XRAY-1032960 (`github.com/go-openapi/swag/jsonutils`)
  * XRAY-1032959 (`github.com/go-openapi/swag/yamlutils`)

## [3.1.2] - June 09, 2026
* Bumping up dependencies

## [3.1.1] - April 28, 2026
* Adding EKS Pod Identity support to the JFrog Registry Operator.
** By default, the operator automatically detects the setup and initiates secret rotation. No need to configure externally.
** To explicitly use Pod Identity only, update spec.authType to podIdentity.

## [3.0.0] - Dec 31, 2025
* Added namespaced scoped support jfrog registry operator, CR object level

## [2.1.5] - Nov 10, 2025
* Bumping Golang and dependency versions

## [2.1.1] - June 11, 2025
* Added subdomain support in registry operator `spec.artifactorySubdomains` [GH-34](https://github.com/jfrog/jfrog-registry-operator/pull/34)

## [2.1.0] - May 27, 2025
* Added support for `exchangedServiceAccounts`. Using this, multiple service accounts can be created, which can later be used in `serviceAccount.name` and `serviceAccount.namespace` in the custom resource
* Added permissions for `serviceaccounts` and `serviceaccounts/token` for the target service accounts.
* Removed support for operator-specific service account annotations support. Users can now create custom service accounts or use `exchangedServiceAccounts`.
* The operator's service account requires an optional ARN annotation. If the user does not configure any service account, they will need to update the annotation using `serviceAccount.annotations`
* Removed default labels from the deployment. Customers can now pass the required labels to avoid any duplication with Kustomize. [GH-32](https://github.com/jfrog/jfrog-registry-operator/issues/32)

## [2.0.0] - May 15, 2025
*** Important Changes ***
* In the custom resource, the introduced `spec.generatedSecrets` configuration typically involves specifying: `secretName` – the name of the Secret to be generated, and `secretType` – the type of Secret to generate (e.g., Docker, Generic)
* Scope: Scope can be anything (Optional)
* Note: Currently spec.secretName is supported but going forward this will be deprecated soon.

## [1.4.2] - Mar 26, 2025
* Release of jfrog-registry-operator `1.4.2`
* Added support for providing containerSecurityContext

## [1.4.1] - Sept 03, 2024
* Release of jfrog-registry-operator `1.4.1`

## [1.3.0] - Jul 17, 2024
* Release of jfrog-registry-operator `1.3.0`

## [1.2.0] - Jul 15, 2024
* Release of jfrog-registry-operator `1.2.0`

## [1.1.0] - Feb 1, 2024
* Updated README.md to create a namespace using `--create-namespace` as part of helm install

## [1.0.0] - Dec 12, 2023
* First release of jfrog-registry-operator `1.0.0`

## [1.0.1] - Dec 20, 2023
* Adding serviceMonitor to jfrog-registry-operator
