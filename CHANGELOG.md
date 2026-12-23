## What's Changed

## 5.12.0 (December 23, 2026)

FEATURES:

* feat: add keycloak_client_scope_assignments data source by @vbouchaud in https://github.com/keycloak/terraform-provider-keycloak/pull/1837
* feat: add keycloak_authentication_execution_requirement resource by @nikowatari in https://github.com/keycloak/terraform-provider-keycloak/pull/1860

DEPRECATIONS:

* Deprecate client scope attributes in the keycloak_realm resource in favor of keycloak_client_scope_assignments by @vbouchaud in https://github.com/keycloak/terraform-provider-keycloak/pull/1837

IMPROVEMENTS:

* Update to Keycloak 26.8.4 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1858
* feat: add client_secret_wo to the social identity provider resources by @DrFaust92 in https://github.com/keycloak/terraform-provider-keycloak/pull/1838
* test: stabilize the ambiguous authentication execution requirement test by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1865
* test: fix flaky acceptance tests by @nikowatari in https://github.com/keycloak/terraform-provider-keycloak/pull/1863

BUG FIXES:

* fix: add provider_id to OIDC identity provider data and implement import test by @flow-of-water in https://github.com/keycloak/terraform-provider-keycloak/pull/1840
* fix: reject incomplete identity provider import IDs by @piguagua in https://github.com/keycloak/terraform-provider-keycloak/pull/1842
* fix(keycloak_required_action): keep the current priority when it is not set by @samuel7james in https://github.com/keycloak/terraform-provider-keycloak/pull/1839
* fix: read authorization resource attributes into state by @EliSauder in https://github.com/keycloak/terraform-provider-keycloak/pull/1824
* fix: add allow_utf8 field to Keycloak realm data source by @omarsamir27 in https://github.com/keycloak/terraform-provider-keycloak/pull/1677
* fix(keycloak_openid_client): do not send computed client_secret on update by @chernetskyi in https://github.com/keycloak/terraform-provider-keycloak/pull/1855
* fix(keycloak_openid_client): allow web_origins when only the JWT authorization grant is enabled by @tobiasfranke-ecolytiq in https://github.com/keycloak/terraform-provider-keycloak/pull/1851
* fix(keycloak_authentication_subflow): keep builtIn when updating a built-in flow by @nikowatari in https://github.com/keycloak/terraform-provider-keycloak/pull/1859
* fix: don't treat a 404 with a text or HTML body as a deleted resource by @cpesch in https://github.com/keycloak/terraform-provider-keycloak/pull/1821
* fix(keycloak_realm): accept an empty security_defenses block by @1Mangesh1 in https://github.com/keycloak/terraform-provider-keycloak/pull/1861
* fix: use exact authorization name lookups by @Breee in https://github.com/keycloak/terraform-provider-keycloak/pull/1867

Huge thanks to all the individuals who have contributed towards this release:

- [vbouchaud](https://github.com/vbouchaud)
- [flow-of-water](https://github.com/flow-of-water)
- [piguagua](https://github.com/piguagua)
- [samuel7james](https://github.com/samuel7james)
- [EliSauder](https://github.com/EliSauder)
- [DrFaust92](https://github.com/DrFaust92)
- [omarsamir27](https://github.com/omarsamir27)
- [chernetskyi](https://github.com/chernetskyi)
- [tobiasfranke-ecolytiq](https://github.com/tobiasfranke-ecolytiq)
- [nikowatari](https://github.com/nikowatari)
- [cpesch](https://github.com/cpesch)
- [1Mangesh1](https://github.com/1Mangesh1)
- [Breee](https://github.com/Breee)


## 5.11.0 (November 20, 2026)

FEATURES:

* feat: add organization support to group memberships and roles by @starwavex in https://github.com/keycloak/terraform-provider-keycloak/pull/1719
* feat(users_admin_permissions): add reset-password scope by @minionOfZuul in https://github.com/keycloak/terraform-provider-keycloak/pull/1728
* feat: support write-only realm SMTP passwords by @chernetskyi in https://github.com/keycloak/terraform-provider-keycloak/pull/1720
* feat: add keycloak_organization_admin_permissions resource (FGAP v2) by @flozano in https://github.com/keycloak/terraform-provider-keycloak/pull/1797
* feat: add keycloak_realm_keystore_custom resource by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1774
* feat: add keycloak_realm_keystore_ecdh_generated resource by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1764
* feat: unified keycloak_client_scope_assignments resource by @EliSauder in https://github.com/keycloak/terraform-provider-keycloak/pull/1801
* feat(realm): rename realms in place and add realm_internal_id to realm-scoped resources by @theo-ritense in https://github.com/keycloak/terraform-provider-keycloak/pull/1769

IMPROVEMENTS:

* docs: fix extra_config keys for keycloak_custom_identity_provider_mapper by @gberche-orange in https://github.com/keycloak/terraform-provider-keycloak/pull/1726
* test: prevent WebAuthn realm tests from selecting no signature algorithms by @samuel7james in https://github.com/keycloak/terraform-provider-keycloak/pull/1733
* feat: add display_on_consent_screen to OpenID and SAML client scopes by @pnag90 in https://github.com/keycloak/terraform-provider-keycloak/pull/1772
* test: add kc-admin-api scope to acceptance test clients for Keycloak 26.8.2 by @flozano in https://github.com/keycloak/terraform-provider-keycloak/pull/1796
* test: prevent gui_order tests from selecting zero by @CorneiZeR in https://github.com/keycloak/terraform-provider-keycloak/pull/1791
* Update to Keycloak 26.8.2 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1798
* ci: run Keycloak acceptance tests on PostgreSQL by @CorneiZeR in https://github.com/keycloak/terraform-provider-keycloak/pull/1802
* feat(keycloak_oidc_identity_provider): make authorization_url and token_url optional for provider IDs other than oidc by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1800
* feat(ldap_msad_user_account_control_mapper): add always_read_enabled_value_from_ldap by @marsluca in https://github.com/keycloak/terraform-provider-keycloak/pull/1770
* test: verify rejection of untrusted and missing mTLS client certificates by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1805
* feat: support import for keycloak_realm_client_policy_profile and keycloak_realm_client_policy_profile_policy by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1742
* feat(realm): support ordered WebAuthn signature algorithms by @rirze in https://github.com/keycloak/terraform-provider-keycloak/pull/1753
* feat(keycloak_identity_provider): support Keycloak 26.8 allow_admin_role_mapping by @ce-pschella in https://github.com/keycloak/terraform-provider-keycloak/pull/1758
* Improve realm renaming and internal ID addressing by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1818
* Update changelog and documentation to reflect a broken feature by @ChrisHubinger in https://github.com/keycloak/terraform-provider-keycloak/pull/824

BUG FIXES:

* fix(keycloak_realm): send organizations_enabled when it is false by @alviss7 in https://github.com/keycloak/terraform-provider-keycloak/pull/1760
* fix(keycloak_realm): send admin_permissions_enabled when it is false by @alviss7 in https://github.com/keycloak/terraform-provider-keycloak/pull/1761
* fix(keycloak_openid_client): apply authorization settings on update by @georgegkonis in https://github.com/keycloak/terraform-provider-keycloak/pull/1793
* fix: allow reading clients whose secrets are not accessible to the caller by @CorneiZeR in https://github.com/keycloak/terraform-provider-keycloak/pull/1785
* fix: send UNANIMOUS when a v1 scope permission omits decision_strategy by @lbarrosby in https://github.com/keycloak/terraform-provider-keycloak/pull/1803
* fix: return an error when root_ca_certificate contains no valid PEM certificate by @sarankumar1325 in https://github.com/keycloak/terraform-provider-keycloak/pull/1777
* fix(keycloak_realm): send offline_session_max_lifespan_enabled when it is false by @samuel7james in https://github.com/keycloak/terraform-provider-keycloak/pull/1730
* fix(keycloak_oidc_identity_provider): replace the resource when provider_id changes by @samuel7james in https://github.com/keycloak/terraform-provider-keycloak/pull/1729
* fix(keycloak_realm_user_profile): correctly read validator configurations containing numbers by @samuel7james in https://github.com/keycloak/terraform-provider-keycloak/pull/1790
* fix(keycloak_organization_memberships): skip managed members instead of failing by @FrancescoL96 in https://github.com/keycloak/terraform-provider-keycloak/pull/1789
* fix: only remove the specified client role when deleting a generic role mapper by @albarkauss in https://github.com/keycloak/terraform-provider-keycloak/pull/1787
* fix: use one mutex key per realm for client policy profile and policy writes by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1744
* fix(keycloak_realm_events): send an empty events_listeners list by @SAY-5 in https://github.com/keycloak/terraform-provider-keycloak/pull/1766
* fix: avoid dirty Terraform plans caused by masked authentication flow secrets in Keycloak 26.7.3 and 26.6.7 by @berni2288 in https://github.com/keycloak/terraform-provider-keycloak/pull/1765
* fix(role): clear stale composites when a composite role becomes a leaf role by @rirze in https://github.com/keycloak/terraform-provider-keycloak/pull/1754
* fix: use Keycloak defaults for omitted refresh-token attributes by @rirze in https://github.com/keycloak/terraform-provider-keycloak/pull/1747
* fix: only retry authentication execution deletion on HTTP 5xx responses by @theo-ritense in https://github.com/keycloak/terraform-provider-keycloak/pull/1771
* fix(ldap_user_federation): correctly handle the referral parameter by @demetthyl in https://github.com/keycloak/terraform-provider-keycloak/pull/1746
* fix: support bearer-only client configuration and client scope assignments by @rirze in https://github.com/keycloak/terraform-provider-keycloak/pull/1748
* fix(realm): preserve explicit realm reset values on updates by @rirze in https://github.com/keycloak/terraform-provider-keycloak/pull/1752
* fix(realm): show planned removal of externally configured SMTP passwords when an empty password is specified by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1825
* Redacted debug logs by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1826

DEPRECATIONS:

* Deprecate the split client-scope assignment resources in favor of `keycloak_client_scope_assignments` by @EliSauder in https://github.com/keycloak/terraform-provider-keycloak/pull/1801


Huge thanks to all the individuals who have contributed towards this release:

- [starwavex](https://github.com/starwavex)
- [alviss7](https://github.com/alviss7)
- [gberche-orange](https://github.com/gberche-orange)
- [minionOfZuul](https://github.com/minionOfZuul)
- [chernetskyi](https://github.com/chernetskyi)
- [samuel7james](https://github.com/samuel7james)
- [pnag90](https://github.com/pnag90)
- [flozano](https://github.com/flozano)
- [CorneiZeR](https://github.com/CorneiZeR)
- [georgegkonis](https://github.com/georgegkonis)
- [lbarrosby](https://github.com/lbarrosby)
- [sarankumar1325](https://github.com/sarankumar1325)
- [FrancescoL96](https://github.com/FrancescoL96)
- [albarkauss](https://github.com/albarkauss)
- [QuellcodeWanderer](https://github.com/QuellcodeWanderer)
- [SAY-5](https://github.com/SAY-5)
- [berni2288](https://github.com/berni2288)
- [rirze](https://github.com/rirze)
- [marsluca](https://github.com/marsluca)
- [theo-ritense](https://github.com/theo-ritense)
- [demetthyl](https://github.com/demetthyl)
- [ce-pschella](https://github.com/ce-pschella)
- [EliSauder](https://github.com/EliSauder)
- [ChrisHubinger](https://github.com/ChrisHubinger)
- [thomasdarimont](https://github.com/thomasdarimont)



## 5.10.0 (October 5, 2026)

FEATURES:

* feat: add keycloak_organization_memberships resource by @vlevshits in https://github.com/keycloak/terraform-provider-keycloak/pull/1656
* feat: add keycloak_realm_keystore_rsa_enc_generated resource by @Scholdan in https://github.com/keycloak/terraform-provider-keycloak/pull/1712

IMPROVEMENTS:

* Add write-only bind credential support for LDAP federation by @datenzar in https://github.com/keycloak/terraform-provider-keycloak/pull/1497
* feat(group_admin_permissions): add manage-membership-of-members and impersonate-members scopes by @baptistegh in https://github.com/keycloak/terraform-provider-keycloak/pull/1686
* Support copying built-in authentication flows by @theo-ritense in https://github.com/keycloak/terraform-provider-keycloak/pull/1688
* Support max_secondary_auth_failures in brute force detection by @theo-ritense in https://github.com/keycloak/terraform-provider-keycloak/pull/1682
* Update to KC 26.7.3 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1694
* feat(provider): add config map to keycloak_generic_client_authorization_policy by @alekc in https://github.com/keycloak/terraform-provider-keycloak/pull/1676
* feat: support import for client scope bindings and authentication bindings by @Scholdan in https://github.com/keycloak/terraform-provider-keycloak/pull/1708
* Update to KC26.7.4 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1709
* feat: Add write-only arguments for keycloak_user initial password by @sventorben in https://github.com/keycloak/terraform-provider-keycloak/pull/1706
* feat: support import for keycloak_realm_events by @Scholdan in https://github.com/keycloak/terraform-provider-keycloak/pull/1713
* Update to Keycloak 26.8.0 and 26.7.5 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1717
* Document Go 1.26 as the required development toolchain by @sschu with @Copilot in https://github.com/keycloak/terraform-provider-keycloak/pull/1697
* Add support for ephemeral/write-only arguments for keycloak_realm_keystore_rsa by @amarkevich in https://github.com/keycloak/terraform-provider-keycloak/pull/1714

BUG FIXES:

* fix: sort multivalue attribute values on keycloak_role and organization resource before diff by @starsep in https://github.com/keycloak/terraform-provider-keycloak/pull/1690
* fix(realm_client_registration_policy): let keycloak resolve the component parentId by @kchledowski in https://github.com/keycloak/terraform-provider-keycloak/pull/1683
* fix(realm): convert KeycloakBoolQuoted to bool in SMTP state map by @tbobm in https://github.com/keycloak/terraform-provider-keycloak/pull/1555
* fix: Add ability to update SMTP servers OAUTH client secret by @TrueTechy in https://github.com/keycloak/terraform-provider-keycloak/pull/1596
* fix: let keycloak resolve the parentId of all realm components by @kchledowski in https://github.com/keycloak/terraform-provider-keycloak/pull/1699
* Fix missing sensitive labels by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1723

Huge thanks to all the individuals who have contributed towards this release:

- [vlevshits](https://github.com/vlevshits)
- [Scholdan](https://github.com/Scholdan)
- [datenzar](https://github.com/datenzar)
- [baptistegh](https://github.com/baptistegh)
- [theo-ritense](https://github.com/theo-ritense)
- [alekc](https://github.com/alekc)
- [sventorben](https://github.com/sventorben)
- [amarkevich](https://github.com/amarkevich)
- [starsep](https://github.com/starsep)
- [kchledowski](https://github.com/kchledowski)
- [tbobm](https://github.com/tbobm)
- [TrueTechy](https://github.com/TrueTechy)

## 5.9.0 (July 31, 2026)

FEATURES:

* feat: tolerate empty server version on Keycloak 26.4+ (closes #1342) by @nlenepveu in https://github.com/keycloak/terraform-provider-keycloak/pull/1619
* Resource for OIDC Microsoft identity provider by @Laureatgrepi in https://github.com/keycloak/terraform-provider-keycloak/pull/1526
* feat: support import for realm default and optional client scopes by @nlenepveu in https://github.com/keycloak/terraform-provider-keycloak/pull/1618
* feat: support import for realm localization by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1627
* feat: align the workflow resource with WorkflowRepresentation by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1629
* feat: support include_in_openid_provider_metadata for openid client scope by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1633
* feat: add FGAPv2 admin permission resources and guard v1 resources by @sventorben in https://github.com/keycloak/terraform-provider-keycloak/pull/1606
* feat: add keycloak_realm_client_registration_policy resource and data source by @QuellcodeWanderer in https://github.com/keycloak/terraform-provider-keycloak/pull/1563
* feat: add generic client authorization policy resource and restore keycloak_openid_client_js_policy by @pboehm in https://github.com/keycloak/terraform-provider-keycloak/pull/1639
* feat: adds name-based import support for protocol mappers by @remcojansen in https://github.com/keycloak/terraform-provider-keycloak/pull/1647

IMPROVEMENTS:

* convert wo_version attributes to string by @dominiktopp in https://github.com/keycloak/terraform-provider-keycloak/pull/1559
* Document removal of Keycloak < 26.x Support in Changelog by @RafaelWO in https://github.com/keycloak/terraform-provider-keycloak/pull/1631
* Add `add_to_token_introspection` to keycloak_openid_group_membership_protocol_mapper and keycloak_openid_audience_protocol_mapper by @espenhaland in https://github.com/keycloak/terraform-provider-keycloak/pull/1630
* fix: gracefully handle 404 on delete for groups and users  by @Filirom1 in https://github.com/keycloak/terraform-provider-keycloak/pull/1637
* Add relative user creation DN by @antonarntz in https://github.com/keycloak/terraform-provider-keycloak/pull/1533
* feat(data/keycloak_group): add group_path attribute for precise nested group lookup by @ckyvra in https://github.com/keycloak/terraform-provider-keycloak/pull/1530
* docs(realm_localization): fix example and realm_id description by @Ripolin in https://github.com/keycloak/terraform-provider-keycloak/pull/1652
* Update to KC26.6.4 and KC26.7.0 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1659
* Deprecate require_resident_key config value in Realm WebAuthn settings (KC version 26.7.0) by @Laureatgrepi in https://github.com/keycloak/terraform-provider-keycloak/pull/1658
* Updated go dependencies and terraform version to 1.15.8 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1667

BUG FIXES:

* fix(custom_user_federation): keep all values of a multivalued config by @emmanuel in https://github.com/keycloak/terraform-provider-keycloak/pull/1649
* oidc idp: prevent client_secret from being cleared on update when using client_secret_wo by @plafue in https://github.com/keycloak/terraform-provider-keycloak/pull/1616

Huge thanks to all the individuals who have contributed towards this release:

- [nlenepveu](https://github.com/nlenepveu)
- [Laureatgrepi](https://github.com/Laureatgrepi)
- [thomasdarimont](https://github.com/thomasdarimont)
- [sventorben](https://github.com/sventorben)
- [QuellcodeWanderer](https://github.com/QuellcodeWanderer)
- [pboehm](https://github.com/pboehm)
- [remcojansen](https://github.com/remcojansen)
- [dominiktopp](https://github.com/dominiktopp)
- [RafaelWO](https://github.com/RafaelWO)
- [espenhaland](https://github.com/espenhaland)
- [Filirom1](https://github.com/Filirom1)
- [antonarntz](https://github.com/antonarntz)
- [ckyvra](https://github.com/ckyvra)
- [Ripolin](https://github.com/Ripolin)
- [emmanuel](https://github.com/emmanuel)
- [plafue](https://github.com/plafue)

## 5.8.0 (June 05, 2026)

BREAKING CHANGES:

* Remove support for Keycloak versions older than 26 [#1486](https://github.com/keycloak/terraform-provider-keycloak/pull/1486)
  * If you want to use this provider for older versions of Keycloak, please use terraform-provider-keycloak < 5.8.0

FEATURES:

* feat: add keycloak_workflow resource by @alexnuttinck in https://github.com/keycloak/terraform-provider-keycloak/pull/1505
* feat: enable passwordless passkeys attribute in realm resource by @8fuhst in https://github.com/keycloak/terraform-provider-keycloak/pull/1498
* Add openid client authorization regex policy by @ddroessler-ext in https://github.com/keycloak/terraform-provider-keycloak/pull/1463
* adds keycloak_spiffe_identity_provider resource by @marshallford in https://github.com/keycloak/terraform-provider-keycloak/pull/1569
* feat(google-idp): expose login_hint as top-level attribute by @springerigor in https://github.com/keycloak/terraform-provider-keycloak/pull/1589
* feat: Add support for Keycloak organization groups by @dmavrommatis in https://github.com/keycloak/terraform-provider-keycloak/pull/1607
* Add `keycloak_oidc_openshift_v4_identity_provider` resource by @jonesbusy in https://github.com/keycloak/terraform-provider-keycloak/pull/1536
* feat: add support for JWT Authorization Grant in openid clients by @maarous in https://github.com/keycloak/terraform-provider-keycloak/pull/1570
* Add keycloak_generic_protocol_mapper data source by @nlenepveu in https://github.com/keycloak/terraform-provider-keycloak/pull/1436

IMPROVEMENTS:

* 1485 drop support for outdated Keycloak versions by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1486
* Add `add_to_token_introspection` field to `keycloak_openid_user_attribute_protocol_mapper` by @siegenthalerroger in https://github.com/keycloak/terraform-provider-keycloak/pull/1472
* supports modifying brute force strategy by @remcojansen in https://github.com/keycloak/terraform-provider-keycloak/pull/1500
* Update to KC26.5.5 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1506
* Migrated to terraform-plugin-testing by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1518
* Make `client_id` optional for Signed JWT authentication by @slaskawi in https://github.com/keycloak/terraform-provider-keycloak/pull/1552
* 1574 update to KC26.6.1 and KC26.5.7 for KC26.5 branch by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1575
* add otp policy code reusable flag by @dominiktopp in https://github.com/keycloak/terraform-provider-keycloak/pull/1560
* Document allow_utf8 parameter for keycloak_realm smtp_server by @ingokuba in https://github.com/keycloak/terraform-provider-keycloak/pull/1583
* add `default_value` for `keycloak_realm_user_profile` by @matlipowski in https://github.com/keycloak/terraform-provider-keycloak/pull/1578
* feat: add "add_to_userinfo" and "add_to_token_introspection" to user session note mapper by @rruxandra in https://github.com/keycloak/terraform-provider-keycloak/pull/1610
* Update to KC26.6.3, dependency updates and minor refactoring by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1613

BUG FIXES:

* Fix/errors on example apply by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1481
* fix(user): ignore multi-valued attribute ordering to prevent drift by @michalvavrik in https://github.com/keycloak/terraform-provider-keycloak/pull/1511
* fix(scopes): prevent drift by validating default client scope existence by @michalvavrik in https://github.com/keycloak/terraform-provider-keycloak/pull/1512
* Fix using of computed values for client_secret_wo by allowing values unknown during the validation phase by @michalvavrik in https://github.com/keycloak/terraform-provider-keycloak/pull/1521
* fix(provider): set Host header via request.Host for additional_headers by @Newspicel in https://github.com/keycloak/terraform-provider-keycloak/pull/1543
* Fix algorithm field and parent_id resolution, add key_use field in keycloak_realm_keystore_java_keystore by @dzsibi in https://github.com/keycloak/terraform-provider-keycloak/pull/1544
* fix: sort multivalue attribute values on keycloak_group resource before diff by @danielnickels in https://github.com/keycloak/terraform-provider-keycloak/pull/1520
* fix(openid_client): allow clearing empty-string text fields by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1568
* fix: URL-encode path segments in groupParentId to support group names… by @NargiT in https://github.com/keycloak/terraform-provider-keycloak/pull/1525
* fix(openid-client): prevent stale client_secret in state from overwriting client_secret_wo by @plafue in https://github.com/keycloak/terraform-provider-keycloak/pull/1603
* fix: removes custom validation logic by @remcojansen in https://github.com/keycloak/terraform-provider-keycloak/pull/1604
* Only set want_authn_requests_signed to false when signature_algorithm is not explicitly set by @RichieB2B in https://github.com/keycloak/terraform-provider-keycloak/pull/1496

Huge thanks to all the individuals who have contributed towards this release:

- [alexnuttinck](https://github.com/alexnuttinck)
- [8fuhst](https://github.com/8fuhst)
- [ddroessler-ext](https://github.com/ddroessler-ext)
- [marshallford](https://github.com/marshallford)
- [springerigor](https://github.com/springerigor)
- [dmavrommatis](https://github.com/dmavrommatis)
- [jonesbusy](https://github.com/jonesbusy)
- [maarous](https://github.com/maarous)
- [nlenepveu](https://github.com/nlenepveu)
- [sschu](https://github.com/sschu)
- [siegenthalerroger](https://github.com/siegenthalerroger)
- [remcojansen](https://github.com/remcojansen)
- [slaskawi](https://github.com/slaskawi)
- [dominiktopp](https://github.com/dominiktopp)
- [ingokuba](https://github.com/ingokuba)
- [matlipowski](https://github.com/matlipowski)
- [rruxandra](https://github.com/rruxandra)
- [michalvavrik](https://github.com/michalvavrik)
- [Newspicel](https://github.com/Newspicel)
- [dzsibi](https://github.com/dzsibi)
- [danielnickels](https://github.com/danielnickels)
- [thomasdarimont](https://github.com/thomasdarimont)
- [NargiT](https://github.com/NargiT)
- [plafue](https://github.com/plafue)
- [RichieB2B](https://github.com/RichieB2B)

## 5.7.0 (February 20, 2026)

FEATURES:

* Signed JWT authentication by @slaskawi in https://github.com/keycloak/terraform-provider-keycloak/pull/1441
* feat: Improve support for openid_client_scope and saml_client_scope by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1475
* Feature: Add Kubernetes Identity Provider Resource by @Laureatgrepi in https://github.com/keycloak/terraform-provider-keycloak/pull/1467

IMPROVEMENTS:
* chore: execute goimports to format the code by @promalert in https://github.com/keycloak/terraform-provider-keycloak/pull/1429
* Complete support for SAML encryption details by @christopher-svensson-stegra in https://github.com/keycloak/terraform-provider-keycloak/pull/1430
* docs(realm): add missing documentation for admin_permissions_enabled by @mattef92 in https://github.com/keycloak/terraform-provider-keycloak/pull/1437
* Add shared mutex to KC Client and enforce locking for Realm Client Profiles and Policies by @rhigdon in https://github.com/keycloak/terraform-provider-keycloak/pull/1378
* Update to Keycloak 26.5.3 and terraform to 1.14.3 and small fixes by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1451
* Added nightly release runs by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1471
* added support for SAML want_authn_request_signed manual override by @dscham in https://github.com/keycloak/terraform-provider-keycloak/pull/1458
* Update to KC26.5.4 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1476
* Also set nightly tag on nightly builds by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1477
* chore(deps): bump com.gradleup.shadow from 9.3.0 to 9.3.1 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1434
* chore(deps): bump golang.org/x/net from 0.48.0 to 0.49.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1439
* chore(deps): bump gradle-wrapper from 9.0.0 to 9.3.0 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1448
* chore(deps): bump gradle-wrapper from 9.3.0 to 9.3.1 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1455
* chore(deps): bump gradle/actions from 5.0.0 to 5.0.1 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1454
* chore(deps): bump github.com/golang-jwt/jwt/v5 from 5.3.0 to 5.3.1 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1453
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.3.0 to 2.3.10 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1462
* chore(deps): bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.38.1 to 2.38.2 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1461
* chore(deps): bump golang.org/x/net from 0.49.0 to 0.50.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1468

BUG FIXES:

* 1426 fixed wrong authorization resource names in documentation by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1427
* fix: Improve handling of empty strings for description like fields by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1432
* Fixed artifact upload by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1473

Huge thanks to all the individuals who have contributed towards this release:

- [slaskawi](https://github.com/slaskawi)
- [Laureatgrepi](https://github.com/Laureatgrepi)
- [promalert](https://github.com/promalert)
- [christopher-svensson-stegra](https://github.com/christopher-svensson-stegra)
- [mattef92](https://github.com/mattef92)
- [rhigdon](https://github.com/rhigdon)
- [dscham](https://github.com/dscham)

## 5.6.0 (December 23, 2025)

FEATURES:

* feat: Add allowutf8 field to realm SMTP configuration by @yrd in https://github.com/keycloak/terraform-provider-keycloak/pull/1376
* Add missing datasource for authentication subflow by @ethan-k in https://github.com/keycloak/terraform-provider-keycloak/pull/1381
* Feat/add deletion_protection to keycloak realm by @tuankiettruong in https://github.com/keycloak/terraform-provider-keycloak/pull/1346
* feat: add missing max_temporary_lockouts for realm brute_force_protection by @tuankiettruong in https://github.com/keycloak/terraform-provider-keycloak/pull/1401
* feat: add require_dpop_bound_tokens to keycloak_openid_client by @tuankiettruong in https://github.com/keycloak/terraform-provider-keycloak/pull/1410
* feat(keycloak-group): add the attribute `description` by @vaerh in https://github.com/keycloak/terraform-provider-keycloak/pull/1413
* feat(provider): add facebook identity provider by @lekhmanrus in https://github.com/keycloak/terraform-provider-keycloak/pull/1415
* Add support for configuring SAML encryption algorithm by @christopher-svensson-stegra in https://github.com/keycloak/terraform-provider-keycloak/pull/1418

IMPROVEMENTS:

* support enabling fine grained permssion in realm resource  by @KyriosGN0 in https://github.com/keycloak/terraform-provider-keycloak/pull/1268
* feat: make organization domain field optional by @tuankiettruong in https://github.com/keycloak/terraform-provider-keycloak/pull/1394
* 1383 update to kc26.4.5 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1386
* Change OpenLDAP image to bitnamilegacy version by @lucakiebel in https://github.com/keycloak/terraform-provider-keycloak/pull/1369
* Enhance documentation for keycloak_openid_client_scope.include_in_token_scope by @RafaelWO in https://github.com/keycloak/terraform-provider-keycloak/pull/1367
* add connection_pooling params for userfederation by @mawenge in https://github.com/keycloak/terraform-provider-keycloak/pull/1374
* Configurable kid for keycloak_realm_keystore_rsa resource by @rruxandra in https://github.com/keycloak/terraform-provider-keycloak/pull/1301
* docs: add missing authorization resource documentation by @ethan-k in https://github.com/keycloak/terraform-provider-keycloak/pull/1391
* Updated to Terraform 1.14.0 and fixed another path normalization bug by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1392
* Add Debug var for LDAP/Kerberos Auth Module by @robson90 in https://github.com/keycloak/terraform-provider-keycloak/pull/1412
* 1421 update to KC26.4.7 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1422
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.2.20 to 2.2.21 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1361
* chore(deps): bump golang.org/x/crypto from 0.44.0 to 0.45.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1388
* chore(deps): bump actions/checkout from 5 to 6 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1393
* chore(deps): bump github.com/hashicorp/go-version from 1.7.0 to 1.8.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1399
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.2.21 to 2.3.0 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1420
* chore(deps): bump golang.org/x/net from 0.47.0 to 0.48.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1414
* chore(deps): bump com.gradleup.shadow from 9.2.2 to 9.3.0 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1408

BUG FIXES:

* set pkce_code_challenge_method in state during read by @ethan-k in https://github.com/keycloak/terraform-provider-keycloak/pull/1382
* fix: Use normalized Keycloak API path when querying group by path by @yrd in https://github.com/keycloak/terraform-provider-keycloak/pull/1385
* fix(openid_client): allow clearing description to empty string (fixes #1257) by @lucakiebel in https://github.com/keycloak/terraform-provider-keycloak/pull/1370
* Authorization block false diff on openid_client import by @ethan-k in https://github.com/keycloak/terraform-provider-keycloak/pull/1404
* fix keycloak_group_permissions - panic: interface conversion: interface {} is nil, not string by @consooo in https://github.com/keycloak/terraform-provider-keycloak/pull/1397

Huge thanks to all the individuals who have contributed towards this release:

- [yrd](https://github.com/yrd)
- [ethan-k](https://github.com/ethan-k)
- [tuankiettruong](https://github.com/tuankiettruong)
- [vaerh](https://github.com/vaerh)
- [lekhmanrus](https://github.com/lekhmanrus)
- [christopher-svensson-stegra](https://github.com/christopher-svensson-stegra)
- [KyriosGN0](https://github.com/KyriosGN0)
- [lucakiebel](https://github.com/lucakiebel)
- [RafaelWO](https://github.com/RafaelWO)
- [mawenge](https://github.com/mawenge)
- [rruxandra](https://github.com/rruxandra)
- [robson90](https://github.com/robson90)
- [consooo](https://github.com/consooo)

## 5.5.0 (October 13, 2025)

FEATURES:

* feat: add admin url variable to separate authn and admin api urls (forked and added reviewer suggestions) by @au-ee in https://github.com/keycloak/terraform-provider-keycloak/pull/1305
* provider/github: init OIDC provider for GitHub by @RaitoBezarius in https://github.com/keycloak/terraform-provider-keycloak/pull/1281
* Add support for mtls client cert auth by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1317
* feat: Add support for authentication with provided Keycloak Access Token (#1319) by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1320
* Add OAUTH authentication option to SMTP servers by @lucymcphail in https://github.com/keycloak/terraform-provider-keycloak/pull/1293
* [issue-1328] Add support for sub mapper by @ethan-k in https://github.com/keycloak/terraform-provider-keycloak/pull/1323
* Update to KC 26.3.3 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1292
* Update to KC 26.3.4 by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1316
* Update KC 26.3.5 and KC 26.4.0 by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1340

IMPROVEMENTS:

* Document client roles in default roles by @ingokuba in https://github.com/keycloak/terraform-provider-keycloak/pull/1295
* docs: add keycloak built-in required actions docs by @Download in https://github.com/keycloak/terraform-provider-keycloak/pull/1308
* Update gradle version to 9.0.0 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1291
* feat: update go toolchain to 1.24.4 by @LaughDonor in https://github.com/keycloak/terraform-provider-keycloak/pull/1307
* chore: added documentation of standard_token_exchange_enabled and allow_refresh_token_in_standard_token_exchange by @eicki in https://github.com/keycloak/terraform-provider-keycloak/pull/1296
* chore: Update terraform version in CI to 1.13.3 by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1321
* Update golang to 1.24, golang.org/x/net to v.0.44.0 and terraform-plu… by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1322
* chore(deps): bump github.com/golang-jwt/jwt/v5 from 5.2.3 to 5.3.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1269
* chore(deps): bump golang.org/x/net from 0.42.0 to 0.43.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1271
* chore(deps): bump goreleaser/goreleaser-action from 6.3.0 to 6.4.0 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1275
* chore(deps): bump actions/checkout from 4 to 5 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1276
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.2.0 to 2.2.10 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1278
* chore(deps): bump gradle/actions from 4.4.1 to 4.4.2 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1272
* chore(deps): bump com.gradleup.shadow from 8.3.8 to 9.1.0 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1288
* chore(deps): bump actions/github-script from 7 to 8 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1303
* chore(deps): bump actions/setup-go from 5 to 6 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1302
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.2.10 to 2.2.20 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1313
* chore(deps): bump gradle/actions from 4.4.2 to 4.4.3 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1311
* chore(deps): bump com.gradleup.shadow from 9.1.0 to 9.2.2 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1330
* chore(deps): bump gradle/actions from 4.4.3 to 5.0.0 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1336

BUG FIXES:

* fix: handles arrays and maps in client policy conditions (#1256) by @remcojansen in https://github.com/keycloak/terraform-provider-keycloak/pull/1338
* fix: Add missing standard_flow_enabled to OIDC client examples (#1325) by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1326
* Fix path for realm_localization documentation by @ingokuba in https://github.com/keycloak/terraform-provider-keycloak/pull/1314

Huge thanks to all the individuals who have contributed towards this release:

- [au-ee](https://github.com/au-ee)
- [RaitoBezarius](https://github.com/RaitoBezarius)
- [lucymcphail](https://github.com/lucymcphail)
- [ethan-k](https://github.com/ethan-k)
- [ingokuba](https://github.com/ingokuba)
- [Download](https://github.com/Download)
- [LaughDonor](https://github.com/LaughDonor)
- [eicki](https://github.com/eicki)
- [KyriosGN0](https://github.com/KyriosGN0)
- [remcojansen](https://github.com/remcojansen)

## 5.4.0 (July 28, 2025)

FEATURES:

* Update to KC26.3.2 (#1259) by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1260
* Add support for fetchRoles in keycloak_openid_client_role_policy resource by @elshirak in https://github.com/keycloak/terraform-provider-keycloak/pull/1241
* Support signed jwt client auth type by @tuankiettruong in https://github.com/keycloak/terraform-provider-keycloak/pull/1250

IMPROVEMENTS:

* Rename realm_client_policy_profile_profile.md by @mawenge in https://github.com/keycloak/terraform-provider-keycloak/pull/1249
* docs: Add mention of keycloak_authentication_bindings to realm authentication settings by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1255
* docs: add example to keycloak_custom_identity_provider_mapper docs about how use the group mapper  by @KyriosGN0 in https://github.com/keycloak/terraform-provider-keycloak/pull/1251
* Add import instructions & example for client_scope by @ajoga in https://github.com/keycloak/terraform-provider-keycloak/pull/1248
* Add RSA_SHAxxx_MGF1 signature algorithms to SAML identity provider config by @yrd in https://github.com/keycloak/terraform-provider-keycloak/pull/1199
* chore(deps): bump golang.org/x/net from 0.41.0 to 0.42.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1247
* chore(deps): bump github.com/golang-jwt/jwt/v5 from 5.2.2 to 5.2.3 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1261

BUG FIXES:

* Fix/1246 group names with slash dont work by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1252

Huge thanks to all the individuals who have contributed towards this release:

- [yrd](https://github.com/yrd)
- [ajoga](https://github.com/ajoga)
- [KyriosGN0](https://github.com/KyriosGN0)
- [elshirak](https://github.com/elshirak)
- [tuankiettruong](https://github.com/tuankiettruong)
- [mawenge](https://github.com/mawenge)

## 5.3.0 (July 11, 2025)

FEATURES:

* Add support for ephemeral/write-only arguments for keycloak_oidc_identity_provider & keycloak_openid_client by @refucktor in https://github.com/keycloak/terraform-provider-keycloak/pull/1190
* Update to KC26.2.5 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1214
* Add support for Standard Token Exchange configuration in OpenID Clients by @sventorben in https://github.com/keycloak/terraform-provider-keycloak/pull/1189
* Feat: support organization feature by @tuankiettruong in https://github.com/keycloak/terraform-provider-keycloak/pull/1209
* feat: Enable importing user by username by @viniciusd in https://github.com/keycloak/terraform-provider-keycloak/pull/1113
* expose EnableStandardTokenExchange  and allow refresh token in standard token exchange in keycloak_openid_client  by @KyriosGN0 in https://github.com/keycloak/terraform-provider-keycloak/pull/1229
* feat: Add new resources for realm client policy profiles by @laureat-natzka in https://github.com/keycloak/terraform-provider-keycloak/pull/1138
* Openid client secret rotation by @laureat-natzka in https://github.com/keycloak/terraform-provider-keycloak/pull/1234
* 1235 update for KC26.3.0 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1236
* feat: support role IDs in default role resource by @horus in https://github.com/keycloak/terraform-provider-keycloak/pull/764

IMPROVEMENTS:

* feat(protocol-mapper): add "add to token introspection" flag for realm role protocol mapper by @maxjoehnk in https://github.com/keycloak/terraform-provider-keycloak/pull/947
* Add support for disableTypeClaimCheck by @ybasket in https://github.com/keycloak/terraform-provider-keycloak/pull/1181
* optimize resolving `ParentId` property with group-by-path API by @kherock in https://github.com/keycloak/terraform-provider-keycloak/pull/1225
* Use the ID from the user imported via username by @viniciusd in https://github.com/keycloak/terraform-provider-keycloak/pull/1228
* 1242 update to KC26.3.1 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1243
* chore(deps): bump dario.cat/mergo from 1.0.1 to 1.0.2 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1196
* chore(deps): bump golang.org/x/net from 0.39.0 to 0.40.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1197
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.1.20 to 2.1.21 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1203
* chore(deps): bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.36.1 to 2.37.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1202
* chore(deps): bump gradle/actions from 4.3.1 to 4.4.0 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1204
* chore(deps): bump golang.org/x/net from 0.40.0 to 0.41.0 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1216
* chore(deps): bump github.com/cloudflare/circl from 1.6.0 to 1.6.1 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1219
* chore(deps): bump gradle/actions from 4.4.0 to 4.4.1 in /.github/workflows by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1220
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.1.21 to 2.2.0 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1231
* chore(deps): bump com.gradleup.shadow from 8.3.6 to 8.3.7 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1230
* chore(deps): bump github.com/hashicorp/go-retryablehttp from 0.7.7 to 0.7.8 by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1224
* chore(deps): bump com.gradleup.shadow from 8.3.7 to 8.3.8 in /custom-user-federation-example by @dependabot[bot] in https://github.com/keycloak/terraform-provider-keycloak/pull/1237

BUG FIXES:

* Docs: Updated Markdown to format correctly by @bubbletroubles in https://github.com/keycloak/terraform-provider-keycloak/pull/1201
* Removed feature override so KC_FEATURES environment variable is used by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1232

Huge thanks to all the individuals who have contributed towards this release:

- [refucktor](https://github.com/refucktor)
- [bubbletroubles](https://github.com/bubbletroubles)
- [sventorben](https://github.com/sventorben)
- [maxjoehnk](https://github.com/maxjoehnk)
- [ybasket](https://github.com/ybasket)
- [kherock](https://github.com/kherock)
- [tuankiettruong](https://github.com/tuankiettruong)
- [viniciusd](https://github.com/viniciusd)
- [KyriosGN0](https://github.com/KyriosGN0)
- [laureat-natzka](https://github.com/laureat-natzka)
- [horus](https://github.com/horus)

## 5.2.0 (April 14, 2025)

FEATURES:

* Feature/423 add hardcoded attribute mapper by @angeloxx in https://github.com/keycloak/terraform-provider-keycloak/pull/950
* feat: Add option to configure always_display_in_console for clients by @mchittka in https://github.com/keycloak/terraform-provider-keycloak/pull/1114
* Feature/keycloak_required_action config values by @laureat-natzka in https://github.com/keycloak/terraform-provider-keycloak/pull/996
* feat: add all supported alogithms for rsa-enc keystore by @tboerger in https://github.com/keycloak/terraform-provider-keycloak/pull/1092
* feat: add consent required flag on saml clients by @frpicard in https://github.com/keycloak/terraform-provider-keycloak/pull/1130
* 1093 added support for KC26.1.0 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1094
* feat: add openid_client_authorization_client_scope_policy resource by @fitbeard in https://github.com/keycloak/terraform-provider-keycloak/pull/1128
* feat: add realm translation resource by @jonathandavies-CS in https://github.com/keycloak/terraform-provider-keycloak/pull/1123
* 1149 update to KC26.1.4 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1150
* Add tests for saml aggregate attributes by @robson90 in https://github.com/keycloak/terraform-provider-keycloak/pull/1171
* Allow the alias of Google IdP to be set by @irby in https://github.com/keycloak/terraform-provider-keycloak/pull/1177
* feat: add identity provider hardcoded group mapper by @gkfabs in https://github.com/keycloak/terraform-provider-keycloak/pull/886
* feat: Support extra_origins in web_authn_policy and web_authn_passwordless_policy by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1173

IMPROVEMENTS:

* 1100 run ci on release branches by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1101
* Adds support for the ExcludeIssuerFromAuthResponse option on OpenIdClient by @sebght in https://github.com/keycloak/terraform-provider-keycloak/pull/934
* chore(deps): bump golang.org/x/net from 0.33.0 to 0.36.0 by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1145
* Fixed SHA commit values for non-GH GH actions by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1151
* Create dependabot.yml by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1152
* chore(deps): bump com.gradleup.shadow from 8.3.0 to 8.3.6 in /custom-user-federation-example by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1157
* Feature/update go 1.23 by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1158
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.0.20 to 2.1.10 in /custom-user-federation-example by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1156
* chore(deps): bump org.jetbrains.kotlin.jvm from 2.1.10 to 2.1.20 in /custom-user-federation-example by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1160
* fix: reuse TCP Connection by @Filirom1 in https://github.com/keycloak/terraform-provider-keycloak/pull/1163
* Retry on timeout, when server doesn't respond by @Filirom1 in https://github.com/keycloak/terraform-provider-keycloak/pull/1161
* chore(deps): bump crazy-max/ghaction-import-gpg from 6.2.0 to 6.3.0 in /.github/workflows by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1168
* chore(deps): bump gradle/actions from 4.3.0 to 4.3.1 in /.github/workflows by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1167
* chore(deps): bump golang.org/x/net from 0.37.0 to 0.38.0 by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1165
* chore(deps): bump goreleaser/goreleaser-action from 6.2.1 to 6.3.0 in /.github/workflows by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1166
* Increase MaxIdleConnsPerHost in http.Transport by @Filirom1 in https://github.com/keycloak/terraform-provider-keycloak/pull/1169
* chore(deps): bump golang.org/x/net from 0.38.0 to 0.39.0 by @dependabot in https://github.com/keycloak/terraform-provider-keycloak/pull/1183

BUG FIXES:

* 1091 fixed provider crash with initial_login set to false by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1097
* 1099 fix multi-valued user attributes cannot be enabled by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1106
* doc: fix token exchange doc urls by @emouty in https://github.com/keycloak/terraform-provider-keycloak/pull/1105
* fix: fix the wrong error return value by @drawdrop in https://github.com/keycloak/terraform-provider-keycloak/pull/1134
* fix: Render json `null` to indicate an empty value of type KeycloakSliceHashDelimited (#1142). by @thomasdarimont in https://github.com/keycloak/terraform-provider-keycloak/pull/1144
* 1146 removed vulnerable github action tj-actions/changed-files by @sschu in https://github.com/keycloak/terraform-provider-keycloak/pull/1147
* fix: Typo in realm_keys.md by @simonregn in https://github.com/keycloak/terraform-provider-keycloak/pull/1174

Huge thanks to all the individuals who have contributed towards this release:

- [@angeloxx](https://github.com/angeloxx)
- [@mchittka](https://github.com/mchittka)
- [@laureat-natzka](https://github.com/laureat-natzka)
- [@tboerger](https://github.com/tboerger)
- [@frpicard](https://github.com/frpicard)
- [@fitbeard](https://github.com/fitbeard)
- [@jonathandavies-CS](https://github.com/jonathandavies-CS)
- [@robson90](https://github.com/robson90)
- [@irby](https://github.com/irby)
- [@gkfabs](https://github.com/gkfabs)
- [@Filirom1](https://github.com/Filirom1)
- [@emouty](https://github.com/emouty)
- [@drawdrop](https://github.com/drawdrop)
- [@simonregn](https://github.com/simonregn)

## 5.1.0 (January 24, 2025)

FEATURES:

* feat: allow configuration of display_name for oidc identity providers ([#1033](https://github.com/keycloak/terraform-provider-keycloak/pull/1033))
* Configure default and optional client scopes per realm via dedicated resources ([#1079](https://github.com/keycloak/terraform-provider-keycloak/pull/1079))

IMPROVEMENTS:

* Ignore changes on markdown files in pipeline triggers ([#1070](https://github.com/keycloak/terraform-provider-keycloak/pull/1070))
* Updated KC26 version to KC26.0.8 ([#1075](https://github.com/keycloak/terraform-provider-keycloak/pull/1075))
* Add aggregate attributes flag to keycloak_saml_user_attribute_protocol_mapper ([#1080](https://github.com/keycloak/terraform-provider-keycloak/pull/1080))
* 1073 add organization setting to realm ([#1076](https://github.com/keycloak/terraform-provider-keycloak/pull/1076))
* refactor: speed up audience mapper validation ([#961](https://github.com/keycloak/terraform-provider-keycloak/pull/961))
* 1067 Add first broker login flow to authentication flow bindings ([#1084](https://github.com/keycloak/terraform-provider-keycloak/pull/1084))

BUG FIXES:

* chore: Remove temporary note from readme.md ([#1068](https://github.com/keycloak/terraform-provider-keycloak/pull/1068))
* fix: allow definition of multivalued user profile attributes ([#1071](https://github.com/keycloak/terraform-provider-keycloak/pull/1071))
* chore: fixed deprecation warning in release pipeline ([#1072](https://github.com/keycloak/terraform-provider-keycloak/pull/1072))

Huge thanks to all the individuals who have contributed towards this release:

- [@bnjns](https://github.com/bnjns)
- [@pboehm](https://github.com/pboehm)
- [@robson90](https://github.com/robson90)
- [@sybereal](https://github.com/sybereal)

## 5.0.0 (January 13, 2025)

FEATURES:

- Fix user & userprofile tests ([#1042](https://github.com/keycloak/terraform-provider-keycloak/pull/1042))
- add support for keycloak version up to current (26.0.7) ([#1028](https://github.com/keycloak/terraform-provider-keycloak/pull/1028))
- feat:(roles): Importable role by rolename ([#1043](https://github.com/keycloak/terraform-provider-keycloak/pull/1043))
- feat(user): Importable user by username ([#1041](https://github.com/keycloak/terraform-provider-keycloak/pull/1041))
- feat(authFlow): added optional priority ([#1040](https://github.com/keycloak/terraform-provider-keycloak/pull/1040))
- feat: Recognise the 'apple' provider ID in attribute importer mapper ([#1036](https://github.com/keycloak/terraform-provider-keycloak/pull/1036))
- Add support for remote debugging ([#1048](https://github.com/keycloak/terraform-provider-keycloak/pull/1048))
- unit tests are now working with KC 21 to 26 ([#1028](https://github.com/keycloak/terraform-provider-keycloak/pull/1028))
	- Please check IdP provider sync mode as the default has changed to "LEGACY"
	- Keycloak 25: SAML clients have a default 'saml_organization'. If 'saml_organization' isn't specified in the provider configuration, the provider will delete this scope.

IMPROVEMENTS:

- Add attribute_force_default to ldap_user_attribute_mapper ([#1057](https://github.com/keycloak/terraform-provider-keycloak/pull/1057))
- chore: Ignore local scratch dir ([#1063](https://github.com/keycloak/terraform-provider-keycloak/pull/1063))
- Code cleanups ([#1050](https://github.com/keycloak/terraform-provider-keycloak/pull/1050))
- Updated dependencies ([#1051](https://github.com/keycloak/terraform-provider-keycloak/pull/1051))
- Updated example to KC26.0.7 ([#1046](https://github.com/keycloak/terraform-provider-keycloak/pull/1046))
- update golang.org/x/net and golang.org/x/crypto ([#1034](https://github.com/keycloak/terraform-provider-keycloak/pull/1034))
- Update index.md: The default client timeout is 15 seconds ([#1018](https://github.com/keycloak/terraform-provider-keycloak/pull/1018))
- Small readme fixed and version updates ([#1035](https://github.com/keycloak/terraform-provider-keycloak/pull/1035))
- Update expired certificates ([#1045](https://github.com/keycloak/terraform-provider-keycloak/pull/1045))
- Fixed examples and user-federation-example ([#1039](https://github.com/keycloak/terraform-provider-keycloak/pull/1039))

BUG FIXES:

- Prevent force replacing resources when `import` value in state is nil ([#1054](https://github.com/keycloak/terraform-provider-keycloak/pull/1054))
- fix: Revise Keycloak environment handling (#1061) ([#1062](https://github.com/keycloak/terraform-provider-keycloak/pull/1062))
- fix: Revise Keycloak debugging configuration (#1059) ([#1060](https://github.com/keycloak/terraform-provider-keycloak/pull/1060))

Huge thanks to all the individuals who have contributed towards this release:

- [@AbrohamLincoln](https://github.com/AbrohamLincoln)
- [@denniskniep](https://github.com/denniskniep)
- [@giner](https://github.com/giner)
- [@greed42](https://github.com/greed42)
- [@markus-qvest-seidl](https://github.com/markus-qvest-seidl)
- [@sschum](https://github.com/sschum)
- [@kherock](https://github.com/kherock)
- [@Vincevrp](https://github.com/Vincevrp)

## 4.5.0 (December 6, 2024)

IMPROVEMENTS:

- various dependency and readme updates ([#1014](https://github.com/keycloak/terraform-provider-keycloak/pull/1014), [#1015](https://github.com/keycloak/terraform-provider-keycloak/pull/1015), [#1022](https://github.com/keycloak/terraform-provider-keycloak/pull/1022), [#1024](https://github.com/keycloak/terraform-provider-keycloak/pull/1024))
- move to the Keycloak organization ([#1017](https://github.com/keycloak/terraform-provider-keycloak/pull/1017))
- update go to 1.22 ([#1013](https://github.com/keycloak/terraform-provider-keycloak/pull/1013))
- update license for project to Apache 2.0 [#1002](https://github.com/keycloak/terraform-provider-keycloak/pull/1002)

Huge thanks to everybody supporting the license change to Apache 2.0!

## 4.4.0 (January 8, 2024)

FEATURES:

- new resource: `keycloak_ldap_custom_mapper` ([#863](https://github.com/mrparkers/terraform-provider-keycloak/pull/863))

IMPROVEMENTS:

- add `provider_id` attribute to `keycloak_realm_keystore_rsa` resource ([#858](https://github.com/mrparkers/terraform-provider-keycloak/pull/858))
- compute `extra_config` for client data sources ([#885](https://github.com/mrparkers/terraform-provider-keycloak/pull/885))
- support updated RedHat SSO version strings ([#903](https://github.com/mrparkers/terraform-provider-keycloak/pull/903))
- add `required_actions` attribute to `keycloak_user` resource ([#867](https://github.com/mrparkers/terraform-provider-keycloak/pull/867))
- allow use of custom client authenticator types ([#845](https://github.com/mrparkers/terraform-provider-keycloak/pull/845))
- allow users to set `referrer_policy` header within `security_defenses` for `keycloak_realm` resource ([#879](https://github.com/mrparkers/terraform-provider-keycloak/pull/879))

BUG FIXES:

- set the correct value for `identityProviderMapper` when using keycloak-oidc identity provider ([#850](https://github.com/mrparkers/terraform-provider-keycloak/pull/850))

Huge thanks to all the individuals who have contributed towards this release:

- [@NataliaKhodiakova](https://github.com/NataliaKhodiakova)
- [@olivierboudet](https://github.com/olivierboudet)
- [@guthypeter](https://github.com/guthypeter)
- [@kherock](https://github.com/kherock)
- [@smoehrle](https://github.com/smoehrle)
- [@wombat](https://github.com/wombat)
- [@scheying](https://github.com/scheying)
- [@JackHartley](https://github.com/JackHartley)
- [@stale-vegait](https://github.com/stale-vegait)
- [@jrpedrianes](https://github.com/jrpedrianes)

## 4.3.1 (June 8, 2023)

BUG FIXES:

- avoid validation errors during plan for missing realm and openid client resources ([#841](https://github.com/mrparkers/terraform-provider-keycloak/pull/841))

Huge thanks to all the individuals who have contributed towards this release:

- [@kherock](https://github.com/kherock)

## v4.3.0 (June 5, 2023)

IMPROVEMENTS:

- update supported Keycloak versions ([#828](https://github.com/mrparkers/terraform-provider-keycloak/pull/828))
- update to go 1.19 ([#848](https://github.com/mrparkers/terraform-provider-keycloak/pull/848))
- add new `login_hint` attribute for `keycloak_saml_identity_provider` resource ([#830](https://github.com/mrparkers/terraform-provider-keycloak/pull/830))

BUG FIXES:

- avoid inserting authenticator execution configs with empty strings as ID ([#840](https://github.com/mrparkers/terraform-provider-keycloak/pull/840))

Huge thanks to all the individuals who have contributed towards this release:

- [@malfter](https://github.com/malfter)
- [@toddkazakov](https://github.com/toddkazakov)
- [@mohammedalics](https://github.com/mohammedalics)
- [@kherock](https://github.com/kherock)

## v4.2.0 (March 6, 2023)

IMPROVEMENTS:

- allow the `internal_id` attribute for the `keycloak_realm` resource to be set during apply instead of read-only ([#807](https://github.com/mrparkers/terraform-provider-keycloak/pull/807))
- allow for multivalue attributes in `extra_config` attribute for `keycloak_custom_user_federation` resource ([#761](https://github.com/mrparkers/terraform-provider-keycloak/pull/761)). This version retained only the first value of a multivalue setting. Full support was fixed in 5.9.0 ([#1649](https://github.com/keycloak/terraform-provider-keycloak/pull/1649)).

BUG FIXES:

- allow users with backslashes in their name to be assigned to groups via `keycloak_group_memberships` resource ([#778](https://github.com/mrparkers/terraform-provider-keycloak/pull/778))
- correctly set `nameIDPolicyFormat` when updating value in `extra_config` in `keycloak_saml_identity_provider` resource ([#793](https://github.com/mrparkers/terraform-provider-keycloak/pull/793))
- treat empty attributes as nil values when importing `keycloak_ldap_user_federation` resource ([#784](https://github.com/mrparkers/terraform-provider-keycloak/pull/784))
- treat empty attributes as nil values when importing `keycloak_custom_user_federation` resource ([#809](https://github.com/mrparkers/terraform-provider-keycloak/pull/809))

Huge thanks to all the individuals who have contributed towards this release:

- [@pablo-ruth](https://github.com/pablo-ruth)
- [@Redestros](https://github.com/Redestros)
- [@MatrixCrawler](https://github.com/MatrixCrawler)
- [@imykolenko](https://github.com/imykolenko)
- [@ChrisHubinger](https://github.com/ChrisHubinger)
- [@chifu1234](https://github.com/chifu1234)

## v4.1.0 (December 4, 2022)

IMPROVEMENTS:

- add `IMPORT` mode to `keycloak_ldap_role_mapper` resource ([#768](https://github.com/mrparkers/terraform-provider-keycloak/pull/768))
- add `RSA_SHA256_MGF1` and `RSA_SHA512_MGF1` signature algorithms to `keycloak_saml_client` resource ([#757](https://github.com/mrparkers/terraform-provider-keycloak/pull/757))
- add `valid_post_logout_redirect_uris` attribute to `keycloak_openid_client` resource ([#777](https://github.com/mrparkers/terraform-provider-keycloak/pull/777))

BUG FIXES:

- fix incorrect import ID for `keycloak_openid_client_authorization_*` resources ([#763](https://github.com/mrparkers/terraform-provider-keycloak/pull/763))
- fix payload used during deletion of `keycloak_generic_role_mapper` resource to prevent more mappers from unintentionally being removed ([#772](https://github.com/mrparkers/terraform-provider-keycloak/pull/772))

## v4.0.1 (October 13, 2022)

BUG FIXES:

- restored the default value for the `client_authenticator_type` attribute within the `keycloak_openid_client` resource ([#755](https://github.com/mrparkers/terraform-provider-keycloak/pull/755))

## v4.0.0 (October 10, 2022)

BREAKING CHANGES:

- updated the default value of the `base_path` provider attribute, it is now an empty string ([#733](https://github.com/mrparkers/terraform-provider-keycloak/pull/733))
  - this change was made due to the Quarkus distribution of Keycloak removing the `/auth` context from API urls. if you
    are currently using the Quarkus version of Keycloak, you no longer need to specify the `base_path` provider attribute
    as an empty string. if you are currently using the legacy version of Keycloak, you will need to add the `base_path`
    provider attribute and set it to `/auth`.
- renamed resources:
  - `keycloak_generic_client_protocol_mapper` has been renamed to `keycloak_generic_protocol_mapper` ([#742](https://github.com/mrparkers/terraform-provider-keycloak/pull/742))
  - `keycloak_generic_client_role_mapper` has been renamed to `keycloak_generic_role_mapper`. ([#748](https://github.com/mrparkers/terraform-provider-keycloak/pull/748))
  - the old versions of these resources will remain functional until the next major release, but they will display a deprecation
    warning whenever they are used.
  - to migrate to these new resources, you can follow these steps:
    - use `terraform state rm` to remove each of the old resources from state.
    - use `terraform import` to import the new resources into state. you can refer to the documentation for each of these
      resources to see how they should be imported.

FEATURES:

- new resource: `keycloak_ldap_hardcoded_attribute_mapper` ([#725](https://github.com/mrparkers/terraform-provider-keycloak/pull/725))
- new data source: `keycloak_openid_client_scope` ([#743](https://github.com/mrparkers/terraform-provider-keycloak/pull/743))

IMPROVEMENTS:

- add `red_hat_sso` provider attribute which can be set to `true` if you're using RedHat SSO. this helps the provider understand which version of Keycloak is being used ([#721](https://github.com/mrparkers/terraform-provider-keycloak/pull/721))
- support json encoded validation config for `keycloak_realm_user_profile` resource ([#705](https://github.com/mrparkers/terraform-provider-keycloak/pull/705))
- update go version to 1.18, update several dependencies, update supported Keycloak versions to include v19 ([#733](https://github.com/mrparkers/terraform-provider-keycloak/pull/733))
- add `attribute_default_value` and `is_binary_attribute` attributes to `keycloak_ldap_user_attribute_mapper` resource ([#735](https://github.com/mrparkers/terraform-provider-keycloak/pull/735))
- update `keycloak_ldap_user_federation` resource to add support for deleting default mappers that are normally created by Keycloak ([#744](https://github.com/mrparkers/terraform-provider-keycloak/pull/744))
- add `issuer` attribute to `keycloak_oidc_identity_provider` resource ([#746](https://github.com/mrparkers/terraform-provider-keycloak/pull/746))
- update `keycloak_openid_client` resource to add support for importing Keycloak-created clients without needing to run `terraform import` ([#747](https://github.com/mrparkers/terraform-provider-keycloak/pull/747))

Huge thanks to all the individuals who have contributed towards this release:

- [@jermarchand](https://github.com/jermarchand)
- [@Useurmind](https://github.com/Useurmind)
- [@bplotnick-humane](https://github.com/bplotnick-humane)
- [@joeyberkovitz](https://github.com/joeyberkovitz)
- [@gerbermichi](https://github.com/gerbermichi)
- [@meckhardt](https://github.com/meckhardt)
- [@spirius](https://github.com/spirius)

## v3.10.0 (July 28, 2022)

IMPROVEMENTS:

- add authn context attributes for `keycloak_saml_identity_provider` resource ([#703](https://github.com/mrparkers/terraform-provider-keycloak/pull/703))
- add `resource_type` attribute for `keycloak_openid_client_authorization_permission` resource ([#702](https://github.com/mrparkers/terraform-provider-keycloak/pull/702))

Huge thanks to all the individuals who have contributed towards this release:

- [@dnic](https://github.com/dnic)
- [@1337andre](https://github.com/1337andre)
- [@JessieAMorris](https://github.com/JessieAMorris)

## v3.9.1 (July 11, 2022)

BUG FIXES:

- update usage of component API for `keycloak_ldap_user_federation` and `keycloak_custom_user_federation` resources ([#707](https://github.com/mrparkers/terraform-provider-keycloak/pull/707))
  - this fixes an issue that prevented these resources from being used within the `master` realm.

## v3.9.0 (June 23, 2022)

IMPROVEMENTS:

- improve import error messages for several resources ([#691](https://github.com/mrparkers/terraform-provider-keycloak/pull/691))
- allow usage of environment variable to configure base API path ([#695](https://github.com/mrparkers/terraform-provider-keycloak/pull/695))

BUG FIXES:

- use realm name instead of internal ID for authentication bindings ([#687](https://github.com/mrparkers/terraform-provider-keycloak/pull/687))

Huge thanks to all the individuals who have contributed towards this release:

- [@dmeyerholt](https://github.com/dmeyerholt)
- [@Korsarro69](https://github.com/Korsarro69)

## v3.8.1 (May 9, 2022)

BUG FIXES:

- fix a potential problem with the `keycloak_custom_user_federation` resource incorrectly assuming some Keycloak API fields are numbers.

## v3.8.0 (May 4, 2022)

FEATURES:

- new resource: `keycloak_realm_user_profile` ([#658](https://github.com/mrparkers/terraform-provider-keycloak/pull/658))
- new resource: `keycloak_authentication_bindings` ([#668](https://github.com/mrparkers/terraform-provider-keycloak/pull/668))

IMPROVEMENTS:

- support custom provider ID in `keycloak_saml_identity_provider` resource ([#656](https://github.com/mrparkers/terraform-provider-keycloak/pull/656))
- support sync settings in `keycloak_custom_user_federation` resource ([#663](https://github.com/mrparkers/terraform-provider-keycloak/pull/663))
- support Transient NameID format for `keycloak_saml_identity_provider` resource ([#661](https://github.com/mrparkers/terraform-provider-keycloak/pull/661))
- update all resources to use new terraform lifecycles with context support ([#675](https://github.com/mrparkers/terraform-provider-keycloak/pull/675))
- support use-refresh-tokens for client credentials in `keycloak_openid_client` resource ([#678](https://github.com/mrparkers/terraform-provider-keycloak/pull/678))
- support `client_session_idle_timeout` and `client_session_max_lifespan` arguments in `keycloak_realm` resource ([#653](https://github.com/mrparkers/terraform-provider-keycloak/pull/653))

Huge thanks to all the individuals who have contributed towards this release:

- [@tomrutsaert](https://github.com/tomrutsaert)
- [@maximepiton](https://github.com/maximepiton)
- [@marwol-fdir](https://github.com/marwol-fdir)
- [@puzzlermike](https://github.com/puzzlermike)
- [@maximepiton](https://github.com/maximepiton)
- [@camjjack](https://github.com/camjjack)
- [@daviddelannoy](https://github.com/daviddelannoy)
- [@fapian](https://github.com/fapian)

## v3.7.0 (February 2, 2022)

IMPROVEMENTS:

- add support for the oauth2 device authorization grant ([#578](https://github.com/mrparkers/terraform-provider-keycloak/pull/578))
- add `client_authenticator_type` attribute to `keycloak_openid_client` resource ([#627](https://github.com/mrparkers/terraform-provider-keycloak/pull/627))
- add missing documentation for `keycloak_user_template_importer_identity_provider_mapper` resource ([#635](https://github.com/mrparkers/terraform-provider-keycloak/pull/635))
- add attributes for customizing consent screen for `keycloak_openid_client` resource ([#646](https://github.com/mrparkers/terraform-provider-keycloak/pull/646))
- upgrade to the latest version of the `terraform-plugin-sdk` ([#644](https://github.com/mrparkers/terraform-provider-keycloak/pull/644))
- add attributes for configuring frontchannel logout on `keycloak_openid_client` resource ([#644](https://github.com/mrparkers/terraform-provider-keycloak/pull/644))
- bump supported keycloak versions ([#650](https://github.com/mrparkers/terraform-provider-keycloak/pull/650))

BUG FIXES:

- fix keycloak version check for `keycloak_default_roles` resource ([#637](https://github.com/mrparkers/terraform-provider-keycloak/pull/637))

Huge thanks to all the individuals who have contributed towards this release:

- [@shellrausch](https://github.com/shellrausch)
- [@m-v-k](https://github.com/m-v-k)
- [@oysteinhauan](https://github.com/oysteinhauan)
- [@Kidsan](https://github.com/Kidsan)

## v3.6.0 (November 9, 2021)

FEATURES:

- new resource: `keycloak_group_permissions` ([#617](https://github.com/mrparkers/terraform-provider-keycloak/pull/617))

BUG FIXES:

- `xml_sign_key_info_key_name_transformer` attribute for `keycloak_saml_identity_provider` resource used incorrect spelling, causing it to not be set correctly ([#614](https://github.com/mrparkers/terraform-provider-keycloak/pull/614))
- when querying protocol mappers from the Keycloak API, treat quoted boolean attributes as `false` when receiving an empty string. this should fix issues when importing protocol mappers that were created by Keycloak ([#622](https://github.com/mrparkers/terraform-provider-keycloak/pull/622))

Huge thanks to all the individuals who have contributed towards this release:

- [@jkemming](https://github.com/jkemming)
- [@hoeggi](https://github.com/hoeggi)

## v3.5.1 (October 14, 2021)

BUG FIXES:

- remove `defaultRole` from realm JSON before sending requests to Keycloak to fix compatibility with Keycloak versions older than v13 ([#612](https://github.com/mrparkers/terraform-provider-keycloak/pull/612))

## v3.5.0 (October 13, 2021)

FEATURES:

- new resource: `keycloak_default_roles` ([#599](https://github.com/mrparkers/terraform-provider-keycloak/pull/599))
- new resources: `keycloak_realm_keystore_aes_generated`, `keycloak_realm_keystore_ecdsa_generated`, `keycloak_realm_keystore_hmac_generated`, `keycloak_realm_keystore_java_keystore`, `keycloak_realm_keystore_rsa`, and `keycloak_realm_keystore_rsa_generated` ([#582](https://github.com/mrparkers/terraform-provider-keycloak/pull/582))
- new resource: `keycloak_openid_audience_resolve_protocol_mapper` ([#606](https://github.com/mrparkers/terraform-provider-keycloak/pull/606))

IMPROVEMENTS:

- add `start_tls` and `use_password_modify_extended_op` attributes to `keycloak_ldap_user_federation` resource ([#601](https://github.com/mrparkers/terraform-provider-keycloak/pull/601))
- `keycloak_openid_client_default_scopes` and `keycloak_openid_client_optional_scopes` resources will now completely reconcile assigned scopes on create ([#594](https://github.com/mrparkers/terraform-provider-keycloak/pull/594))
  - this means that creating these resources will now remove default / optional scopes that are not specified within the resource configuration. see [#498](https://github.com/mrparkers/terraform-provider-keycloak/issues/498) for more context.

BUG FIXES:

- allow all `extra_config` attributes for `keycloak_custom_identity_provider_mapper` resource ([#607](https://github.com/mrparkers/terraform-provider-keycloak/pull/607))
- `backchannel_logout_session_required` and `backchannel_logout_revoke_offline_sessions` attributes for `keycloak_openid_client` resource were swapped ([#600](https://github.com/mrparkers/terraform-provider-keycloak/pull/600))

Huge thanks to all the individuals who have contributed towards this release:

- [@Vlad-Kirichenko](https://github.com/Vlad-Kirichenko)
- [@thyming](https://github.com/thyming)
- [@francois-travais](https://github.com/francois-travais)

## v3.4.0 (September 16, 2021)

FEATURES:

- add backchannel support for `keycloak_openid_client` resource ([#583](https://github.com/mrparkers/terraform-provider-keycloak/pull/583))
- add support for `extra_config` for `keycloak_openid_client` resource ([#579](https://github.com/mrparkers/terraform-provider-keycloak/pull/579))
- add support for `extra_config` for `keycloak_saml_client` resource ([#589](https://github.com/mrparkers/terraform-provider-keycloak/pull/589))
- add `signature_key_name` attribute to `keycloak_saml_client` resource ([#588](https://github.com/mrparkers/terraform-provider-keycloak/pull/588))
- add `login_theme` attribute to `keycloak_saml_client` resource ([#590](https://github.com/mrparkers/terraform-provider-keycloak/pull/590))
- new data source: `keycloak_user_realm_roles` ([#596](https://github.com/mrparkers/terraform-provider-keycloak/pull/596))
- add OTP policy attributes to `keycloak_realm` resource ([#585](https://github.com/mrparkers/terraform-provider-keycloak/pull/585))
- add computed attributes `encryption_certificate_sha1`, `signing_certificate_sha1`, and `signing_private_key_sha1` for `keycloak_saml_client` resource ([#589](https://github.com/mrparkers/terraform-provider-keycloak/pull/589))

IMPROVEMENTS:

- the behavior of the `extra_config` attribute among all resources that support it has been standardized ([#584](https://github.com/mrparkers/terraform-provider-keycloak/pull/584)) ([#589](https://github.com/mrparkers/terraform-provider-keycloak/pull/589))
  - validation has been added to ensure that `extra_config` can't be used to override values that are supported by that particular resource's top level schema
  - `extra_config` will no longer contain "computed" attributes, meaning that attributes not supplied by the user will not be written back to `extra_config`
  - attributes that have been removed from `extra_config` will be sent back to the Keycloak API as an empty string. this appears to be the only way to "unset" these on the Keycloak server
  - REMINDER: `extra_config` should only be used to support custom attributes, or attributes that are not yet officially supported by this provider. future releases of this provider could cause breaking changes for users using `extra_config`. please use this attribute carefully, especially when upgrading to newer versions of the provider.
- request / response bodies to / from the Keycloak API will be properly formatted when `TF_LOG` is set to `DEBUG` ([#589](https://github.com/mrparkers/terraform-provider-keycloak/pull/589))
- the list of officially supported Keycloak versions has been updated to 13.x, 14.x, and 15.x ([#589](https://github.com/mrparkers/terraform-provider-keycloak/pull/589)). older versions may still work, but they will no longer be tested against in CI.
- the behavior of the `keycloak_saml_client` attributes `encryption_certificate`, `signing_certificate`, and `signing_private_key` has been changed.
  - previously, it was meant to be possible to unset these attributes by setting them to an empty string. this was meant to remove the certs / keys on the Keycloak server. however, this never really worked correctly, so this behavior has been removed.
  - these values will now be autogenerated by Keycloak when omitted.

BUG FIXES:

- fix possible crash when using `keycloak_users_permissions` resource ([#591](https://github.com/mrparkers/terraform-provider-keycloak/pull/591))

Huge thanks to all the individuals who have contributed towards this release:

- [@cw1o](https://github.com/cw1o)
- [@daviddelannoy](https://github.com/daviddelannoy)
- [@f-stibane](https://github.com/f-stibane)
- [@jjarman-infinity](https://github.com/jjarman-infinity)
- [@nolte](https://github.com/nolte)
- [@olivierboudet](https://github.com/olivierboudet)

## v3.3.0 (August 9, 2021)

IMPROVEMENTS:

- add `use_refresh_tokens` attribute to `keycloak_openid_client` resource ([#573](https://github.com/mrparkers/terraform-provider-keycloak/pull/573))

Huge thanks to all the individuals who have contributed towards this release:

- [@whiskeysierra](https://github.com/whiskeysierra)

## v3.2.1 (July 23, 2021)

BUG FIXES:

- re-add previously removed `LOAD_ROLES_BY_MEMBER_ATTRIBUTE_RECURSIVELY` role retrieval strategy for the `keycloak_ldap_role_mapper` resource ([#560](https://github.com/mrparkers/terraform-provider-keycloak/pull/560))
- perform initial login during version check if needed. this fixes a potential panic within the `keycloak_ldap_group_mapper` resource ([#564](https://github.com/mrparkers/terraform-provider-keycloak/pull/564))

Huge thanks to all the individuals who have contributed towards this release:

- [@DOboznyi](https://github.com/DOboznyi)
- [@Kent1](https://github.com/Kent1)

## v3.2.0 (July 14, 2021)

IMPROVEMENTS:

- stopped throwing an error for missing provider credentials when `initial_login` is set to `false`. this should help with scenarios where Keycloak itself is being created by Terraform (such as with the `helm_release` resource) ([#552](https://github.com/mrparkers/terraform-provider-keycloak/pull/552))
- upgrade to go v1.16, bump terraform plugin SDK ([#551](https://github.com/mrparkers/terraform-provider-keycloak/pull/551))
  - this enables builds for previously unsupported platforms, such as `darwin_arm64`
  - this should fix any potential issues with using this provider with Terraform v1.0.1

BUG FIXES:

- fix possible panic when creating identity provider mappers ([#556](https://github.com/mrparkers/terraform-provider-keycloak/pull/556))

Huge thanks to all the individuals who have contributed towards this release:

- [@meckhardt](https://github.com/meckhardt)

## v3.1.1 (June 8, 2021)

There was an internal problem with the v3.1.0 release, causing a checksum error when running `terraform init`.  Please use
this release instead.

## v3.1.0 (June 8, 2021)

An internal error during the release process caused this release to fail when running `terraform init`.  Please use v3.1.1
instead.

FEATURES:

- new resource: `keycloak_custom_identity_provider_mapper` ([#515](https://github.com/mrparkers/terraform-provider-keycloak/pull/515))
- new data source: `keycloak_client_description_converter` ([#518](https://github.com/mrparkers/terraform-provider-keycloak/pull/518))

IMPROVEMENTS:

- use pagination for `keycloak_group_memberships` resource ([#527](https://github.com/mrparkers/terraform-provider-keycloak/pull/527))

BUG FIXES:

- handle deleted role when removing role assignment from `keycloak_group_roles` resource ([#538](https://github.com/mrparkers/terraform-provider-keycloak/pull/538))

Huge thanks to all the individuals who have contributed towards this release:

- [@bl00mber](https://github.com/bl00mber)
- [@hamiltont](https://github.com/hamiltont)
- [@Kyos](https://github.com/Kyos)
- [@pstanton237](https://github.com/pstanton237)
- [@sl-benoitoyez](https://github.com/sl-benoitoyez)

## v3.0.1 (May 5, 2021)

BUG FIXES:

- add validation for `extra_config` attribute for identity providers to prevent conflicts with the top-level identity provider schema ([#523](https://github.com/mrparkers/terraform-provider-keycloak/pull/523))
  - note: this may cause errors with existing provider configuration that uses this attribute. however, any provider configuration that breaks here was most likely not working in the first place.
- fix definition of roles in `keycloak_openid_client_role_policy` resource to use a set instead of a list ([#524](https://github.com/mrparkers/terraform-provider-keycloak/pull/524))

## v3.0.0 (April 12, 2021)

BREAKING CHANGES:

- add a new required `entity_id` attribute for `keycloak_saml_identity_provider` resource ([#512](https://github.com/mrparkers/terraform-provider-keycloak/pull/512))
- removed attributes that were deprecated in v2.0.0 ([#514](https://github.com/mrparkers/terraform-provider-keycloak/pull/514))
  - `keycloak_openid_user_session_note_protocol_mapper` resource: remove `session_note_label` attribute
  - `keycloak_user` data source: remove `federated_identities` attribute
  - `keycloak_ldap_user_federation` resource: remove `cache_policy` attribute

FEATURES:

- new data source: `keycloak_authentication_flow` ([#486](https://github.com/mrparkers/terraform-provider-keycloak/pull/486))
- new resource: `keycloak_user_groups` ([#505](https://github.com/mrparkers/terraform-provider-keycloak/pull/505))

IMPROVEMENTS:

- support multivalue attributes for users, groups and roles ([#499](https://github.com/mrparkers/terraform-provider-keycloak/pull/499))
- add `trust_email` attribute to `keycloak_ldap_user_federation` resource ([#267](https://github.com/mrparkers/terraform-provider-keycloak/pull/267))
- add `principal_type`, `principal_attribute`, `gui_order`, and `sync_mode` attributes to `keycloak_saml_identity_provider` resource ([#508](https://github.com/mrparkers/terraform-provider-keycloak/pull/508))
- allows non-authoritative usage of `keycloak_group_roles` resource via `exhaustive` attribute ([#501](https://github.com/mrparkers/terraform-provider-keycloak/pull/501))
- allows non-authoritative usage of `keycloak_user_roles` resource via `exhaustive` attribute ([#513](https://github.com/mrparkers/terraform-provider-keycloak/pull/513))
- add ability to set additional request headers as provider config ([#507](https://github.com/mrparkers/terraform-provider-keycloak/pull/507))

BUG FIXES:

- fixed marshalling of `false` value in Keycloak API attributes that use quoted booleans ([#495](https://github.com/mrparkers/terraform-provider-keycloak/pull/495))
- handle group not found for `keycloak_group_roles` resource ([#497](https://github.com/mrparkers/terraform-provider-keycloak/pull/497))
- fix `keycloak_attribute_importer_identity_provider_mapper` and `keycloak_user_template_importer_identity_provider_mapper` resources for usage with Facebook/Google ([#482](https://github.com/mrparkers/terraform-provider-keycloak/pull/482))

Huge thanks to all the individuals who have contributed towards this release:

- [@alex-hempel](https://github.com/alex-hempel)
- [@lathspell](https://github.com/lathspell)
- [@max-rocket-internet](https://github.com/max-rocket-internet)
- [@Photonios](https://github.com/Photonios)
- [@PSanetra](https://github.com/PSanetra)
- [@sl-benoitoyez](https://github.com/sl-benoitoyez)
- [@StatueFungus](https://github.com/StatueFungus)
- [@vlaurin](https://github.com/vlaurin)
- [@yesteph](https://github.com/yesteph)
- [@Zeldhyr](https://github.com/Zeldhyr)

## v2.3.0 (March 1, 2021)

FEATURES:

- new resource: `keycloak_saml_script_protocol_mapper` ([#473](https://github.com/mrparkers/terraform-provider-keycloak/pull/473))

IMPROVEMENTS:

- support custom attributes in `keycloak_role` resource ([#475](https://github.com/mrparkers/terraform-provider-keycloak/pull/475))

BUG FIXES:

- remove mutex usage in keycloak client, which in some cases resulted in deadlock when retrieving tokens from Keycloak ([#489](https://github.com/mrparkers/terraform-provider-keycloak/pull/489))

Huge thanks to all the individuals who have contributed towards this release:

- [@dbolack](https://github.com/dbolack)
- [@dullest](https://github.com/dullest)
- [@lathspell](https://github.com/lathspell)

## v2.2.0 (January 23, 2021)

FEATURES:

- add new `keycloak_realm` attributes for handling default client scopes ([#464](https://github.com/mrparkers/terraform-provider-keycloak/pull/464))
- new data source: `keycloak_saml_client` ([#468](https://github.com/mrparkers/terraform-provider-keycloak/pull/468))

IMPROVEMENTS:

- revised the configuration for the custom user federation example ([#425](https://github.com/mrparkers/terraform-provider-keycloak/pull/425))
- increased the default http client timeout to 15 seconds ([#469](https://github.com/mrparkers/terraform-provider-keycloak/pull/469))

BUG FIXES:

- fix panic when using `keycloak_user` data source with invalid username ([#460](https://github.com/mrparkers/terraform-provider-keycloak/pull/460))
- fix version handling with RedHat SSO ([#462](https://github.com/mrparkers/terraform-provider-keycloak/pull/462))

Huge thanks to all the individuals who have contributed towards this release:

- [@Filirom1](https://github.com/Filirom1)
- [@thomasdarimont](https://github.com/thomasdarimont)

## v2.1.0 (January 10, 2021)

FEATURES:

- new resource: `keycloak_openid_client_permissions` ([#364](https://github.com/mrparkers/terraform-provider-keycloak/pull/364))
- new resource: `keycloak_users_permissions` ([#400](https://github.com/mrparkers/terraform-provider-keycloak/pull/400))
- new resource: `keycloak_openid_client_script_protocol_mapper` ([#453](https://github.com/mrparkers/terraform-provider-keycloak/pull/453))

IMPROVEMENTS:

- add `authorization.decision_strategy` attribute to `keycloak_openid_client` resource ([#392](https://github.com/mrparkers/terraform-provider-keycloak/pull/392))
- support `IMPORT` mode for `keycloak_ldap_group_mapper` resource ([#397](https://github.com/mrparkers/terraform-provider-keycloak/pull/397))
- add client session length attributes to `keycloak_openid_client` resource ([#415](https://github.com/mrparkers/terraform-provider-keycloak/pull/415))
- update to go 1.5 ([#445](https://github.com/mrparkers/terraform-provider-keycloak/pull/360))
- add `groups_path` attribute to `keycloak_ldap_group_mapper` resource ([#436](https://github.com/mrparkers/terraform-provider-keycloak/pull/436))
- add `authentication_flow_binding_overrides` attribute to `keycloak_saml_client` resource ([#448](https://github.com/mrparkers/terraform-provider-keycloak/pull/448))

BUG FIXES:

- fix inconsistent plan when enabling service account in `keycloak_openid_client` resource ([#437](https://github.com/mrparkers/terraform-provider-keycloak/pull/437))
- fix import for `keycloak_openid_client_service_account_realm_role` resource ([#441](https://github.com/mrparkers/terraform-provider-keycloak/pull/441))
- remove unneeded validation checks for registration attributes for `keycloak_realm` resource ([#438](https://github.com/mrparkers/terraform-provider-keycloak/pull/438))
- allow commas in `config` attribute for `keycloak_custom_user_federation` resource ([#455](https://github.com/mrparkers/terraform-provider-keycloak/pull/455))

Huge thanks to all the individuals who have contributed towards this release:

- [@AdrienFromToulouse](https://github.com/AdrienFromToulouse)
- [@hcl31415](https://github.com/hcl31415)
- [@jermarchand](https://github.com/jermarchand)
- [@PaulGgithub](https://github.com/PaulGgithub)
- [@pths](https://github.com/pths)
- [@randomswdev](https://github.com/randomswdev)
- [@spirius](https://github.com/spirius)
- [@toddkazakov](https://github.com/toddkazakov)
- [@xinau](https://github.com/xinau)

## v2.0.0 (September 20, 2020)

BREAKING CHANGES:

- migrate to v2 of the terraform-plugin-sdk, which [drops support for Terraform 0.11 and below](https://www.terraform.io/docs/extend/guides/v2-upgrade-guide.html#dropped-support-for-terraform-0-11-and-below) ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))

DEPRECATIONS:

- the `cache_policy` attribute within the `keycloak_ldap_user_federation` resource has been deprecated in favor of a new `cache` attribute ([#376](https://github.com/mrparkers/terraform-provider-keycloak/pull/376))
- the `federated_identities` computed attribute within the `keycloak_user` data source has been deprecated in favor of a new `federated_identity` computed attribute ([1b6284c](https://github.com/mrparkers/terraform-provider-keycloak/commit/1b6284c70dbdb67f42fafe16abeb681541d06cbf))
- the `session_note_label` attribute within the `keycloak_openid_user_session_note_protocol_mapper` resource has been deprecated in favor of a new `session_note` attribute ([#365](https://github.com/mrparkers/terraform-provider-keycloak/pull/365))

FEATURES:

- this provider can now be installed automatically with Terraform 0.13 via the Terraform registry: https://registry.terraform.io/providers/mrparkers/keycloak/latest
- new data source: `keycloak_user` ([#360](https://github.com/mrparkers/terraform-provider-keycloak/pull/360))
- new data source: `keycloak_authentication_execution` ([#360](https://github.com/mrparkers/terraform-provider-keycloak/pull/360))

IMPROVEMENTS:

- add remember me timeout attributes to `keycloak_realm` resource ([#374](https://github.com/mrparkers/terraform-provider-keycloak/pull/374))
- add `offline_session_max_lifespan_enabled` attribute to `keycloak_realm` resource ([#377](https://github.com/mrparkers/terraform-provider-keycloak/pull/377))
- add `web_authn_policy` and `web_authn_passwordless_policy` attributes to `keycloak_realm` resource ([#356](https://github.com/mrparkers/terraform-provider-keycloak/pull/356))

BUG FIXES:

- fix `keycloak_group` data source to support more than one returned group ([#351](https://github.com/mrparkers/terraform-provider-keycloak/pull/351))
- fix import syntax for `keycloak_openid_client_*_policy` resources ([#367](https://github.com/mrparkers/terraform-provider-keycloak/pull/367))
- fix `parent_id` attribute not being set when importing `keycloak_group` resource ([#372](https://github.com/mrparkers/terraform-provider-keycloak/pull/372))
- automatically register an unregistered required action when using the `keycloak_required_action` resource ([#385](https://github.com/mrparkers/terraform-provider-keycloak/pull/385))
- fix `keycloak_openid_user_session_note_protocol_mapper` resource API call to correctly set the session note ([#365](https://github.com/mrparkers/terraform-provider-keycloak/pull/365))
- add missing attributes for `keycloak_group` data source ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- add missing attributes for `keycloak_openid_client_service_account_user` data source ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- add missing attributes for `keycloak_realm` data source ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- fix `config` attribute for `keycloak_custom_user_federation` resource ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- fix `kerberos` attribute for `keycloak_ldap_user_federation` resource ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- add missing `disable_user_info` attribute for `keycloak_oidc_identity_provider` resource ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- fix empty `path` sub-attribute under `groups` attribute within `keycloak_openid_client_authorization_group_policy` resource ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))
- fix `role` attribute for `keycloak_openid_client_authorization_role_policy` resource ([#369](https://github.com/mrparkers/terraform-provider-keycloak/pull/369))

Huge thanks to all the individuals who have contributed towards this release:

- [@cgroschupp](https://github.com/cgroschupp)
- [@gansb](https://github.com/gansb)
- [@hcl31415](https://github.com/hcl31415)
- [@jermarchand](https://github.com/jermarchand)
- [@klausenbusk](https://github.com/klausenbusk)
- [@paulvollmer](https://github.com/paulvollmer)
- [@pmellati](https://github.com/pmellati)
- [@rjmasikome](https://github.com/rjmasikome)
- [@RomanNess](https://github.com/RomanNess)

## 1.20.0 (July 20, 2020)

FEATURES:

- new resource: `keycloak_user_roles` ([#315](https://github.com/mrparkers/terraform-provider-keycloak/pull/315))
- new resource: `keycloak_identity_provider_token_exchange_scope_permission` ([#318](https://github.com/mrparkers/terraform-provider-keycloak/pull/318))
- new resources: `keycloak_saml_client_scope`, `keycloak_saml_client_default_scopes` ([#320](https://github.com/mrparkers/terraform-provider-keycloak/pull/320))

IMPROVEMENTS:

- add `default_signature_algorithm` attribute for `keycloak_realm` resource ([#282](https://github.com/mrparkers/terraform-provider-keycloak/pull/282))
- add `parent_id` attribute to `keycloak_custom_user_federation` resource ([#325](https://github.com/mrparkers/terraform-provider-keycloak/pull/325))
- add `extra_config` attribute to identity provider mapper resources ([#316](https://github.com/mrparkers/terraform-provider-keycloak/pull/316))
- add `include_in_token_scope` and `gui_order` attributes to `keycloak_openid_client_scope` resource ([#320](https://github.com/mrparkers/terraform-provider-keycloak/pull/320))
- add `base_path` provider attribute, improve login error messages ([#332](https://github.com/mrparkers/terraform-provider-keycloak/pull/332))
- add encryption attributes to `keycloak_saml_client` resource ([#342](https://github.com/mrparkers/terraform-provider-keycloak/pull/342))
- add `signature_algorithm` attribute to `keycloak_saml_client` resource ([#345](https://github.com/mrparkers/terraform-provider-keycloak/pull/345))

BUG FIXES:

- fix import for `keycloak_openid_client_service_account_role` resource ([#314](https://github.com/mrparkers/terraform-provider-keycloak/pull/314))
- fix realm role support for `keycloak_generic_client_role_mapper` resource ([#316](https://github.com/mrparkers/terraform-provider-keycloak/pull/316))
- fix `keycloak_group` data source to support nested groups ([#334](https://github.com/mrparkers/terraform-provider-keycloak/pull/334))
- fix `keycloak_group` data source / resource to support group names with backslash character ([#337](https://github.com/mrparkers/terraform-provider-keycloak/pull/337))

Huge thanks to all the individuals who have contributed towards this release:

- [@chanhht](https://github.com/chanhht)
- [@dmeyerholt](https://github.com/dmeyerholt)
- [@elmarx](https://github.com/elmarx)
- [@hcl31415](https://github.com/hcl31415)
- [@hnnsngl](https://github.com/hnnsngl)
- [@jgrgt](https://github.com/jgrgt)
- [@lathspell](https://github.com/lathspell)
- [@m-v-k](https://github.com/m-v-k)
- [@tomrutsaert](https://github.com/tomrutsaert)
- [@Useurmind](https://github.com/Useurmind)
- [@wadahiro](https://github.com/wadahiro)

## 1.19.0 (June 5, 2020)

FEATURES:

- new resource: `keycloak_openid_user_client_role_protocol_mapper` ([#299](https://github.com/mrparkers/terraform-provider-keycloak/pull/299))
- new resource: `keycloak_openid_user_session_note_protocol_mapper` ([#309](https://github.com/mrparkers/terraform-provider-keycloak/pull/309))

IMPROVEMENTS:

- add `login_theme` attribute to `keycloak_openid_client` resource ([#278](https://github.com/mrparkers/terraform-provider-keycloak/pull/278))
- add `aggregate_attributes` attribute to `keycloak_openid_user_attribute_protocol_mapper` resource ([#272](https://github.com/mrparkers/terraform-provider-keycloak/pull/272))
- add `user_managed_access` attribute to `keycloak_realm` resource ([#275](https://github.com/mrparkers/terraform-provider-keycloak/pull/275))
- support deployed JavaScript policies for `keycloak_openid_client_js_policy` resource ([#275](https://github.com/mrparkers/terraform-provider-keycloak/pull/275))
- add `internal_id` computed attribute to `keycloak_realm` resource and data source ([#270](https://github.com/mrparkers/terraform-provider-keycloak/pull/270))
- surface Keycloak API errors to users during `terraform plan` and `terraform apply` ([#304](https://github.com/mrparkers/terraform-provider-keycloak/pull/304))
- add `kerberos` configuration for `keycloak_ldap_user_federation` resource ([#290](https://github.com/mrparkers/terraform-provider-keycloak/pull/290))
- test all major versions of Keycloak in CI ([#294](https://github.com/mrparkers/terraform-provider-keycloak/pull/294))
- add import support for `keycloak_generic_client_role_mapper` resource ([#310](https://github.com/mrparkers/terraform-provider-keycloak/pull/310))
- use terraform-plugin-sdk user agent string in http client ([#311](https://github.com/mrparkers/terraform-provider-keycloak/pull/311))

BUG FIXES:

- fix: mark `group_id` attribute as required for `keycloak_group_roles` resource ([#292](https://github.com/mrparkers/terraform-provider-keycloak/pull/292))

Huge thanks to all the individuals who have contributed towards this release:

- [@alevit33](https://github.com/alevit33)
- [@arminfelder](https://github.com/arminfelder)
- [@awilliamsOM1](https://github.com/awilliamsOM1)
- [@dlechevalier](https://github.com/dlechevalier)
- [@dmeyerholt](https://github.com/dmeyerholt)
- [@elmarx](https://github.com/elmarx)
- [@hawknewton](https://github.com/hawknewton)
- [@javefang](https://github.com/javefang)
- [@jgrgt](https://github.com/jgrgt)
- [@pascal-hofmann](https://github.com/pascal-hofmann)
- [@tomrutsaert](https://github.com/tomrutsaert)
- [@Useurmind](https://github.com/Useurmind)
- [@wadahiro](https://github.com/wadahiro)

## 1.18.0 (April 17, 2020)

FEATURES:

* new resource: `keycloak_ldap_hardcoded_group_mapper` ([#264](https://github.com/mrparkers/terraform-provider-keycloak/pull/264))
* new data source: `keycloak_saml_client_installation_provider` ([#263](https://github.com/mrparkers/terraform-provider-keycloak/pull/263))
* new resource: `keycloak_ldap_role_mapper` ([#265](https://github.com/mrparkers/terraform-provider-keycloak/pull/265))

IMPROVEMENTS:

* add `tls_insecure_skip_verify` provider attribute ([#237](https://github.com/mrparkers/terraform-provider-keycloak/pull/237))
* add `client_scope_id` attribute to `keycloak_generic_client_role_mapper` resource ([#253](https://github.com/mrparkers/terraform-provider-keycloak/pull/253))
* add `email_verified` attribute to `keycloak_user` resource ([#256](https://github.com/mrparkers/terraform-provider-keycloak/pull/256))
* add `JSON` as a valid `claim_value_type` for openid protocol mapper resources ([#260](https://github.com/mrparkers/terraform-provider-keycloak/pull/260))
* add `force_name_id_format` attribute to `keycloak_saml_client` resource ([#261](https://github.com/mrparkers/terraform-provider-keycloak/pull/261))
* add `consent_required` and `authentication_flow_binding_overrides` attributes for `keycloak_openid_client` resource ([#262](https://github.com/mrparkers/terraform-provider-keycloak/pull/262))
* add `root_url` attribute to `keycloak_openid_client` resource ([#248](https://github.com/mrparkers/terraform-provider-keycloak/pull/248))
* add federated identity support for `keycloak_user` resource ([#274](https://github.com/mrparkers/terraform-provider-keycloak/pull/274))

BUG FIXES:

* correctly handle manually deleted clients when refreshing a `keycloak_openid_client_default_scopes` resource ([#252](https://github.com/mrparkers/terraform-provider-keycloak/pull/252))
* correctly handle manually deleted clients when refreshing a `keycloak_openid_client_optional_scopes` resource

Huge thanks to all the individuals who have contributed towards this release:

- [@dmeyerholt](https://github.com/dmeyerholt)
- [@dwaynebailey](https://github.com/dwaynebailey)
- [@Filirom1](https://github.com/Filirom1)
- [@languitar](https://github.com/languitar)
- [@lathspell](https://github.com/lathspell)
- [@tomrutsaert](https://github.com/tomrutsaert)
- @[Trois-Six](https://github.com/Trois-Six)
- [@Xide](https://github.com/Xide)

## 1.17.1 (March 12, 2020)

BUG FIXES:

* fix: allow `defaultScope` and `acceptsPromptNoneForwardFromClient` attributes to be set for `keycloak_oidc_identity_provider`. Previously, these attributes could only be set via `extra_config`, which stopped working as of v1.17.0. This release introduces these attributes as top-level attributes for the `keycloak_oidc_identity_provider` resource.

Huge thanks to all the individuals who have contributed towards this release:

- [@tomrutsaert](https://github.com/tomrutsaert)

## 1.17.0 (March 10, 2020)

FEATURES:

* new resources: `keycloak_authentication_flow`, `keycloak_authentication_subflow`, `keycloak_authentication_execution` ([#215](https://github.com/mrparkers/terraform-provider-keycloak/pull/215))
* new resource: `keycloak_authentication_execution_config` ([#241](https://github.com/mrparkers/terraform-provider-keycloak/pull/241))
* new resource: `keycloak_oidc_google_identity_provider` ([#240](https://github.com/mrparkers/terraform-provider-keycloak/pull/240))
* new resource: `keycloak_ldap_msad_user_account_control_mapper` ([#244](https://github.com/mrparkers/terraform-provider-keycloak/pull/244))
* new resources: `keycloak_openid_client_group_policy`, `keycloak_openid_client_role_policy`, `keycloak_openid_client_aggregate_policy`, `keycloak_openid_client_js_policy`, `keycloak_openid_client_time_policy`, `keycloak_openid_client_user_policy`, `keycloak_openid_client_client_policy` ([#246](https://github.com/mrparkers/terraform-provider-keycloak/pull/246))
* new resource: `keycloak_generic_client_role_mapper` ([#242](https://github.com/mrparkers/terraform-provider-keycloak/pull/242))

IMPROVEMENTS:

* add `client_scope_id` attribute to `keycloak_generic_client_protocol_mapper` resource ([#229](https://github.com/mrparkers/terraform-provider-keycloak/pull/229))
* add `root_ca_certificate` attribute to provider config ([#227](https://github.com/mrparkers/terraform-provider-keycloak/pull/227))
* add `scopes` attribute to `keycloak_openid_client_authorization_permission` resource ([#220](https://github.com/mrparkers/terraform-provider-keycloak/pull/220))
* add `access_token_lifespan` attribute to `keycloak_openid_client` resource ([#233](https://github.com/mrparkers/terraform-provider-keycloak/pull/233))

Huge thanks to all the individuals who have contributed towards this release:

- [@Amad27](https://github.com/Amad27)
- [@BernhardBerbuir](https://github.com/BernhardBerbuir)
- [@Guarionex](https://github.com/Guarionex)
- [@moritz31](https://github.com/moritz31)
- [@mukuru-shaun](https://github.com/mukuru-shaun)
- [@ndrpnt](https://github.com/ndrpnt)
- [@sanderginn](https://github.com/sanderginn)
- [@tomrutsaert](https://github.com/tomrutsaert)
- [@yspotts](https://github.com/yspotts)

## 1.16.0 (February 13, 2020)

FEATURES:

* new resource: `keycloak_realm_events` ([#211](https://github.com/mrparkers/terraform-provider-keycloak/pull/211))
* new resource: `resource_keycloak_openid_client_service_account_role` ([#202](https://github.com/mrparkers/terraform-provider-keycloak/pull/202))

IMPROVEMENTS:

* add base_url attribute to `keycloak_openid_client` resource ([#201](https://github.com/mrparkers/terraform-provider-keycloak/pull/201))
* allow configuration of the client timeout by an environment variable ([#206](https://github.com/mrparkers/terraform-provider-keycloak/pull/206))
* add consent_required attribute to `keycloak_openid_client` resource ([#207](https://github.com/mrparkers/terraform-provider-keycloak/pull/207))
* add admin_url attribute to `keycloak_openid_client` resource ([#203](https://github.com/mrparkers/terraform-provider-keycloak/pull/203))
* add display_name_html attribute to `keycloak_realm` resource and data source ([#209](https://github.com/mrparkers/terraform-provider-keycloak/pull/209))
* switch to terraform-plugin-sdk ([#214](https://github.com/mrparkers/terraform-provider-keycloak/pull/214))

BUG FIXES:

* URL encode role names to allow for special characters ([#213](https://github.com/mrparkers/terraform-provider-keycloak/pull/213))

Huge thanks to all the individuals who have contributed towards this release:

- [@bturbes](https://github.com/bturbes)
- [@cthiebault](https://github.com/cthiebault)
- [@LoicAG](https://github.com/LoicAG)
- [@SvenHamers](https://github.com/SvenHamers)
- [@waldemarschmalz](https://github.com/waldemarschmalz)

## 1.15.0 (January 20, 2020)

FEATURES:

* new resource: `keycloak_ldap_hardcoded_role_mapper` ([#195](https://github.com/mrparkers/terraform-provider-keycloak/pull/195))

IMPROVEMENTS:

* add `full_scope_allowed` attribute to `keycloak_openid_client` resource ([#193](https://github.com/mrparkers/terraform-provider-keycloak/pull/193))
* add `exclude_session_state_from_auth_response` attribute to `keycloak_openid_client` resource ([#191](https://github.com/mrparkers/terraform-provider-keycloak/pull/191))
* allow empty value for `pkce_code_challenge_method` attribute on `keycloak_openid_client` resource ([#198](https://github.com/mrparkers/terraform-provider-keycloak/pull/198))
* support attributes for `keycloak_group` resource ([#199](https://github.com/mrparkers/terraform-provider-keycloak/pull/199))

Huge thanks to all the individuals who have contributed towards this release:

- [@aromeyer](https://github.com/aromeyer)
- [@daviddesre](https://github.com/daviddesre)
- [@dlechevalier](https://github.com/dlechevalier)
- [@madddi](https://github.com/madddi)
- [@pths](https://github.com/pths)

## 1.14.0 (December 18, 2019)

FEATURES:

* add `keycloak_openid_client_service_account_user` data source ([#181](https://github.com/mrparkers/terraform-provider-keycloak/pull/181))
* add `keycloak_group` data source ([#185](https://github.com/mrparkers/terraform-provider-keycloak/pull/185))

IMPROVEMENTS:

* support Keycloak v8.0.0 ([#183](https://github.com/mrparkers/terraform-provider-keycloak/pull/183))
* new functionality for `keycloak_realm`: brute_force_detection, ssl_required, and custom attributes ([#183](https://github.com/mrparkers/terraform-provider-keycloak/pull/183))
* allow you to prevent refresh token reuse with a new `revoke_refresh_token` attribute for the `keycloak_realm` resource ([#183](https://github.com/mrparkers/terraform-provider-keycloak/pull/183))
  * **note: please refer to the [docs](https://mrparkers.github.io/terraform-provider-keycloak/resources/keycloak_realm/#tokens) for the new configuration values if you currently use `refresh_token_max_reuse`**

Huge thanks to all the individuals who have contributed towards this release:

- [@madddi](https://github.com/madddi)
- [@tomrutsaert](https://github.com/tomrutsaert)
- [@Trois-Six](https://github.com/Trois-Six)

## 1.13.2 (November 27, 2019)

BUG FIXES:

* fix: update Keycloak API call to handle groups with more than 100 members ([#179](https://github.com/mrparkers/terraform-provider-keycloak/pull/179))

Huge thanks to all the individuals who have contributed towards this release:

- [@Shubhammathur22](https://github.com/Shubhammathur22)
- [@vhiairrassary](https://github.com/vhiairrassary)

## 1.13.1 (November 19, 2019)

BUG FIXES:

* correctly handle Keycloak role names that contain a forward slash ([#175](https://github.com/mrparkers/terraform-provider-keycloak/pull/175))

Huge thanks to all the individuals who have contributed towards this release:

- [@Shubhammathur22](https://github.com/Shubhammathur22)

## 1.13.0 (November 8, 2019)

IMPROVEMENTS:

* use cookiejar for Keycloak API requests ([#173](https://github.com/mrparkers/terraform-provider-keycloak/pull/173))

Huge thanks to all the individuals who have contributed towards this release:

- [@alexashley](https://github.com/alexashley)

## 1.12.0 (November 4, 2019)

IMPROVEMENTS:

* add `pkce_code_challenge_method` attribute for `keycloak_openid_client` resource ([#170](https://github.com/mrparkers/terraform-provider-keycloak/pull/170))

BUG FIXES:

* always use valid client secret for `keycloak_oidc_identity_provider` resource ([#171](https://github.com/mrparkers/terraform-provider-keycloak/pull/171))
* fix state issues for `keycloak_openid_client_service_account_role` resource ([#171](https://github.com/mrparkers/terraform-provider-keycloak/pull/171))

Huge thanks to all the individuals who have contributed towards this release:

- [@AndrewChubatiuk](https://github.com/AndrewChubatiuk)
- [@PSanetra](https://github.com/PSanetra)

## 1.11.1 (October 17, 2019)

BUG FIXES:

* fix required attribute for `keycloak_realm` data source ([#166](https://github.com/mrparkers/terraform-provider-keycloak/pull/166))
* automatically retry role deletion if the first attempt fails ([#168](https://github.com/mrparkers/terraform-provider-keycloak/pull/168))

Huge thanks to all the individuals who have contributed towards this release:

- [@aroemers](https://github.com/aroemers)

## 1.11.0 (October 14, 2019)

FEATURES:

* new resource: `keycloak_openid_user_realm_role_protocol_mapper` ([#159](https://github.com/mrparkers/terraform-provider-keycloak/pull/159))
* new data source: `keycloak_realm` ([#160](https://github.com/mrparkers/terraform-provider-keycloak/pull/160))

IMPROVEMENTS:

* added `timeout` provider attribute ([#155](https://github.com/mrparkers/terraform-provider-keycloak/pull/155))
* always export `serviceAccountId` for `keycloak_openid_client` resource ([#162](https://github.com/mrparkers/terraform-provider-keycloak/pull/162))

BUG FIXES:

* fix default value for `reset_credentials_flow` attribute in `keycloak_realm` resource ([#158](https://github.com/mrparkers/terraform-provider-keycloak/pull/158))

Huge thanks to all the individuals who have contributed towards this release:

- [@darin-sai](https://github.com/darin-sai)
- [@drcrees](https://github.com/drcrees)
- [@LoicAG](https://github.com/LoicAG)
- [@marcoreni](https://github.com/marcoreni)
- [@Trois-Six](https://github.com/Trois-Six)
- [@xiaoyang-connyun](https://github.com/xiaoyang-connyun)

## 1.10.0 (September 6, 2019)

note: this release contains a [bug](https://github.com/mrparkers/terraform-provider-keycloak/issues/156) in the `keycloak_realm` resource that incorrectly sets the default attribute for `reset_credentials_flow` to `"registration"`. Please ensure that you set this attribute manually to override the incorrect default until a future release fixes this issue.

FEATURES:

* new resource: `keycloak_required_action` ([#131](https://github.com/mrparkers/terraform-provider-keycloak/pull/131))
* new resource: `keycloak_default_groups` ([#146](https://github.com/mrparkers/terraform-provider-keycloak/pull/146))
* new resources: `keycloak_role`, `keycloak_group_roles`, `keycloak_openid_hardcoded_role_protocol_mapper` ([#143](https://github.com/mrparkers/terraform-provider-keycloak/pull/143))
* new data source: `keycloak_role` ([#143](https://github.com/mrparkers/terraform-provider-keycloak/pull/143))

IMPROVEMENTS:

* add `security_defences` attribute to `keycloak_realm` resource ([#130](https://github.com/mrparkers/terraform-provider-keycloak/pull/130))
* support custom config for `keycloak_custom_user_federation` resource ([#134](https://github.com/mrparkers/terraform-provider-keycloak/pull/134))
* add `initial_login` provider attribute to optionally avoid requests during provider setup ([#136](https://github.com/mrparkers/terraform-provider-keycloak/pull/136))
* support custom config for `keycloak_oidc_identity_provider` resource ([#137](https://github.com/mrparkers/terraform-provider-keycloak/pull/137))
* add `password_policy` attribute for `keycloak_realm` resource ([#139](https://github.com/mrparkers/terraform-provider-keycloak/pull/139))
* add flow binding attributes for `keycloak_realm` resource ([#140](https://github.com/mrparkers/terraform-provider-keycloak/pull/140))

BUG FIXES:

* fix user attributes to handle attributes longer than 255 characters ([#132](https://github.com/mrparkers/terraform-provider-keycloak/pull/132))
* fix import for `keycloak_oidc_identity_provider` ([#142](https://github.com/mrparkers/terraform-provider-keycloak/pull/142))

Huge thanks to all the individuals who have contributed towards this release:

- [@AndrewChubatiuk](https://github.com/AndrewChubatiuk)
- [@BernhardBerbuir](https://github.com/BernhardBerbuir)
- [@camelpunch](https://github.com/camelpunch)
- [@fharding1](https://github.com/fharding1)
- [@ltscif](https://github.com/ltscif)
- [@nagytech](https://github.com/nagytech)
- [@tomrutsaert](https://github.com/tomrutsaert)

## 1.9.0 (June 20, 2019)

FEATURES:

* add `full_scope_allowed` attribute to `keycloak_saml_client` resource ([#118](https://github.com/mrparkers/terraform-provider-keycloak/pull/118))
* add `internationalization` attribute to `keycloak_realm` resource ([#124](https://github.com/mrparkers/terraform-provider-keycloak/pull/124))
* add `smtp_server` attribute to `keycloak_realm` resource ([#122](https://github.com/mrparkers/terraform-provider-keycloak/pull/122))

IMPROVEMENTS:

* allow the provider to use a confidential client with the password grant ([#114](https://github.com/mrparkers/terraform-provider-keycloak/pull/114))
* update Terraform SDK to 0.12.1 ([#120](https://github.com/mrparkers/terraform-provider-keycloak/pull/120))
* bump dependency versions for custom user federation example ([#121](https://github.com/mrparkers/terraform-provider-keycloak/pull/121))
* add static binary to release for use within Alpine Docker iamges ([#129](https://github.com/mrparkers/terraform-provider-keycloak/pull/129))

Huge thanks to all the individuals who have contributed towards this release:

- [@alexashley](https://github.com/alexashley)
- [@BernhardBerbuir](https://github.com/BernhardBerbuir)
- [@Floby](https://github.com/Floby)
- [@tomrutsaert](https://github.com/tomrutsaert)

## 1.8.0 (May 14, 2019)

FEATURES:

* new resources: `keycloak_openid_client_authorization_resource`, `keycloak_openid_client_authorization_scope`, `keycloak_openid_client_authorization_permission`, `keycloak_openid_client_service_account_role` ([#104](https://github.com/mrparkers/terraform-provider-keycloak/pull/104))
  - note: docs for these resources will be released at a later date. for now, please refer to the source files.
* new data sources: keycloak_openid_client, keycloak_openid_client_authorization_policy ([#104](https://github.com/mrparkers/terraform-provider-keycloak/pull/104))
  - note: docs for these data sources will be released at a later date. for now, please refer to the source files.

IMPROVEMENTS:

* chore: update provider SDK to 0.12 ([#107](https://github.com/mrparkers/terraform-provider-keycloak/pull/107))
* chore: support Keycloak v6.0.1 ([#106](https://github.com/mrparkers/terraform-provider-keycloak/pull/106))
* chore: renames provider resource/data files ([#105](https://github.com/mrparkers/terraform-provider-keycloak/pull/105))

Huge thanks to all the individuals who have contributed towards this release:

- [@AndrewChubatiuk](https://github.com/AndrewChubatiuk)
- [@ctrox](https://github.com/ctrox)

## 1.7.0 (April 18, 2019)

FEATURES:

* new resources: `keycloak_identity_provider` and mappers ([#92](https://github.com/mrparkers/terraform-provider-keycloak/pull/92))
  - note: docs for these resources will be released at a later date. for now, please refer to the source files.

IMPROVEMENTS:

* new attributes added for `keycloak_saml_client` resource ([#103](https://github.com/mrparkers/terraform-provider-keycloak/pull/103))

Huge thanks to all the individuals who have contributed towards this release:

- [@AndrewChubatiuk](https://github.com/AndrewChubatiuk)
- [@ctrox](https://github.com/ctrox)

## 1.6.0 (March 6, 2019)

FEATURES:

* new resource: `keycloak_openid_client_optional_scopes` ([#96](https://github.com/mrparkers/terraform-provider-keycloak/pull/96))
* new resource: `keycloak_openid_audience_protocol_mapper` ([#97](https://github.com/mrparkers/terraform-provider-keycloak/pull/97))

## 1.5.0 (February 22, 2019)

FEATURES:

* add support for non-master realms and resource owner password grant for Keycloak authentication ([#88](https://github.com/mrparkers/terraform-provider-keycloak/pull/88))

IMPROVEMENTS:

* support Keycloak v4.8.3.Final and Terraform v0.11.11 ([#93](https://github.com/mrparkers/terraform-provider-keycloak/pull/93))

BUG FIXES:

* handle 404 errors when reading a group for group memberships ([#95](https://github.com/mrparkers/terraform-provider-keycloak/pull/95))

Huge thanks to all the individuals who have contributed towards this release:

- [@AndrewChubatiuk](https://github.com/AndrewChubatiuk)

## 1.4.0 (January 28, 2019)

FEATURES:

* new resource: `keycloak_saml_user_property_protocol_mapper` ([#85](https://github.com/mrparkers/terraform-provider-keycloak/pull/85))

## 1.3.0 (January 25, 2019)

FEATURES:

* new resource: `keycloak_saml_user_attribute_protocol_mapper` ([#84](https://github.com/mrparkers/terraform-provider-keycloak/pull/84))

## 1.2.0 (January 24, 2019)

FEATURES:

* new resource: `keycloak_saml_client` ([#82](https://github.com/mrparkers/terraform-provider-keycloak/pull/82))

IMPROVEMENTS:

* add validation for usernames to ensure they are always lowercase ([#83](https://github.com/mrparkers/terraform-provider-keycloak/pull/83))

## 1.1.0 (January 7, 2019)

IMPROVEMENTS:

* openid_client: add web_origins attribute ([#81](https://github.com/mrparkers/terraform-provider-keycloak/pull/81))
* user: add initial_password attribute ([#77](https://github.com/mrparkers/terraform-provider-keycloak/pull/77))

BUG FIXES:

* ldap mappers: don't assume component fields are returned by Keycloak API ([#80](https://github.com/mrparkers/terraform-provider-keycloak/pull/80))

Huge thanks to all the individuals who have contributed towards this release:

- [@Floby](https://github.com/Floby)

## 1.0.0 (December 16, 2018)

Initial Release!

Docs: https://mrparkers.github.io/terraform-provider-keycloak
