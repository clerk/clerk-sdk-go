// Package http provides HTTP utilities and handler middleware.
package http

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/jwks"
	"github.com/clerk/clerk-sdk-go/v3/jwt"
)

// RequireHeaderAuthorization will respond with HTTP 403 Forbidden if
// there are no session claims in the request context after
// WithHeaderAuthorization runs. Requests that WithHeaderAuthorization
// rejects get its response instead, 401 Unauthorized by default.
func RequireHeaderAuthorization(opts ...AuthorizationOption) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return WithHeaderAuthorization(opts...)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			if !ok || claims == nil {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

// WithHeaderAuthorization checks the Authorization request header
// for a valid Clerk authorization JWT. The token is parsed and verified
// and the active session claims are written to the http.Request context.
// The middleware uses Bearer authentication, so the Authorization header
// is expected to have the following format:
// Authorization: Bearer <token>
//
// If there is no token, or the token cannot be decoded as a JWT, the
// next handler is called without adding session claims to the request
// context, and the AuthorizationFailureHandler is not called. A JWT
// whose key cannot be found or that fails verification is handled by
// the AuthorizationFailureHandler. Handlers that require
// authentication must check clerk.SessionClaimsFromContext, or use
// RequireHeaderAuthorization.
func WithHeaderAuthorization(opts ...AuthorizationOption) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			params := &AuthorizationParams{}
			for _, opt := range opts {
				err := opt(params)
				if err != nil {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
			}
			if params.Clock == nil {
				params.Clock = clerk.NewClock()
			}
			if params.AuthorizationFailureHandler == nil {
				params.AuthorizationFailureHandler = http.HandlerFunc(defaultAuthorizationFailureHandler)
			}
			if params.AuthorizationJWTExtractor == nil {
				params.AuthorizationJWTExtractor = defaultAuthorizationJWTExtractor
			}

			token := params.AuthorizationJWTExtractor(r)
			if token == "" {
				next.ServeHTTP(w, r)
				return
			}
			decoded, err := jwt.Decode(r.Context(), &jwt.DecodeParams{Token: token})
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			if decoded.Category != jwt.SessionTokenCategory {
				params.AuthorizationFailureHandler.ServeHTTP(w, r)
				return
			}
			if params.JWK == nil {
				params.JWK, err = getJWK(r.Context(), params.JWKSClient, decoded.KeyID, params.Clock)
				if err != nil {
					params.AuthorizationFailureHandler.ServeHTTP(w, r)
					return
				}
			}
			params.Token = token
			claims, err := jwt.Verify(r.Context(), &params.VerifyParams)
			if err != nil {
				params.AuthorizationFailureHandler.ServeHTTP(w, r)
				return
			}

			// Token was verified. Add the session claims to the request context.
			newCtx := clerk.ContextWithSessionClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(newCtx))
		})
	}
}

func defaultAuthorizationFailureHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
}

func defaultAuthorizationJWTExtractor(r *http.Request) string {
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	return strings.TrimPrefix(authorization, "Bearer ")
}

// getJWK returns the JSON Web Key matching kid from the instance's JWKS.
// It checks the cached JWKS first. If the cache is empty, expired, or
// missing kid, it fetches the JWKS from the API once. Concurrent
// refreshes are ordered so an older response cannot overwrite a newer one.
func getJWK(ctx context.Context, jwksClient *jwks.Client, kid string, clock clerk.Clock) (*clerk.JSONWebKey, error) {
	if kid == "" {
		return nil, fmt.Errorf("missing jwt kid header claim")
	}
	if jwksClient == nil {
		jwksClient = &jwks.Client{Backend: clerk.GetBackend()}
	}

	scope, cacheable := jwkCacheScope(jwksClient)
	var cache *jwkCache
	var refreshID uint64
	if cacheable {
		cache = getCache()
		if jwk := cache.Get(scope, kid, clock.Now().UTC()); jwk != nil {
			return jwk, nil
		}
		refreshID = cache.refreshSequence.Add(1)
	}

	set, err := jwksClient.Get(ctx, &jwks.GetParams{})
	if err != nil {
		return nil, err
	}
	if set == nil || set.Keys == nil {
		return nil, fmt.Errorf("missing jwks keys array")
	}
	if cache != nil {
		now := clock.Now().UTC()
		cache.Set(scope, set, refreshID, now)
		if jwk := cache.Get(scope, kid, now); jwk != nil {
			return jwk, nil
		}
	} else {
		for _, k := range set.Keys {
			if k != nil && k.KeyID == kid {
				return k, nil
			}
		}
	}
	return nil, fmt.Errorf("missing json web key")
}

// jwkCacheScope identifies the Clerk instance whose credentials will be
// used to fetch the JWK set. Without this, a set cached for one instance
// would be served to another, letting a token minted by instance B
// authenticate against instance A in any process that serves both
// (SDK-149).
//
// Returns false for a custom Backend that does not implement
// [clerk.CacheScoper], in which case the caller must skip the cache rather
// than risk sharing keys across instances.
func jwkCacheScope(jwksClient *jwks.Client) (string, bool) {
	backend := jwksClient.Backend
	if backend == nil {
		backend = clerk.GetBackend()
	}

	scoper, ok := backend.(clerk.CacheScoper)
	if !ok {
		return "", false
	}
	return scoper.CacheScope(), true
}

type AuthorizationParams struct {
	jwt.VerifyParams
	// AuthorizationFailureHandler gets executed when request authorization
	// fails. Pass a custom http.Handler to control the http.Response for
	// invalid authorization. The default is a Response with an empty body
	// and 401 Unauthorized status.
	AuthorizationFailureHandler http.Handler
	// JWKSClient is the jwks.Client that will be used to fetch the
	// JSON Web Key Set. A default client will be used if none is
	// provided.
	JWKSClient *jwks.Client
	// AuthorizationJWTExtractor is a custom function to extract the Clerk
	// authorization JWT from the http.Request.
	AuthorizationJWTExtractor func(r *http.Request) string
}

// AuthorizationOption is a functional parameter for configuring
// authorization options.
type AuthorizationOption func(*AuthorizationParams) error

// AuthorizationJWTExtractor allows to provide a custom function
// to extract the JWT from the http.Request.
func AuthorizationJWTExtractor(extractor func(r *http.Request) string) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.AuthorizationJWTExtractor = extractor
		return nil
	}
}

// AuthorizationFailureHandler allows to provide a handler that
// writes the response in case of authorization failures.
// The default behavior is a response with an empty body and 401
// Unauthorized status.
func AuthorizationFailureHandler(h http.Handler) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.AuthorizationFailureHandler = h
		return nil
	}
}

// AuthorizedParty allows to provide a handler that accepts the
// 'azp' claim.
// The handler can be used to perform validations on the azp claim
// and should return false to indicate that something is wrong.
func AuthorizedParty(handler func(string) bool) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.AuthorizedPartyHandler = handler
		return nil
	}
}

// AuthorizedPartyMatches registers a handler that checks that the
// 'azp' claim's value is included in the provided parties.
func AuthorizedPartyMatches(parties ...string) AuthorizationOption {
	authorizedParties := make(map[string]struct{})
	for _, p := range parties {
		authorizedParties[p] = struct{}{}
	}

	return func(params *AuthorizationParams) error {
		params.AuthorizedPartyHandler = func(azp string) bool {
			if azp == "" || len(authorizedParties) == 0 {
				return true
			}
			_, ok := authorizedParties[azp]
			return ok
		}
		return nil
	}
}

// Clock allows to pass a clock implementation that will be the
// authority for time related operations.
// You can use a custom clock for testing purposes, or to
// eliminate clock skew if your code runs on different servers.
func Clock(c clerk.Clock) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.Clock = c
		return nil
	}
}

// CustomClaimsConstructor allows to pass a constructor function
// which returns a pointer to a type (struct) to hold custom token
// claims.
// The instance of the custom claims type will be then made available
// through the clerk.SessionClaims struct.
//
//	// Define a type to describe the custom claims.
//	type MyCustomClaims struct {
//		ACustomClaim string `json:"a_custom_claim"`
//	}
//
//	// In your HTTP server mux, configure the middleware with
//	// the custom claims constructor.
//	WithHeaderAuthorization(CustomClaimsConstructor(func(_ context.Context) any {
//		return &MyCustomClaims{}
//	})
//
//	// In the HTTP handler, access the active session claims. The
//	// custom claims are available in the SessionClaims.Custom field.
//	sessionClaims, ok := clerk.SessionClaimsFromContext(r.Context())
//	customClaims, ok := sessionClaims.Custom.(*MyCustomClaims)
func CustomClaimsConstructor(constructor func(context.Context) any) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.CustomClaimsConstructor = constructor
		return nil
	}
}

// Leeway allows to set a custom leeway when comparing time values
// for JWT verification.
// The leeway gives some extra time to the token. That is, if the
// token is expired, it will still be accepted for 'leeway' amount
// of time.
// This option accomodates for clock skew.
func Leeway(leeway time.Duration) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.Leeway = leeway
		return nil
	}
}

// ProxyURL can be used to set the URL that proxies the Clerk Frontend
// API. Useful for proxy based setups.
// See https://clerk.com/docs/advanced-usage/using-proxies
func ProxyURL(proxyURL string) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.ProxyURL = clerk.String(proxyURL)
		return nil
	}
}

// Satellite can be used to signify that the authorization happens
// on a satellite domain.
// See https://clerk.com/docs/advanced-usage/satellite-domains
func Satellite(isSatellite bool) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.IsSatellite = isSatellite
		return nil
	}
}

// IgnoreJWTHeaderType skips validation of the JWT "typ" header during
// verification. By default, the typ header must be "JWT" (or the value
// set with ExpectedJWTHeaderType). If both options are set, ignore wins.
func IgnoreJWTHeaderType() AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.IgnoreJWTHeaderType = true
		return nil
	}
}

// ExpectedJWTHeaderType sets the required value of the JWT "typ" header.
// The empty string means "JWT". Ignored when IgnoreJWTHeaderType is used.
func ExpectedJWTHeaderType(typ string) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.ExpectedJWTHeaderType = typ
		return nil
	}
}

// JSONWebKey configures a pinned PEM-encoded public key (with or without
// the PEM header and footer) used to verify authorization JWTs.
//
// The algorithm is inferred from the key type: RS256 for RSA, ES256,
// ES384, or ES512 for ECDSA P-256, P-384, or P-521, and EdDSA for
// Ed25519. A pinned key verifies only tokens signed with its own
// algorithm and never fetches the JWKS from the Clerk API. It is the
// caller's responsibility to update the key when keys rotate.
//
// Without this option, the middleware fetches the instance's JWKS from
// the Clerk API, caches it for one hour, and refetches immediately if a
// token carries a kid not in the cached set. Omit this option if your
// instance signs tokens with multiple keys (for example, both RS256 and
// ES256).
func JSONWebKey(key string) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		// From the Clerk docs: "Note that the JWT Verification key is not in
		// PEM format, the header and footer are missing, in order to be shorter
		// and single-line for easier setup."
		if !strings.HasPrefix(key, "-----BEGIN") {
			key = "-----BEGIN PUBLIC KEY-----\n" + key + "\n-----END PUBLIC KEY-----"
		}
		jwk, err := clerk.JSONWebKeyFromPEM(key)
		if err != nil {
			return err
		}
		params.JWK = jwk
		return nil
	}
}

// JWKSClient allows to provide a custom jwks.Client that will be
// used when fetching the JSON Web Key Set with which the JWT
// will be verified.
// The JSONWebKey option takes precedence. If a web key is already
// provided through the JSONWebKey option, the JWKS client will
// not be used at all.
func JWKSClient(client *jwks.Client) AuthorizationOption {
	return func(params *AuthorizationParams) error {
		params.JWKSClient = client
		return nil
	}
}

// jwkCache stores fetched JSON Web Key Sets, keyed by Clerk instance scope.
type jwkCache struct {
	mu              sync.RWMutex
	entries         map[string]*cacheEntry
	refreshSequence atomic.Uint64
}

// cacheEntry holds the keys from a single JWKS fetch, indexed by kid.
type cacheEntry struct {
	keys      map[string]*clerk.JSONWebKey
	expiresAt time.Time
	refreshID uint64
}

// Get returns the cached key for scope and kid, or nil if the entry is
// missing, expired at t, or does not contain kid.
func (c *jwkCache) Get(scope, kid string, t time.Time) *clerk.JSONWebKey {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[scope]
	if !ok || entry == nil || !entry.expiresAt.After(t) {
		return nil
	}
	return entry.keys[kid]
}

// Set stores the keys from set under scope with a one-hour expiry,
// ignoring responses from refreshes older than the latest stored refresh.
// If set contains a null entry (malformed response) and a live entry
// exists, existing cached keys and their expiry are preserved while any
// new valid keys from set are added.
func (c *jwkCache) Set(scope string, set *clerk.JSONWebKeySet, refreshID uint64, now time.Time) {
	keys := make(map[string]*clerk.JSONWebKey, len(set.Keys))
	// Keep the first key for each kid so cache hits match linear lookup.
	for _, k := range set.Keys {
		if k != nil && k.KeyID != "" && keys[k.KeyID] == nil {
			keys[k.KeyID] = k
		}
	}
	expiresAt := now.Add(time.Hour)
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := c.entries[scope]
	if entry != nil && entry.refreshID > refreshID {
		return
	}
	if entry != nil && entry.expiresAt.After(now) && slices.Contains(set.Keys, nil) {
		for kid, k := range entry.keys {
			keys[kid] = k
		}
		expiresAt = entry.expiresAt
	}
	c.entries[scope] = &cacheEntry{
		keys:      keys,
		expiresAt: expiresAt,
		refreshID: refreshID,
	}
}

var cacheInit sync.Once

// A "singleton" JWK cache for the package.
var cache *jwkCache

// getCache returns the library's default cache singleton.
// The cache is a package-level variable, but entries are scoped to the
// Clerk instance they were fetched for (see jwkCacheScope), so it is safe
// to use with more than one Clerk API secret key in the same process.
func getCache() *jwkCache {
	cacheInit.Do(func() {
		cache = &jwkCache{
			entries: map[string]*cacheEntry{},
		}
	})
	return cache
}

func NeedsSessionReverification(policy clerk.SessionReverificationPolicy) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			if !ok || claims == nil {
				w.WriteHeader(http.StatusForbidden)
				return
			}

			if claims.NeedsReverification(policy) {
				WriteNeedsReverificationResponse(w, policy)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
