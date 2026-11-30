# Changelog

## Next release

- Add `ResetDeviceTrust` to `session.RevokeParams` and `user.UpdateParams`. Set it to `true` to make Clerk forget the affected devices, so the user's next sign-in on them counts as a new device. `user.Update` accepts it only with a new `Password` or `PasswordDigest` and `SignOutOfOtherSessions` set to `true`.
- Add support for session tokens signed with ES256 (ECDSA P-256), alongside RS256. An instance can publish several signing keys, such as an RSA key and a P-256 key under different kids (a P-256 key's kid has the form `ins_<instance id>:<key id>`), and a token can be signed with any of them. `jwt.Verify` and the `http` middleware verify an ES256 token against the instance's P-256 key from its JWKS. `jwt.Verify` also rejects a JWK whose key type or curve doesn't fit its `alg`, so an RSA key never verifies an ES256 token and a P-256 key never verifies an RS256 one.
- `clerk.JSONWebKeyFromPEM` and the `http.JSONWebKey` option accept an ECDSA public key on P-256, P-384 or P-521. A key passed to `http.JSONWebKey` or `clerk.JSONWebKeyFromPEM` verifies only tokens signed with its own algorithm (RS256 for RSA, and ES256, ES384 or ES512 for P-256, P-384 or P-521), and the middleware never fetches the JWKS when one is passed. To accept tokens signed by any of an instance's keys, verify against the instance's JWKS.
- If you cache JSON web keys yourself for `jwt.Verify`, cache them by the configured Clerk instance and kid. Fetch that instance's JWKS again when a token has a kid you haven't cached, since an instance can publish multiple signing keys. The `http` middleware does this for you.
- `clerk.JSONWebKeyFromPEM` now returns an error for a public key that is neither RSA nor ECDSA on P-256, P-384 or P-521, such as an Ed25519 key. The `http.JSONWebKey` option then fails, so the middleware responds with 401 Unauthorized on every route it guards.
- The `http` middleware's JWK cache now holds the instance's whole JWKS. A token whose kid isn't in the cached set makes the middleware fetch the JWKS once more before rejecting the token. The cache keeps the newest successful refresh, so removed keys stop being trusted once a refresh sees the change.
- Add `clerktest.GenerateES256JWT`, `clerktest.SignJWT` and `clerktest.ConvertKeysToJWKS`. `clerktest.ConvertToJWKS` publishes a P-256 key for ES256, and now fails the test for a key that is neither RSA nor P-256.

## 2.10.0

- Add support for reading `GET /v1/users` page by page with cursors using `user.Search`. It supports metadata filters and can report how many users remain through `SearchParams.RemainingCount`.
- Add `user.ListWithoutCount`, which returns a page of users without the extra request to count them that `user.List` makes. Use it when you don't need `TotalCount`: counting can be slow for a search over many users, and `user.List` fails when the count does.

## 2.9.0

- Fix the `http` middleware's JWK cache extending an entry's expiry on every cache hit. Entries now expire one hour after they're fetched.
- Scope the `http` middleware's JWK cache to the Clerk instance a key was fetched for, so a process that serves several instances keeps their keys separate. A custom `Backend` that doesn't implement the new `clerk.CacheScoper` interface skips the cache. Add `clerktest.ConvertToJWKS`.
- Add support for changing when a session expires with `session.Update`. The new `ExpireAt` applies to that session only and can exceed the instance's session lifetime.
- Add support for merging two users with `user.Merge`, which moves the `FromUserID` user's identifications, second factors, organization memberships and metadata onto another user and deletes the `FromUserID` user. It returns a `clerk.UserMergeResult` holding the remaining user and the deleted one. Set `DryRun` to preview a merge.

## 2.8.0

- Update go-jose dependency to v4.1.6 to fix [GHSA-mgcc-cww5-fp2q](https://github.com/advisories/GHSA-mgcc-cww5-fp2q), where a crafted token could tie up a CPU in `jwt.Decode` and the `http` middleware. Tokens signed with an algorithm go-jose doesn't support now fail in `jwt.Decode`, so the middleware treats them as missing instead of calling the authorization failure handler.
- Add support for permanently deleting an invitation with `invitation.Delete`. Unlike `invitation.Revoke`, this removes the invitation record and the stored copies of its invitation email, so it can be used to honor a data erasure request from someone who was invited but never signed up.
- Add support for removing a user's password with `user.RemovePassword`.
- Add `SkipRestrictionChecks` to `user.CreateParams`. Creating a user now runs the instance's allowlist, blocklist, blocked disposable email domains and blocked email subaddresses, the same as sign-up does; set this to exempt a single create, for a backend creating a user it already trusts.

## 2.3.1

- Fix parsing the org claims in the new JWT session token version.

## 2.3.0

- Add support for the OAuth Applications API. Added the oauthapplication package for API operations and a clerk.OAuthApplication type.
- Add support for multiple invitation templates with the `TemplateSlug` field in `invitation.Create`.
- Add support for listing and creating waitlist entries with the `waitlistentry.List` and `waitlistentry.Create` methods.
- Add support for fetching an organization with its members count, via a new `organizations.GetWithParams` method.
- Add support for session reverification with `SessionClaims.NeedsReverification()`, `SessionReverificationPolicy`, predefined policies like `SessionReverificationStrict`, and middleware via `http.NeedsSessionReverification()`.
- Handles new JWT session token version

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
