# Changelog

## Next release

- Update go-jose dependency to v4.1.6 to fix [GHSA-mgcc-cww5-fp2q](https://github.com/advisories/GHSA-mgcc-cww5-fp2q), where a crafted token could tie up a CPU in `jwt.Decode` and the `http` middleware. Tokens signed with an algorithm go-jose doesn't support now fail in `jwt.Decode`, so the middleware treats them as missing instead of calling the authorization failure handler.
- Add support for the grouped log list with `logs.ListGrouped`, which returns each event group (a flow such as a sign-in) as one item next to the logs outside any group, as `clerk.GroupedLogList` items that hold either a `clerk.LogGroup` or a `clerk.Log`, and filters by group type and status through `logs.ListGroupsParams`. Add `logs.ListGroupEvents` to load the rest of a group from its `EventsCursor`, and `GroupID`, `GroupType` and `GroupStartedAt` to `clerk.Log`.
- `logs.List` now asks for `view=flat`, so it keeps returning the flat list when the API makes the grouped view its default.
- Add support for permanently deleting an invitation with `invitation.Delete`. Unlike `invitation.Revoke`, this removes the invitation record and the stored copies of its invitation email, so it can be used to honor a data erasure request from someone who was invited but never signed up.
- Add `IdpCertificates` to `clerk.SAMLConnection` and accept an `IdpCertificates` list in `samlconnection.CreateParams`, `samlconnection.UpdateParams`, `enterpriseconnection.CreateParamsSaml` and `enterpriseconnection.UpdateParamsSaml`. The single `IdpCertificate` param is deprecated in favor of the list.
- Add support for session tokens signed with ES256 (ECDSA P-256), alongside RS256. An instance can publish several signing keys, such as an RSA key and a P-256 key under different kids (a P-256 key's kid has the form `ins_<instance id>:<key id>`), and a token can be signed with any of them. `jwt.Verify` and the `http` middleware verify an ES256 token against the instance's P-256 key from its JWKS. `jwt.Verify` also rejects a JWK whose key type or curve doesn't fit its `alg`, so an RSA key never verifies an ES256 token and a P-256 key never verifies an RS256 one.
- `clerk.JSONWebKeyFromPEM` and the `http.JSONWebKey` option accept an ECDSA public key on P-256, P-384 or P-521. A key passed to `http.JSONWebKey` or `clerk.JSONWebKeyFromPEM` verifies only tokens signed with its own algorithm (RS256 for RSA, and ES256, ES384 or ES512 for P-256, P-384 or P-521), and the middleware never fetches the JWKS when one is passed. To accept tokens signed by any of an instance's keys, verify against the instance's JWKS.
- If you cache JSON web keys yourself for `jwt.Verify`, cache them by the configured Clerk instance and kid. Fetch that instance's JWKS again when a token has a kid you haven't cached, since an instance can publish multiple signing keys. The `http` middleware does this for you.
- `clerk.JSONWebKeyFromPEM` now returns an error for a public key that is neither RSA nor ECDSA on P-256, P-384 or P-521, such as an Ed25519 key. The `http.JSONWebKey` option then fails, so the middleware responds with 401 Unauthorized on every route it guards.
- The `http` middleware's JWK cache now holds the instance's whole JWKS. A token whose kid isn't in the cached set makes the middleware fetch the JWKS once more before rejecting the token. The cache keeps the newest successful refresh, so removed keys stop being trusted once a refresh sees the change.
- Add `clerktest.WithECDSAPrivateKey`, which makes `clerktest.GenerateJWT` sign with ES256, and `clerktest.ConvertKeysToJWKS`. `clerktest.ConvertToJWKS` publishes a P-256 key for ES256, and now fails the test for a key that is neither RSA nor P-256.
- Add support for changing when a session expires with `session.Update`. The new `ExpireAt` applies to that session only and can exceed the instance's session lifetime.
- Add support for merging two users with `user.Merge`, which moves the `FromUserID` user's identifications, second factors, organization memberships and metadata onto another user and deletes the `FromUserID` user. It returns a `clerk.UserMergeResult` holding the remaining user and the deleted one. Set `DryRun` to preview a merge.
- `user.Search` now reads `GET /v1/users` in cursor mode, and reports a remaining count through the new `SearchParams.RemainingCount`. The `Cursor` of `clerk.UserSearchList` is now a `clerk.UserSearchCursor`, which holds `RemainingCountExact` or `RemainingCountAtLeast` next to the existing cursor fields.
- Add `SkipRestrictionChecks` to `user.CreateParams`. Creating a user now runs the instance's allowlist, blocklist, blocked disposable email domains and blocked email subaddresses, the same as sign-up does; set this to exempt a single create, for a backend creating a user it already trusts.
- Remove `EndUserFacingOnly` from `logs.ListParams`. The API ignores `end_user_facing_only`, so the filter did nothing.

- Add support for the OAuth Applications API. Added the oauthapplication package for API operations and a clerk.OAuthApplication type.
- Add support for multiple invitation templates with the `TemplateSlug` field in `invitation.Create`.
- Add support for listing and creating waitlist entries with the `waitlistentry.List` and `waitlistentry.Create` methods.
- Add support for fetching an organization with its members count, via a new `organizations.GetWithParams` method.
- Add support for session reverification with `SessionClaims.NeedsReverification()`, `SessionReverificationPolicy`, predefined policies like `SessionReverificationStrict`, and middleware via `http.NeedsSessionReverification()`.
- Add support for OR-ing audit log list filters via `audit_logs.ListParams.FilterMatch`. Pass `clerk.AuditLogFilterMatchAny` to match events that satisfy any one of `Subject`, `Type`, `Actor`, `TraceID`, `ClientID`, or `ImpersonatorUserID`. Defaults to `clerk.AuditLogFilterMatchAll` (AND) when omitted, preserving existing behavior.
- Add support for marking an organization domain's ownership as verified via the `organizationdomain.VerifyOwnership` method. The `OrganizationDomain` type now exposes `OwnershipVerification` and `AffiliationVerification`; the existing `Verification` field is deprecated in favor of `AffiliationVerification`.
- Add support for sending transactional emails with the new `email` package (`email.Send`). The recipient (`SendParams.To`, a `Recipient`) accepts either an `Address` or a `UserID`; the two are mutually exclusive, and when `UserID` is set Clerk resolves that user's primary email address server-side. Responses expose `SuppressionReason` when Clerk declines delivery.
- Add a Directory-named surface for Directory Sync, which also serves non-SCIM providers such as Google Workspace. New `directory` and `directorygrouprolemapping` packages call the `/directories` routes, and new `clerk.Directory`, `clerk.DirectoryList`, `clerk.DirectoryGroup`, and `clerk.DirectoryGroupRoleMapping` types replace their SCIM-named counterparts. `DirectoryGroupRoleMapping.Role` is an `OrganizationRole`, so roles whose permissions are objects deserialize correctly; the deprecated `SCIMGroupRoleMappingRole` cannot decode them. The `scimdirectory` and `scimgrouprolemapping` packages and the `SCIM*` types are deprecated but unchanged, and keep calling `/scim_directories`. Note that the API selects the `object` discriminator by route, so the same Go type reports `scim_directory` from the deprecated package and `directory` from the new one.
- Add `CustomAttribute.DirectoryPath`, the new name for the deprecated `CustomAttribute.SCIMPath`. The API accepts either name on write and returns both on read, and rejects a request that sends both with different values. `CustomAttribute` now marshals exactly one of the two, so read-modify-write keeps working: a decoded path lands in `SCIMPath` with `DirectoryPath` left nil, and on write `DirectoryPath` is sent when set, otherwise `SCIMPath`. Clearing a path still means leaving both nil.

## 2.2.0

- Add support for bulk invitation creation with the `invitation.BulkCreate` method.
- Add `NameQuery` to `user.ListParams`.

## 2.1.1

- Add `EmailAddressQuery`, `PhoneNumberQuery` and `UsernameQuery` to `user.ListParams`.
- Add support for `missing_member_with_elevated_permissions` checks to the `organization.List` method.

## 2.1.0

- Add support for sign in tokens API operations.
- Add `LegalAcceptedAt` to `User` and the ability to `SkipLegalChecks` when creating or updating a `User`.
- Add `EmailAddressQuery`, `PhoneNumberQuery` and `UsernameQuery` to `user.ListParams`.
- Add `RoleName` field to `OrganizationInvitation` and `OrganizationMembership`.
- Add support for deleting a user's external account via the `user.DeleteExternalAccount` method.
- Add support for listing all organization invitations for a user with the `user.ListOrganizationInvitations` method.
- Add support for listing all organization invitations for an instance with the `organizationinvitation.ListFromInstance` method.
- Add `RequestingUserID` parameter to `organizationinvitation.RevokeParams`.
- Update go-jose dependency to v3.0.3.

## 2.0.9

## 2.0.4

- Add `IgnoreDotsForGmailAddresses` field to `InstanceRestrictions` and `instancesettings.UpdateRestrictionsParams` (#293).

## 2.0.0

- Initial version for changelog.
- Complete rewrite, new library API.
