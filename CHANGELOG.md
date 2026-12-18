# Changelog

## Next release

- Add support for reading `GET /v1/organizations` page by page with cursors using `organization.Search`. It supports public and private metadata filters via `SearchParams.Metadata` and pages forward by `created_at` with `SearchParams.StartingAfter`.
- Add `FederatedOnly` to `clerk.User`. It is `true` when a federated sign-in created the user, and `nil` otherwise.
- Add `SSOConnectionID` to `clerk.Directory` and `directory.CreateParams`. It is the new name for `EnterpriseConnectionID`: a directory reports the same value under both, and `directory.Create` accepts either one.
- Add `OrganizationID` to `clerk.Directory`, `directory.CreateParams` and `directory.ListParams`. A directory reports the organization that owns it, `directory.Create` can create one for an organization with no enterprise connection, on instances that allow it, and `directory.List` filters by organization.
- Add `AffiliationVerifiedAt`, `AffiliationVerificationStrategy`, `OwnershipVerifiedAt` and `OwnershipVerificationStrategy` to `clerk.OrganizationAccessPolicyDomain`. They report when and how each of the domain's proofs was verified, and are nil until it is. A strategy of `backend_api` means the proof was set through the Backend API without a challenge.
- Add experimental `user.SendEmail`, which sends a transactional email to a user's primary email address. `user.SendEmailParams` has the fields of `email.SendParams` except `To`, and it sends the same request as `email.Send` with `To` set to the user's ID.
- Add `CC`, `BCC`, `Headers` and `Attachments` to the experimental `email.SendParams` and `user.SendEmailParams`, and add `email.Attachment`.
- Validate the token category from the `cat` header. The `http` middleware now accepts only session tokens: it rejects JWT template tokens and any other token through the authorization failure handler, before fetching the JWKS. Verify JWT template tokens with `jwt.Verify`, which accepts session and JWT template tokens and rejects other tokens and tokens without a `cat` header. OAuth access tokens, which have no `cat` header, pass `jwt.Verify` only with `ExpectedJWTHeaderType` set to `at+jwt`; `IgnoreJWTHeaderType` doesn't accept them. `jwt.Verify` also rejects tokens without a `sub` or `exp` claim. Add `jwt.SessionTokenCategory` and `clerk.UnverifiedToken.Category`, which `jwt.Decode` fills from the `cat` header.
- `clerktest.GenerateJWT` now sets the session token `cat` header; use `clerktest.WithCategory` to change or omit it. Tokens you sign yourself for tests need `"cat": "cl_B7d4PD111AAA"` in the protected header (`jwt.SessionTokenCategory`) to pass the `http` middleware and `jwt.Verify`.
- Add `SatisfiesMFA` to `clerk.SAMLConnection` and `samlconnection.UpdateParams`. A connection with it set counts its identity provider's sign-in as MFA: users who sign in or reverify through it aren't asked for a second factor or to set one up.
- Update go-jose dependency to v4.1.6 to fix [GHSA-mgcc-cww5-fp2q](https://github.com/advisories/GHSA-mgcc-cww5-fp2q), where a crafted token could tie up a CPU in `jwt.Decode` and the `http` middleware. Tokens signed with an algorithm go-jose doesn't support now fail in `jwt.Decode`, so the middleware treats them as missing instead of calling the authorization failure handler.
- Add support for the grouped log list with `logs.ListGrouped`, which returns each event group (a flow such as a sign-in) as one item next to the logs outside any group, as `clerk.GroupedLogList` items that hold either a `clerk.LogGroup` or a `clerk.Log`, and filters by group type and status through `logs.ListGroupsParams`. Add `logs.ListGroupEvents` to load the rest of a group from its `EventsCursor`, and `GroupID`, `GroupType` and `GroupStartedAt` to `clerk.Log`.
- `logs.List` now asks for `view=flat`, so it keeps returning the flat list when the API makes the grouped view its default.
- Add support for permanently deleting an invitation with `invitation.Delete`. Unlike `invitation.Revoke`, this removes the invitation record and the stored copies of its invitation email, so it can be used to honor a data erasure request from someone who was invited but never signed up.
- Add `IdpCertificates` to `clerk.SAMLConnection` and accept an `IdpCertificates` list in `samlconnection.CreateParams`, `samlconnection.UpdateParams`, `enterpriseconnection.CreateParamsSaml` and `enterpriseconnection.UpdateParamsSaml`. The single `IdpCertificate` param is deprecated in favor of the list.
- Add support for session tokens signed with ES256 (ECDSA P-256) alongside RS256. Clerk instances can publish multiple signing keys, and `jwt.Verify` and the `http` middleware pick the matching key by `kid` from the instance's JWKS.
- `clerk.JSONWebKeyFromPEM` and the `http.JSONWebKey` option now pick the algorithm from the public key type: RS256 for RSA, ES256, ES384, or ES512 for ECDSA P-256, P-384, or P-521, and EdDSA for Ed25519 (low-order Ed25519 keys are rejected). If your app pins an RSA key, [switch to JWKS before enabling ES256](README.md#switching-from-rs256-to-es256).
- The `http` middleware now caches the instance's full JWKS instead of individual keys. It makes fewer requests to Clerk, refetches once on an unknown `kid`, and stops trusting removed keys after a refresh.
- If you cache JSON Web Keys yourself for `jwt.Verify`, key your cache by instance and `kid`, and refetch the JWKS when you see an uncached `kid`.
- Add `clerktest.WithECDSAPrivateKey` (to sign ES256 tokens with `clerktest.GenerateJWT`) and `clerktest.ConvertKeysToJWKS` (to build a multi-key mock JWKS). `clerktest.ConvertToJWKS` now sets the matching algorithm for ECDSA and Ed25519 keys.
- Add support for changing when a session expires with `session.Update`. The new `ExpireAt` applies to that session only and can exceed the instance's session lifetime.
- Add support for merging two users with `user.Merge`, which moves the `FromUserID` user's identifications, second factors, organization memberships and metadata onto another user and deletes the `FromUserID` user. It returns a `clerk.UserMergeResult` holding the remaining user and the deleted one. Set `DryRun` to preview a merge.
- `user.Search` now reads `GET /v1/users` in cursor mode, and reports a remaining count through the new `SearchParams.RemainingCount`. The `Cursor` of `clerk.UserSearchList` is now a `clerk.UserSearchCursor`, which holds `RemainingCountExact` or `RemainingCountAtLeast` next to the existing cursor fields.
- Add `SkipRestrictionChecks` to `user.CreateParams`. Creating a user now runs the instance's allowlist, blocklist, blocked disposable email domains and blocked email subaddresses, the same as sign-up does; set this to exempt a single create, for a backend creating a user it already trusts.
- Remove `EndUserFacingOnly` from `logs.ListParams`. The API ignores `end_user_facing_only`, so the filter did nothing.
- Add `AppReviewAccount` to `clerk.User`, `user.CreateParams` and `user.UpdateParams`. An app review account can sign in with a password on a passwordless instance that has the Native API enabled, and skips Client Trust.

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
