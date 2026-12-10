# Changelog

## Next release

- Add experimental support for transactional email with the new `email` package. `email.Send` sends an email to an `Address` or to a `UserID`, whose primary email address Clerk looks up. Set `IdempotencyKey` to retry a send safely. `email.Get` returns a sent email and its status.
- Add experimental `user.SendEmail`, which sends a transactional email to a user's primary email address. `user.SendEmailParams` has the fields of `email.SendParams` except `To`.
- Add `CC`, `BCC`, `Headers` and `Attachments` to the experimental `email.SendParams` and `user.SendEmailParams`, and add `email.Attachment`.
- Add `clerk.APIRequest.SetIdempotencyKey`, which sets a request's `Idempotency-Key` header.
- Validate the token category from the `cat` header. The `http` middleware now accepts only session tokens: it rejects JWT template tokens and any other token through the authorization failure handler, before fetching the JWKS. Verify JWT template tokens with `jwt.Verify`, which accepts session and JWT template tokens and rejects other tokens and tokens without a `cat` header, except OAuth access tokens (`typ: at+jwt`), which have no `cat` header and still pass. `jwt.Verify` also rejects tokens without a `sub` or `exp` claim. Add `jwt.SessionTokenCategory` and `clerk.UnverifiedToken.Category`, which `jwt.Decode` fills from the `cat` header.
- `clerktest.SignJWT`, `clerktest.GenerateJWT` and `clerktest.GenerateES256JWT` now set the session token `cat` header. Tokens you sign yourself for tests need `"cat": "cl_B7d4PD111AAA"` in the protected header (`jwt.SessionTokenCategory`) to pass the `http` middleware and `jwt.Verify`.

## 2.11.1

- Fix the `http` middleware dropping cached keys when a JWKS response contains a `null` entry.
- Fix `jwt.Verify` errors not matching `jose.ErrCryptoFailure` or `jose.ErrUnsupportedKeyType` with `errors.Is` when a key doesn't match its algorithm or isn't supported.

## 2.11.0

- Add `ResetDeviceTrust` to `session.RevokeParams` and `user.UpdateParams`. Set it to `true` to make Clerk forget the affected devices, so the user's next sign-in on them counts as a new device. `user.Update` accepts it only with a new `Password` or `PasswordDigest` and `SignOutOfOtherSessions` set to `true`.
- Add support for session tokens signed with ES256 (ECDSA P-256), alongside RS256. An instance can publish several signing keys, and `jwt.Verify` and the `http` middleware verify each token with the key its kid names in the instance's JWKS.
- `clerk.JSONWebKeyFromPEM` and the `http.JSONWebKey` option now pick the algorithm from the key: ES256, ES384 or ES512 for a P-256, P-384 or P-521 key, and EdDSA for an Ed25519 key. RSA keys still use RS256. A pinned key only verifies tokens signed with its own algorithm, so to accept tokens signed by any of an instance's keys, verify against the instance's JWKS.
- If you cache JSON web keys yourself for `jwt.Verify`, cache them by instance and kid, and fetch the JWKS again when a token has a kid you haven't cached. The `http` middleware does this for you.
- The `http` middleware now caches the instance's whole JWKS, so it makes fewer requests to Clerk, and it stops trusting a key Clerk has removed the next time it refreshes the JWKS.
- Add `clerktest.GenerateES256JWT`, `clerktest.SignJWT` and `clerktest.ConvertKeysToJWKS`. `clerktest.ConvertToJWKS` now publishes ECDSA and Ed25519 keys with their matching algorithm.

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
