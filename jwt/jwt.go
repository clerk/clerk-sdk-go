// Package jwt provides operations for decoding and validating
// JSON Web Tokens.
package jwt

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/jwks"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// Every JWS algorithm go-jose supports, as JWT templates aren't limited to
// RS256. Verify separately requires the token alg to match the JWK.
var signatureAlgorithms = []jose.SignatureAlgorithm{
	jose.EdDSA,
	jose.HS256, jose.HS384, jose.HS512,
	jose.RS256, jose.RS384, jose.RS512,
	jose.ES256, jose.ES384, jose.ES512,
	jose.PS256, jose.PS384, jose.PS512,
}

// SessionTokenCategory is the cat header Clerk sets on session tokens.
const SessionTokenCategory = "cl_B7d4PD111AAA"

const jwtTemplateCategory = "cl_B7d4PD222AAA"

// AuthorizedPartyHandler is a type that can be used to perform checks
// on the 'azp' claim.
type AuthorizedPartyHandler func(string) bool

// CustomClaimsConstructor can initialize structs for holding custom
// JWT claims.
type CustomClaimsConstructor func(context.Context) any

type VerifyParams struct {
	// Token is the JWT that will be verified. Required.
	Token string
	// JWK is the custom JSON Web Key that will be used to verify the
	// Token with.
	// If JWK.Key is a jose.JSONWebKeySet (value or pointer), Verify picks
	// the key matching the token's kid from the set.
	// If the JWK parameter is provided, the Verify method won't
	// fetch the JSON Web Key Set and there's no need to provide
	// the JWKSClient parameter.
	JWK *clerk.JSONWebKey
	// JWKSClient is a jwks API client that will be used to fetch the
	// JSON Web Key Set for verifying the Token with.
	// If the JWK parameter is provided, the JWKSClient is not needed.
	// If no JWK or JWKSClient is provided, the Verify method will use
	// a JWKSClient with the default Backend.
	JWKSClient *jwks.Client
	// Clock can be used to keep track of time and will replace usage of
	// the [time] package. Pass a custom Clock to control the source of
	// time or facilitate testing chronologically sensitive flows.
	Clock clerk.Clock
	// CustomClaimsConstructor will be called when parsing the Token's
	// claims. It's useful for parsing custom claims into user-defined
	// types.
	// Make sure it returns a pointer to a type (struct) that describes
	// any custom claims schema with the correct JSON tags.
	//	type MyCustomClaims struct {}
	//	VerifyParams{
	//		CustomClaimsConstructor: func(_ context.Context) any {
	//			return &MyCustomClaims{}
	//		},
	//	}
	CustomClaimsConstructor CustomClaimsConstructor
	// Leeway is the duration which the JWT is considered valid after
	// it's expired. Useful for defending against server clock skews.
	Leeway time.Duration
	// IsSatellite signifies that the JWT is verified on a satellite domain.
	IsSatellite bool
	// ProxyURL is the URL of the server that proxies the Clerk Frontend API.
	ProxyURL *string
	// AuthorizedPartyHandler can be used to perform validations on the
	// 'azp' claim.
	AuthorizedPartyHandler AuthorizedPartyHandler
	// IgnoreJWTHeaderType, when true, skips validation of the JWS "typ"
	// header. When false (default), the typ header must match
	// ExpectedJWTHeaderType, or "JWT" if ExpectedJWTHeaderType is empty.
	IgnoreJWTHeaderType bool
	// ExpectedJWTHeaderType is the required value of the JWT "typ" header
	// for verification to succeed. The empty string means "JWT".
	// Ignored when IgnoreJWTHeaderType is true. Set it to "at+jwt" to
	// verify OAuth access tokens, which carry no "cat" header.
	ExpectedJWTHeaderType string
}

type version2Claims struct {
	Features     string                     `json:"fea"`
	Organization version2OrganizationClaims `json:"o"`
}

type version2OrganizationClaims struct {
	ID                        string `json:"id"`
	Slug                      string `json:"slg"`
	Role                      string `json:"rol"`
	Permissions               string `json:"per"`
	FeaturePermissionMappings string `json:"fpm"`
}

// Verify verifies a Clerk session or JWT template token and returns
// its claims, or an OAuth access token when ExpectedJWTHeaderType is
// "at+jwt". Other Clerk tokens, such as M2M tokens and OIDC ID tokens,
// are rejected. Verify doesn't check an OAuth access token's audience.
// To accept only session tokens, check Category from Decode against
// SessionTokenCategory, or use the http middleware.
func Verify(ctx context.Context, params *VerifyParams) (*clerk.SessionClaims, error) {
	parsedToken, err := jwt.ParseSigned(params.Token, signatureAlgorithms)
	if err != nil {
		return nil, err
	}
	if len(parsedToken.Headers) == 0 {
		return nil, fmt.Errorf("missing JWT headers")
	}
	if !params.IgnoreJWTHeaderType {
		// Default to requiring typ = "JWT" if no expected type is provided.
		want := params.ExpectedJWTHeaderType
		if want == "" {
			want = "JWT"
		}
		got := jwtHeaderType(parsedToken.Headers[0])
		if got != want {
			return nil, fmt.Errorf("invalid JWT typ header: got %q, want %q", got, want)
		}
	}
	header := parsedToken.Headers[0]
	if cat := tokenCategory(header); cat != SessionTokenCategory && cat != jwtTemplateCategory {
		if cat == "" && isOAuthAccessTokenType(jwtHeaderType(header)) {
			// The typ check above already matched the opt-in.
			if params.IgnoreJWTHeaderType || !isOAuthAccessTokenType(params.ExpectedJWTHeaderType) {
				return nil, fmt.Errorf("set ExpectedJWTHeaderType to %q to verify OAuth access tokens", jwtHeaderType(header))
			}
		} else {
			return nil, fmt.Errorf("invalid token category %q", cat)
		}
	}
	jwk := params.JWK
	if jwk == nil {
		jwk, err = GetJSONWebKey(ctx, &GetJSONWebKeyParams{
			KeyID:      header.KeyID,
			JWKSClient: params.JWKSClient,
		})
		if err != nil {
			return nil, err
		}
	}
	if jwk == nil {
		return nil, fmt.Errorf("missing json web key, need to set JWK in the params")
	}

	// Let the JWK decide the algorithm, not the token header. Both the
	// token's alg header and the underlying key type must match jwk.Algorithm.
	if header.Algorithm != jwk.Algorithm {
		return nil, fmt.Errorf("invalid signing algorithm %s", jwk.Algorithm)
	}
	key := jwk.Key
	if set, ok := key.(jose.JSONWebKeySet); ok {
		key = &set
	}
	if set, ok := key.(*jose.JSONWebKeySet); ok {
		if set == nil || header.KeyID == "" {
			return nil, jose.ErrJWKSKidNotFound
		}
		matches := set.Key(header.KeyID)
		if len(matches) == 0 {
			return nil, jose.ErrJWKSKidNotFound
		}
		key = matches[0].Key
	}
	if err := checkKeyFitsAlgorithm(key, jose.SignatureAlgorithm(jwk.Algorithm)); err != nil {
		return nil, fmt.Errorf("json web key cannot verify signing algorithm %s: %w", jwk.Algorithm, err)
	}

	claims := &clerk.SessionClaims{}
	v2Claims := &version2Claims{}
	allClaims := []any{claims, v2Claims}
	if params.CustomClaimsConstructor != nil {
		claims.Custom = params.CustomClaimsConstructor(ctx)
		allClaims = append(allClaims, claims.Custom)
	}
	err = parsedToken.Claims(key, allClaims...)
	if err != nil {
		return nil, err
	}

	clock := params.Clock
	if clock == nil {
		clock = clerk.NewClock()
	}
	err = claims.ValidateWithLeeway(clock.Now().UTC(), params.Leeway)
	if err != nil {
		return nil, err
	}

	if claims.Version == 2 && v2Claims.Organization.ID != "" {
		claims.ActiveOrganizationID = v2Claims.Organization.ID
		claims.ActiveOrganizationSlug = v2Claims.Organization.Slug
		claims.ActiveOrganizationRole = "org:" + v2Claims.Organization.Role
		claims.ActiveOrganizationPermissions = extractOrganizationPermissions(v2Claims)
	} else {
		// In the older version (i.e. version 1), we were not including the
		// `v` claim, so we expect it to have Go's zero value.
		claims.Version = 1
	}

	// Non-satellite domains must validate the issuer.
	if !params.IsSatellite && !isValidIssuer(claims.Issuer, params.ProxyURL) {
		return nil, fmt.Errorf("invalid issuer %s", claims.Issuer)
	}

	if params.AuthorizedPartyHandler != nil && !params.AuthorizedPartyHandler(claims.AuthorizedParty) {
		return nil, fmt.Errorf("invalid authorized party %s", claims.AuthorizedParty)
	}
	if claims.Subject == "" || claims.Expiry == nil {
		return nil, fmt.Errorf("missing sub or exp claim")
	}

	return claims, nil
}

// checkKeyFitsAlgorithm verifies that key has the right type (and curve,
// for ECDSA) to verify signatures for alg.
//
// It returns jose.ErrUnsupportedKeyType for unsupported key types and
// jose.ErrCryptoFailure when the key does not match alg, so callers can
// match errors from go-jose with errors.Is. Nil or empty keys of accepted
// types pass through so go-jose returns its own error.
func checkKeyFitsAlgorithm(key any, alg jose.SignatureAlgorithm) error {
	switch k := key.(type) {
	case *rsa.PublicKey:
		if k == nil {
			return nil
		}
		switch alg {
		case jose.RS256, jose.RS384, jose.RS512, jose.PS256, jose.PS384, jose.PS512:
			return nil
		}
	case *ecdsa.PublicKey:
		if k == nil {
			return nil
		}
		switch {
		case alg == jose.ES256 && k.Curve == elliptic.P256(),
			alg == jose.ES384 && k.Curve == elliptic.P384(),
			alg == jose.ES512 && k.Curve == elliptic.P521():
			return nil
		}
	case ed25519.PublicKey:
		if alg == jose.EdDSA || len(k) == 0 {
			return nil
		}
	case []byte:
		switch alg {
		case jose.HS256, jose.HS384, jose.HS512:
			return nil
		}
	case jose.JSONWebKey:
		return checkKeyFitsAlgorithm(k.Key, alg)
	case *jose.JSONWebKey:
		if k == nil {
			return nil
		}
		return checkKeyFitsAlgorithm(k.Key, alg)
	case jose.OpaqueVerifier:
		// Custom verifiers receive the algorithm and enforce compatibility themselves.
		return nil
	default:
		return jose.ErrUnsupportedKeyType
	}
	return jose.ErrCryptoFailure
}

func extractOrganizationPermissions(claims *version2Claims) []string {
	if claims.Organization.ID == "" {
		return nil
	}
	permissions := strings.Split(claims.Organization.Permissions, ",")
	mappings := strings.Split(claims.Organization.FeaturePermissionMappings, ",")
	organizationPermissions := make([]string, 0)
	for i, feature := range strings.Split(claims.Features, ",") {
		scopeAndFeature := strings.Split(feature, ":")
		if len(scopeAndFeature) < 2 {
			// This shouldn't happen, something is wrong with the session token.
			continue
		}
		if !strings.Contains(scopeAndFeature[0], "o") {
			// This is not an organization feature, ignore.
			continue
		}
		if i >= len(mappings) {
			// No mappings for this feature.
			continue
		}
		// Masks are arbitrary-width unsigned decimal integers: their bit
		// width is len(permissions), which is not bounded by any integer
		// type. Parse with big.Int so a wide mask is decoded exactly
		// rather than being rejected as out of range.
		mapping, ok := new(big.Int).SetString(mappings[i], 10)
		if !ok || mapping.Sign() < 0 {
			// Malformed token. A negative mask means the issuer overflowed
			// a signed integer while encoding, so no bit in it can be
			// trusted; grant nothing for this feature.
			continue
		}
		if mapping.BitLen() > len(permissions) {
			// Malformed token
			continue
		}
		for j := range permissions {
			if mapping.Bit(j) == 0 {
				// Disabled
				continue
			}
			organizationPermission := fmt.Sprintf("org:%s:%s", scopeAndFeature[1], permissions[j])
			organizationPermissions = append(organizationPermissions, organizationPermission)
		}
	}
	return organizationPermissions
}

func isOAuthAccessTokenType(typ string) bool {
	return typ == "at+jwt" || typ == "application/at+jwt"
}

func tokenCategory(header jose.Header) string {
	cat, _ := header.ExtraHeaders["cat"].(string)
	return cat
}

func isValidIssuer(iss string, proxyURL *string) bool {
	if proxyURL != nil {
		return iss == *proxyURL
	}
	return strings.HasPrefix(iss, "https://clerk.") ||
		strings.Contains(iss, ".clerk.accounts")
}

// jwtHeaderType returns the JWS "typ" header value from a parsed go-jose header.
// Returns empty string if the header is missing.
func jwtHeaderType(h jose.Header) string {
	if h.ExtraHeaders == nil {
		return ""
	}
	v, ok := h.ExtraHeaders[jose.HeaderType]
	if !ok || v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	default:
		return fmt.Sprint(v)
	}
}

type DecodeParams struct {
	Token string
}

// Decode decodes a JWT without verifying it.
// WARNING: The token is not validated, therefore the returned Claims
// should NOT be trusted.
func Decode(_ context.Context, params *DecodeParams) (*clerk.UnverifiedToken, error) {
	parsedToken, err := jwt.ParseSigned(params.Token, signatureAlgorithms)
	if err != nil {
		return nil, err
	}

	standardClaims := clerk.RegisteredClaims{}
	extraClaims := make(map[string]any)
	err = parsedToken.UnsafeClaimsWithoutVerification(&standardClaims, &extraClaims)
	if err != nil {
		return nil, err
	}

	// Delete any standard claims included in the extra claims.
	standardClaimsKeys := []string{"iss", "sub", "aud", "exp", "nbf", "iat", "jti"}
	for _, key := range standardClaimsKeys {
		delete(extraClaims, key)
	}

	claims := &clerk.UnverifiedToken{
		RegisteredClaims: standardClaims,
		Extra:            extraClaims,
	}
	if len(parsedToken.Headers) > 0 {
		claims.KeyID = parsedToken.Headers[0].KeyID
		claims.Category = tokenCategory(parsedToken.Headers[0])
	}
	return claims, nil
}

type GetJSONWebKeyParams struct {
	// KeyID is the token's 'kid' claim.
	KeyID string
	// JWKSClient can be used to call the jwks Get Clerk API operation.
	JWKSClient *jwks.Client
}

// GetJSONWebKey fetches the JSON Web Key Set from the Clerk API
// and returns the JSON Web Key corresponding to the provided KeyID.
// A default client will be initialized if the provided JWKSClient
// is nil.
func GetJSONWebKey(ctx context.Context, params *GetJSONWebKeyParams) (*clerk.JSONWebKey, error) {
	if params.KeyID == "" {
		return nil, fmt.Errorf("missing jwt kid header claim")
	}

	jwksClient := params.JWKSClient
	if jwksClient == nil {
		jwksClient = &jwks.Client{
			Backend: clerk.GetBackend(),
		}
	}
	jwks, err := jwksClient.Get(ctx, &jwks.GetParams{})
	if err != nil {
		return nil, err
	}
	if jwks == nil {
		return nil, fmt.Errorf("no jwks found")
	}

	for _, k := range jwks.Keys {
		if k != nil && k.KeyID == params.KeyID {
			return k, nil
		}
	}
	return nil, fmt.Errorf("missing json web key")
}
