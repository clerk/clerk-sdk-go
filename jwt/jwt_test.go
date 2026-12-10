package jwt

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/clerktest"
	"github.com/clerk/clerk-sdk-go/v3/jwks"
	"github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerify_InvalidParams(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"
	token, pubKey := clerktest.GenerateJWT(t, map[string]any{"iss": "https://clerk.com", "sub": "user_123", "exp": time.Now().Add(time.Hour).Unix()}, clerktest.WithKID(kid))

	// Verifying with wrong public key for the key.
	_, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       nil,
			KeyID:     kid,
			Algorithm: string(jose.EdDSA),
			Use:       "sig",
		},
	})
	require.Error(t, err)

	// Verifying with wrong algorithm for the key.
	_, err = Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.EdDSA),
			Use:       "sig",
		},
	})
	require.Error(t, err)

	// Verify with correct JSON web key.
	validKey := &clerk.JSONWebKey{
		Key:       pubKey,
		KeyID:     kid,
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}
	_, err = Verify(ctx, &VerifyParams{
		Token: token,
		JWK:   validKey,
	})
	require.NoError(t, err)

	// Try an invalid token.
	_, err = Verify(ctx, &VerifyParams{
		Token: "this-is-not-a-token",
		JWK:   validKey,
	})
	require.Error(t, err)

	// Generate a token with an invalid issuer
	token, pubKey = clerktest.GenerateJWT(t, map[string]any{"iss": "https://whatever.com", "sub": "user_123", "exp": time.Now().Add(time.Hour).Unix()}, clerktest.WithKID(kid))
	// Cannot verify if token has invalid issuer
	validKey = &clerk.JSONWebKey{
		Key:       pubKey,
		KeyID:     kid,
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}
	_, err = Verify(ctx, &VerifyParams{
		Token: token,
		JWK:   validKey,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "issuer")
	// Satellite domains don't validate the issuer
	_, err = Verify(ctx, &VerifyParams{
		Token:       token,
		JWK:         validKey,
		IsSatellite: true,
	})
	require.NoError(t, err)
	// Issuer must match the proxy
	_, err = Verify(ctx, &VerifyParams{
		Token:    token,
		JWK:      validKey,
		ProxyURL: clerk.String("https://whatever.com"),
	})
	require.NoError(t, err)
	_, err = Verify(ctx, &VerifyParams{
		Token:    token,
		JWK:      validKey,
		ProxyURL: clerk.String("https://another.com/proxy"),
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "issuer")

	// Generate a token with the 'azp' claim.
	token, pubKey = clerktest.GenerateJWT(
		t,
		map[string]any{
			"iss": "https://clerk.com",
			"sub": "user_123",
			"exp": time.Now().Add(time.Hour).Unix(),
			"azp": "whatever.com",
		},
		clerktest.WithKID(kid),
	)
	// Cannot verify if 'azp' does not match
	validKey = &clerk.JSONWebKey{
		Key:       pubKey,
		KeyID:     kid,
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}
	_, err = Verify(ctx, &VerifyParams{
		Token: token,
		JWK:   validKey,
		AuthorizedPartyHandler: func(azp string) bool {
			return azp == "clerk.com"
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "authorized party")
}

func TestVerify_JWTHeaderType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"
	tokenClaims := map[string]any{
		"iss": "https://clerk.com",
		"exp": time.Now().Add(time.Hour).Unix(),
		"sub": "user_123",
	}
	validKey := func(pubKey any) *clerk.JSONWebKey {
		return &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		}
	}

	t.Run("default rejects wrong typ", func(t *testing.T) {
		t.Parallel()
		token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid), clerktest.WithType("at+jwt"))
		_, err := Verify(ctx, &VerifyParams{
			Token: token,
			JWK:   validKey(pubKey),
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "typ")
	})

	t.Run("default rejects missing typ", func(t *testing.T) {
		t.Parallel()
		token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid), clerktest.WithType(""))
		_, err := Verify(ctx, &VerifyParams{
			Token: token,
			JWK:   validKey(pubKey),
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "typ")
	})

	t.Run("ignore succeeds for wrong typ", func(t *testing.T) {
		t.Parallel()
		token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid), clerktest.WithType("at+jwt"))
		_, err := Verify(ctx, &VerifyParams{
			Token:               token,
			JWK:                 validKey(pubKey),
			IgnoreJWTHeaderType: true,
		})
		require.NoError(t, err)
	})

	t.Run("custom expected typ matches", func(t *testing.T) {
		t.Parallel()
		token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid), clerktest.WithType("at+jwt"))
		_, err := Verify(ctx, &VerifyParams{
			Token:                 token,
			JWK:                   validKey(pubKey),
			ExpectedJWTHeaderType: "at+jwt",
		})
		require.NoError(t, err)
	})

	t.Run("custom expected typ mismatch", func(t *testing.T) {
		t.Parallel()
		token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid), clerktest.WithType("at+jwt"))
		_, err := Verify(ctx, &VerifyParams{
			Token:                 token,
			JWK:                   validKey(pubKey),
			ExpectedJWTHeaderType: "JWT",
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "typ")
	})

	t.Run("ignore wins over custom expected", func(t *testing.T) {
		t.Parallel()
		token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid), clerktest.WithType("at+jwt"))
		_, err := Verify(ctx, &VerifyParams{
			Token:                 token,
			JWK:                   validKey(pubKey),
			ExpectedJWTHeaderType: "JWT",
			IgnoreJWTHeaderType:   true,
		})
		require.NoError(t, err)
	})
}

func TestVerify_PublicClaims(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	exp := time.Now().Add(10 * time.Hour).Unix()
	nbf := time.Now().Add(-10 * time.Hour).Unix()
	// Generate a JWT for the following custom claims.
	tokenClaims := map[string]any{
		"orgs": map[string]string{
			"org_123": "org:admin",
			"org_456": "org:member",
		},
		"org_id":          "org_123",
		"org_role":        "org:admin",
		"org_permissions": []string{"org:create"},
		"org_slug":        "acmeinc",
		"fva":             [2]int64{10, -1},
		"sid":             "sess_123",
		"sub":             "user_123",
		"iss":             "https://clerk.com",
		"nbf":             nbf,
		"exp":             exp,
	}
	token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	claims, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, claims.Version)
	require.Equal(t, "sess_123", claims.SessionID)
	require.Equal(t, "user_123", claims.Subject)
	require.Equal(t, "org_123", claims.ActiveOrganizationID)
	require.Equal(t, "acmeinc", claims.ActiveOrganizationSlug)
	require.Equal(t, "org:admin", claims.ActiveOrganizationRole)
	require.Equal(t, 1, len(claims.ActiveOrganizationPermissions))
	require.Equal(t, "org:create", claims.ActiveOrganizationPermissions[0])
	require.NotNil(t, claims.NotBefore)
	require.Equal(t, int64(10), claims.FactorVerificationAge[0])
	require.Equal(t, int64(-1), claims.FactorVerificationAge[1])
}

func TestVerify_PublicClaimsVersion2(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	exp := time.Now().Add(10 * time.Hour).Unix()
	nbf := time.Now().Add(-10 * time.Hour).Unix()
	// Generate a JWT for the following custom claims.
	tokenClaims := map[string]any{
		"v":   2,
		"fea": "o:repositories,o:projects,o:impersonation",
		"o": map[string]string{
			"id":  "org_123",
			"slg": "acmeinc",
			"rol": "admin",
			"per": "read,manage",
			"fpm": "1,2",
		},
		"fva": [2]int64{10, -1},
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
		"nbf": nbf,
		"exp": exp,
	}
	token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	claims, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "sess_123", claims.SessionID)
	require.Equal(t, "user_123", claims.Subject)
	require.Equal(t, "org_123", claims.ActiveOrganizationID)
	require.Equal(t, "acmeinc", claims.ActiveOrganizationSlug)
	require.Equal(t, "org:admin", claims.ActiveOrganizationRole)
	require.Equal(t, []string{"org:repositories:read", "org:projects:manage"}, claims.ActiveOrganizationPermissions)
	require.NotNil(t, claims.NotBefore)
	require.Equal(t, int64(10), claims.FactorVerificationAge[0])
	require.Equal(t, int64(-1), claims.FactorVerificationAge[1])
}

// TestVerify_NoFactorVerificationAge tests that a genuine Clerk-signed token
// which carries no 'fva' claim verifies successfully, but is reported as
// needing reverification instead of as freshly verified. JWT template tokens,
// OIDC ID tokens and machine tokens all omit the claim.
func TestVerify_NoFactorVerificationAge(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	tokenClaims := map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
		"nbf": time.Now().Add(-10 * time.Hour).Unix(),
		"exp": time.Now().Add(10 * time.Hour).Unix(),
	}
	token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	claims, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "sess_123", claims.SessionID)
	require.Equal(t, int64(-1), claims.FactorVerificationAge[0])
	require.Equal(t, int64(-1), claims.FactorVerificationAge[1])
	require.True(t, claims.NeedsReverification(clerk.SessionReverificationStrictMFA))
	require.True(t, claims.NeedsReverification(clerk.SessionReverificationStrict))
}

// TestVerify_TimeValues tests that Verify validates that the token's
// not before (nbf) and expiry (exp) claims are respected.
func TestVerify_TimeValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	// Generate a JWT that's expired.
	exp := time.Now().Add(-1 * time.Minute).Unix()
	tokenClaims := map[string]any{
		"iss": "https://clerk.com",
		"exp": exp,
	}
	token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	_, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "exp")

	// Generate a JWT that should be used after a date in the future.
	nbf := time.Now().Add(10 * time.Hour).Unix()
	tokenClaims = map[string]any{
		"iss": "https://clerk.com",
		"nbf": nbf,
	}
	token, pubKey = clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	_, err = Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "nbf")
}

type testCustomClaims struct {
	Domain      string `json:"domain"`
	Environment string `json:"environment"`
}

func TestVerify_CustomClaims(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"
	// Generate a JWT for the following custom claims.
	tokenClaims := map[string]any{
		"domain":      "clerk.com",
		"environment": "production",
		"sub":         "user_123",
		"iss":         "https://clerk.com",
		"exp":         time.Now().Add(time.Hour).Unix(),
	}
	token, pubKey := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))

	customClaimsConstructor := func(_ context.Context) any {
		return &testCustomClaims{}
	}
	claims, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
		CustomClaimsConstructor: customClaimsConstructor,
	})
	require.NoError(t, err)
	customClaims, ok := claims.Custom.(*testCustomClaims)
	require.True(t, ok)
	require.Equal(t, "user_123", claims.Subject)
	require.Equal(t, "clerk.com", customClaims.Domain)
	require.Equal(t, "production", customClaims.Environment)
}

// TestVerify_UsesTheJWKSClient tests that when verifying a JWT if
// you don't provide the JWK, the Verify method will make a request
// to GET /jwks to fetch the JWK set.
func TestVerify_UsesTheJWKSClient(t *testing.T) {
	t.Parallel()
	kid := "kid"
	totalJWKSRequests := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			require.Equal(t, "custom client was used", r.Header.Get("X-Clerk-Application"))
			// Count the number of requests to the JWKS endpoint
			totalJWKSRequests++
			_, err := fmt.Fprintf(w,
				`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
				kid)
			require.NoError(t, err)
			return
		}
	}))
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.HTTPClient = ts.Client()
	config.URL = &ts.URL
	config.CustomRequestHeaders = &clerk.CustomRequestHeaders{
		Application: "custom client was used",
	}
	jwksClient := jwks.NewClient(config)

	tokenClaims := map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	_, _ = Verify(context.Background(), &VerifyParams{
		Token:      token,
		JWKSClient: jwksClient,
	})
	// A request was made to fetch the JWKS
	require.Equal(t, 1, totalJWKSRequests)
}

// TestVerify_DefaultJWKSClient tests that when verifying a JWT if
// you don't provide the JWK and you dont' provide a jwks.Client,
// the Verify method will initialize a new jwks.Client with the
// default Backend and use it to fetch the JWK set.
func TestVerify_DefaultJWKSClient(t *testing.T) {
	kid := "kid"
	totalJWKSRequests := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			// Count the number of requests to the JWKS endpoint
			totalJWKSRequests++
			_, err := w.Write([]byte(
				fmt.Sprintf(
					`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
					kid,
				),
			))
			require.NoError(t, err)
			return
		}
	}))
	defer ts.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: ts.Client(),
		URL:        &ts.URL,
	}))

	tokenClaims := map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	_, _ = Verify(context.Background(), &VerifyParams{
		Token: token,
	})
	// A request was made to fetch the JWKS
	require.Equal(t, 1, totalJWKSRequests)
}

func TestVerify_SessionTokenJWKv2(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		Name                   string
		Claims                 map[string]any
		ExpectedOrgID          string
		ExpectedOrgRole        string
		ExpectedOrgPermissions []string
	}{
		{
			Name: "only feature claims",
			Claims: map[string]any{
				"fea": "u:impersonation,u:repositories",
			},
			ExpectedOrgRole:        "",
			ExpectedOrgPermissions: nil,
		},
		{
			Name: "only org claims",
			Claims: map[string]any{
				"fea": "",
				"o": map[string]any{
					"id":  "org_xxx",
					"slg": "foobar",
					"rol": "admin",
				},
			},
			ExpectedOrgRole:        "org:admin",
			ExpectedOrgPermissions: []string{},
		},
		{
			Name: "org claims with only features",
			Claims: map[string]any{
				"fea": "o:impersonation,o:repositories",
				"o": map[string]any{
					"id":  "org_xxx",
					"slg": "foobar",
					"rol": "admin",
				},
			},
			ExpectedOrgRole:        "org:admin",
			ExpectedOrgPermissions: []string{},
		},
		{
			Name: "org claims with features and permissions",
			Claims: map[string]any{
				"fea": "o:repositories,o:projects,o:webhooks,o:impersonation",
				"o": map[string]any{
					"id":  "org_xxx",
					"slg": "foobar",
					"rol": "admin",
					"per": "read,manage",
					"fpm": "1,2,3",
				},
			},
			ExpectedOrgRole: "org:admin",
			ExpectedOrgPermissions: []string{
				"org:repositories:read",
				"org:projects:manage",
				"org:webhooks:read",
				"org:webhooks:manage",
			},
		},
		{
			Name: "org claims with features and permissions and feature permission mappings",
			Claims: map[string]any{
				"fea": "o:repositories,o:projects,o:webhooks,o:impersonation",
				"o": map[string]any{
					"id":  "org_xxx",
					"slg": "foobar",
					"rol": "admin",
					"per": "read,create,update,delete,revoke",
					"fpm": "7,21",
				},
			},
			ExpectedOrgRole: "org:admin",
			ExpectedOrgPermissions: []string{
				"org:repositories:read",
				"org:repositories:create",
				"org:repositories:update",
				"org:projects:read",
				"org:projects:update",
				"org:projects:revoke",
			},
		},
	}
	for _, tc := range testCases {
		tc := tc
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			kid := "kid"

			claims := tc.Claims
			claims["iss"] = "https://clerk.com"
			claims["sub"] = "user_123"
			claims["exp"] = time.Now().Add(time.Hour).Unix()
			claims["v"] = 2
			token, pubKey := clerktest.GenerateJWT(t, claims, clerktest.WithKID(kid))

			verifiedClaims, err := Verify(ctx, &VerifyParams{
				Token: token,
				JWK: &clerk.JSONWebKey{
					Key:       pubKey,
					KeyID:     kid,
					Algorithm: string(jose.RS256),
					Use:       "sig",
				},
			})
			require.NoError(t, err)

			assert.Equal(t, tc.ExpectedOrgRole, verifiedClaims.ActiveOrganizationRole)
			assert.Equal(t, tc.ExpectedOrgPermissions, verifiedClaims.ActiveOrganizationPermissions)
		})
	}
}

func TestDecode_KeyID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	// Generate a JWT for the following custom claims.
	tokenClaims := map[string]any{
		"org_slug": "acmeinc",
		"sid":      "sess_123",
		"sub":      "user_123",
		"iss":      "https://clerk.com",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	claims, err := Decode(ctx, &DecodeParams{
		Token: token,
	})
	require.NoError(t, err)
	require.Equal(t, "sess_123", claims.Extra["sid"])
	require.Equal(t, "acmeinc", claims.Extra["org_slug"])
	require.Equal(t, "user_123", claims.Subject)
	require.Equal(t, "https://clerk.com", claims.Issuer)
	require.Equal(t, kid, claims.KeyID)
	require.Equal(t, SessionTokenCategory, claims.Category)
}

// TestDecode_IsUnsafe tests that Decode does not do any validations
// on the token, like checking if it's expired.
func TestDecode_IsUnsafe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	// Generate a JWT that's expired and should be used in the future.
	// What matters is that time values are invalid.
	exp := time.Now().Add(-1 * time.Minute).Unix()
	nbf := time.Now().Add(20 * time.Minute).Unix()
	tokenClaims := map[string]any{
		"iss": "https://clerk.com",
		"exp": exp,
		"nbf": nbf,
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	claims, err := Decode(ctx, &DecodeParams{
		Token: token,
	})
	require.NoError(t, err)
	require.Equal(t, "https://clerk.com", claims.Issuer)
}

func TestGetJSONWebKey_DefaultJWKSClient(t *testing.T) {
	kid := "kid"
	totalJWKSRequests := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			// Count the number of requests to the JWKS endpoint
			totalJWKSRequests++
			_, err := w.Write([]byte(
				fmt.Sprintf(
					`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
					kid,
				),
			))
			require.NoError(t, err)
			return
		}
	}))
	defer ts.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: ts.Client(),
		URL:        &ts.URL,
	}))

	_, _ = GetJSONWebKey(context.Background(), &GetJSONWebKeyParams{
		KeyID: kid,
	})
	// A request was made to fetch the JWKS
	require.Equal(t, 1, totalJWKSRequests)
}

func TestGetJSONWebKey_UsesTheJWKSClient(t *testing.T) {
	t.Parallel()
	kid := "kid"
	totalJWKSRequests := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			require.Equal(t, "custom client was used", r.Header.Get("X-Clerk-Application"))
			// Count the number of requests to the JWKS endpoint
			totalJWKSRequests++
			_, err := w.Write([]byte(
				fmt.Sprintf(
					`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
					kid,
				),
			))
			require.NoError(t, err)
			return
		}
	}))
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.HTTPClient = ts.Client()
	config.URL = &ts.URL
	config.CustomRequestHeaders = &clerk.CustomRequestHeaders{
		Application: "custom client was used",
	}
	jwksClient := jwks.NewClient(config)

	_, _ = GetJSONWebKey(context.Background(), &GetJSONWebKeyParams{
		KeyID:      kid,
		JWKSClient: jwksClient,
	})
	// A request was made to fetch the JWKS
	require.Equal(t, 1, totalJWKSRequests)
}

// permissionVocabulary returns an "o.per" claim value with n actions, named so
// that the action at bit index i is "p<i>".
func permissionVocabulary(n int) string {
	perms := make([]string, n)
	for i := range perms {
		perms[i] = fmt.Sprintf("p%02d", i)
	}
	return strings.Join(perms, ",")
}

// fpmMask renders an "o.fpm" mask with the given bit indexes set, the way a
// correct issuer would encode it: an unsigned decimal integer of arbitrary
// width.
func fpmMask(bits ...int) string {
	m := new(big.Int)
	for _, b := range bits {
		m.SetBit(m, b, 1)
	}
	return m.String()
}

// TestVerify_V2OrganizationPermissionsWideMasks covers permission masks wider
// than a signed 64-bit integer. A customer hit this with an action at bit index
// 72 (CORE-3701): index 63 lands on the sign bit and index 64+ overflows
// entirely when the mask is held in a signed int.
func TestVerify_V2OrganizationPermissionsWideMasks(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		Name        string
		Permissions string
		Mask        string
		Expected    []string
	}{
		{
			Name:        "action at bit index 62",
			Permissions: permissionVocabulary(80),
			Mask:        fpmMask(0, 62),
			Expected:    []string{"org:repositories:p00", "org:repositories:p62"},
		},
		{
			// 2^63 + 1. A signed-int encoder emits this as a negative number.
			Name:        "action at bit index 63, the sign bit",
			Permissions: permissionVocabulary(80),
			Mask:        fpmMask(0, 63),
			Expected:    []string{"org:repositories:p00", "org:repositories:p63"},
		},
		{
			Name:        "action at bit index 64, past a 64-bit integer",
			Permissions: permissionVocabulary(80),
			Mask:        fpmMask(0, 64),
			Expected:    []string{"org:repositories:p00", "org:repositories:p64"},
		},
		{
			Name:        "action at bit index 72, as reported by the customer",
			Permissions: permissionVocabulary(80),
			Mask:        fpmMask(0, 72),
			Expected:    []string{"org:repositories:p00", "org:repositories:p72"},
		},
		{
			// A negative mask can only come from an issuer that overflowed a
			// signed integer. Decoding its magnitude would grant permissions
			// that were never assigned, so grant nothing at all.
			Name:        "negative mask grants nothing",
			Permissions: permissionVocabulary(80),
			Mask:        "-9223372036854775807",
			Expected:    []string{},
		},
		{
			Name:        "mask wider than the permission vocabulary grants nothing",
			Permissions: permissionVocabulary(8),
			Mask:        fpmMask(0, 72),
			Expected:    []string{},
		},
		{
			Name:        "mask that is not a decimal integer grants nothing",
			Permissions: permissionVocabulary(80),
			Mask:        "0x1f",
			Expected:    []string{},
		},
	}
	for _, tc := range testCases {
		tc := tc
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			kid := "kid"

			claims := map[string]any{
				"iss": "https://clerk.com",
				"sub": "user_123",
				"exp": time.Now().Add(time.Hour).Unix(),
				"v":   2,
				"fea": "o:repositories",
				"o": map[string]any{
					"id":  "org_xxx",
					"slg": "foobar",
					"rol": "admin",
					"per": tc.Permissions,
					"fpm": tc.Mask,
				},
			}
			token, pubKey := clerktest.GenerateJWT(t, claims, clerktest.WithKID(kid))

			verifiedClaims, err := Verify(ctx, &VerifyParams{
				Token: token,
				JWK: &clerk.JSONWebKey{
					Key:       pubKey,
					KeyID:     kid,
					Algorithm: string(jose.RS256),
					Use:       "sig",
				},
			})
			require.NoError(t, err)
			assert.Equal(t, tc.Expected, verifiedClaims.ActiveOrganizationPermissions)
		})
	}
}

// TestVerify_V2OrganizationPermissionsSharedActionKey pins that two features
// reusing the same action key are decoded independently. The action vocabulary
// in "o.per" is shared across features by design: each feature carries its own
// mask over that shared vocabulary.
func TestVerify_V2OrganizationPermissionsSharedActionKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kid := "kid"

	claims := map[string]any{
		"iss": "https://clerk.com",
		"sub": "user_123",
		"exp": time.Now().Add(time.Hour).Unix(),
		"v":   2,
		"fea": "o:leads,o:whatsapp",
		"o": map[string]any{
			"id":  "org_xxx",
			"slg": "foobar",
			"rol": "admin",
			// Both features define a "view_history" action; only leads grants it.
			"per": "chat_read,view_history",
			"fpm": "2,1",
		},
	}
	token, pubKey := clerktest.GenerateJWT(t, claims, clerktest.WithKID(kid))

	verifiedClaims, err := Verify(ctx, &VerifyParams{
		Token: token,
		JWK: &clerk.JSONWebKey{
			Key:       pubKey,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{
		"org:leads:view_history",
		"org:whatsapp:chat_read",
	}, verifiedClaims.ActiveOrganizationPermissions)
}

// GHSA-mgcc-cww5-fp2q: a private RSA jwk in the header must be rejected
// before go-jose validates it, which takes cubic time in the key size.
func TestDecodeAndVerify_RejectPrivateHeaderJWK(t *testing.T) {
	t.Parallel()
	b64 := base64.RawURLEncoding.EncodeToString
	p := new(big.Int).Lsh(big.NewInt(1), 16383)
	p.SetBit(p, 0, 1)
	jwk := map[string]string{
		"kty": "RSA",
		"n":   b64(new(big.Int).Lsh(big.NewInt(1), 2048).Bytes()),
		"e":   "AQAB",
		"d":   "Aw",
		"p":   b64(p.Bytes()),
		"q":   "Aw",
	}
	header, err := json.Marshal(map[string]any{"alg": "RS256", "jwk": jwk})
	require.NoError(t, err)
	token := b64(header) + ".e30.eA"

	ctx := context.Background()
	_, err = Decode(ctx, &DecodeParams{Token: token})
	require.ErrorContains(t, err, "JWK contains private parameters")

	_, err = Verify(ctx, &VerifyParams{Token: token, JWK: &clerk.JSONWebKey{}})
	require.ErrorContains(t, err, "JWK contains private parameters")
}

func TestVerify_SignatureAlgorithms(t *testing.T) {
	t.Parallel()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	edPub, edKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	hmacKey := []byte("0123456789abcdef0123456789abcdef")

	for _, tc := range []struct {
		alg       jose.SignatureAlgorithm
		priv, pub any
	}{
		{jose.RS256, rsaKey, rsaKey.Public()},
		{jose.PS256, rsaKey, rsaKey.Public()},
		{jose.ES256, ecKey, ecKey.Public()},
		{jose.EdDSA, edKey, edPub},
		{jose.HS256, hmacKey, hmacKey},
	} {
		t.Run(string(tc.alg), func(t *testing.T) {
			t.Parallel()
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: tc.alg, Key: tc.priv}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("cat", SessionTokenCategory))
			require.NoError(t, err)
			token, err := josejwt.Signed(signer).Claims(map[string]any{
				"iss": "https://clerk.example.com",
				"sub": "user_123",
				"exp": time.Now().Add(time.Hour).Unix(),
			}).Serialize()
			require.NoError(t, err)

			claims, err := Verify(context.Background(), &VerifyParams{
				Token: token,
				JWK:   &clerk.JSONWebKey{Key: tc.pub, Algorithm: string(tc.alg)},
			})
			require.NoError(t, err)
			require.Equal(t, "user_123", claims.Subject)
		})
	}
}

func TestVerify_CallerSuppliedKeySet(t *testing.T) {
	t.Parallel()
	const kid = "signing-key"
	token, publicKey := clerktest.GenerateJWT(t, map[string]any{
		"iss": "https://clerk.example.com",
		"exp": time.Now().Add(time.Hour).Unix(),
		"sub": "user_123",
	}, clerktest.WithKID(kid))
	otherKey, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	set := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
		{Key: otherKey, KeyID: "other-key"},
		{Key: publicKey, KeyID: kid},
		{Key: otherKey, KeyID: kid},
	}}
	for _, tc := range []struct {
		name    string
		key     any
		wantErr error
	}{
		{name: "value", key: set},
		{name: "pointer", key: &set},
		{name: "unknown kid", key: jose.JSONWebKeySet{Keys: set.Keys[:1]}, wantErr: jose.ErrJWKSKidNotFound},
		{name: "nil pointer", key: (*jose.JSONWebKeySet)(nil), wantErr: jose.ErrJWKSKidNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims, err := Verify(context.Background(), &VerifyParams{
				Token: token,
				JWK:   &clerk.JSONWebKey{Key: tc.key, Algorithm: string(jose.RS256)},
			})
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "user_123", claims.Subject)
		})
	}
}

// An instance can publish multiple signing keys at once, such as an RSA
// key under the instance ID and a P-256 key under "ins_<id>:<key id>".
func TestVerify_ES256_JWKSWithRSAAndECKeys(t *testing.T) {
	t.Parallel()
	const rsaKID, ecKID = "ins_abc", "ins_abc:ik_xyz"
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	jwksBody := clerktest.ConvertKeysToJWKS(t, map[string]crypto.PublicKey{
		rsaKID: rsaKey.Public(),
		ecKID:  ecKey.Public(),
	})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write(jwksBody)
		require.NoError(t, err)
	}))
	t.Cleanup(ts.Close)
	jwksClient := jwks.NewClient(&clerk.ClientConfig{BackendConfig: clerk.BackendConfig{
		HTTPClient: ts.Client(),
		URL:        &ts.URL,
	}})
	claims := map[string]any{
		"iss": "https://clerk.example.com",
		"sub": "user_123",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	hs256Token := func(kid string) string {
		signer, err := jose.NewSigner(
			jose.SigningKey{Algorithm: jose.HS256, Key: []byte("0123456789abcdef0123456789abcdef")},
			(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid).WithHeader("cat", SessionTokenCategory),
		)
		require.NoError(t, err)
		token, err := josejwt.Signed(signer).Claims(claims).Serialize()
		require.NoError(t, err)
		return token
	}

	for _, tc := range []struct {
		name    string
		token   string
		wantErr string
	}{
		{
			name:  "RS256 token verifies against the RSA key",
			token: signJWT(t, rsaKey, claims, rsaKID),
		},
		{
			name:  "ES256 token verifies against the EC key with a composite kid",
			token: signJWT(t, ecKey, claims, ecKID),
		},
		{
			name:    "ES256 token naming the RSA key is rejected",
			token:   signJWT(t, ecKey, claims, rsaKID),
			wantErr: "invalid signing algorithm",
		},
		{
			name:    "RS256 token naming the EC key is rejected",
			token:   signJWT(t, rsaKey, claims, ecKID),
			wantErr: "invalid signing algorithm",
		},
		{
			name:    "HS256 token naming the RSA key is rejected",
			token:   hs256Token(rsaKID),
			wantErr: "invalid signing algorithm",
		},
		{
			name:    "HS256 token naming the EC key is rejected",
			token:   hs256Token(ecKID),
			wantErr: "invalid signing algorithm",
		},
		{
			name:    "unknown kid is rejected without listing the known kids",
			token:   signJWT(t, ecKey, claims, "ins_abc:ik_unknown"),
			wantErr: "missing json web key",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Verify(context.Background(), &VerifyParams{
				Token:      tc.token,
				JWKSClient: jwksClient,
			})
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.NotContains(t, err.Error(), rsaKID)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "user_123", got.Subject)
		})
	}
}

func TestVerify_AlgNoneIsRejected(t *testing.T) {
	t.Parallel()
	b64 := base64.RawURLEncoding.EncodeToString
	token := b64([]byte(`{"alg":"none","typ":"JWT","kid":"ins_abc"}`)) + "." +
		b64([]byte(`{"iss":"https://clerk.example.com","sub":"user_123"}`)) + "."
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	_, err = Verify(context.Background(), &VerifyParams{
		Token: token,
		JWK:   &clerk.JSONWebKey{Key: ecKey.Public(), Algorithm: string(jose.ES256)},
	})
	require.Error(t, err)
}

// Reject a JWK whose algorithm does not match its key type (for example,
// a hand-built or tampered JWK), while wrapping the go-jose sentinel
// error so callers can match it with errors.Is.
func TestVerify_KeyIncompatibleWithJWKAlgorithmIsRejected(t *testing.T) {
	t.Parallel()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	hmacKey := []byte("0123456789abcdef0123456789abcdef")

	for _, tc := range []struct {
		name    string
		alg     jose.SignatureAlgorithm
		signKey any
		jwkKey  any
		wantErr error
	}{
		{"ES256 JWK holding an RSA key", jose.ES256, ecKey, rsaKey.Public(), jose.ErrCryptoFailure},
		{"RS256 JWK holding an EC key", jose.RS256, rsaKey, ecKey.Public(), jose.ErrCryptoFailure},
		{"ES256 JWK holding a P-384 key", jose.ES256, ecKey, p384Key.Public(), jose.ErrCryptoFailure},
		{"HS256 JWK holding an RSA key", jose.HS256, hmacKey, rsaKey.Public(), jose.ErrCryptoFailure},
		{"RS256 JWK holding an HMAC secret", jose.RS256, rsaKey, hmacKey, jose.ErrCryptoFailure},
		{"RS256 JWK holding an RSA private key", jose.RS256, rsaKey, rsaKey, jose.ErrUnsupportedKeyType},
		{"ES256 JWK holding no key", jose.ES256, ecKey, nil, jose.ErrUnsupportedKeyType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: tc.alg, Key: tc.signKey}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("cat", SessionTokenCategory))
			require.NoError(t, err)
			token, err := josejwt.Signed(signer).Claims(map[string]any{
				"iss": "https://clerk.example.com",
				"sub": "user_123",
			}).Serialize()
			require.NoError(t, err)

			_, err = Verify(context.Background(), &VerifyParams{
				Token: token,
				JWK:   &clerk.JSONWebKey{Key: tc.jwkKey, Algorithm: string(tc.alg)},
			})
			require.ErrorContains(t, err, "json web key cannot verify signing algorithm")
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

// Nil or empty keys of accepted types pass checkKeyFitsAlgorithm and
// must return an error from go-jose instead of panicking.
func TestVerify_NilKeysAreRejected(t *testing.T) {
	t.Parallel()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		alg     jose.SignatureAlgorithm
		signKey any
		jwkKey  any
	}{
		{"nil RSA key", jose.RS256, rsaKey, (*rsa.PublicKey)(nil)},
		{"nil ECDSA key", jose.ES256, ecKey, (*ecdsa.PublicKey)(nil)},
		{"nil go-jose JWK", jose.RS256, rsaKey, (*jose.JSONWebKey)(nil)},
		{"empty Ed25519 key", jose.EdDSA, edKey, ed25519.PublicKey{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: tc.alg, Key: tc.signKey}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("cat", SessionTokenCategory))
			require.NoError(t, err)
			token, err := josejwt.Signed(signer).Claims(map[string]any{
				"iss": "https://clerk.example.com",
				"sub": "user_123",
			}).Serialize()
			require.NoError(t, err)

			require.NotPanics(t, func() {
				_, err = Verify(context.Background(), &VerifyParams{
					Token: token,
					JWK:   &clerk.JSONWebKey{Key: tc.jwkKey, Algorithm: string(tc.alg)},
				})
			})
			require.Error(t, err)
		})
	}
}

func TestVerify_ES256_PEMKey(t *testing.T) {
	t.Parallel()
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKIXPublicKey(ecKey.Public())
	require.NoError(t, err)
	jwk, err := clerk.JSONWebKeyFromPEM(string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})))
	require.NoError(t, err)
	claims := map[string]any{
		"iss": "https://clerk.example.com",
		"sub": "user_123",
		"exp": time.Now().Add(time.Hour).Unix(),
	}

	got, err := Verify(context.Background(), &VerifyParams{
		Token: signJWT(t, ecKey, claims, "ins_abc:ik_xyz"),
		JWK:   jwk,
	})
	require.NoError(t, err)
	require.Equal(t, "user_123", got.Subject)

	_, err = Verify(context.Background(), &VerifyParams{
		Token: signJWT(t, rsaKey, claims, "ins_abc"),
		JWK:   jwk,
	})
	require.ErrorContains(t, err, "invalid signing algorithm")
}

// signJWT signs claims using RS256 for an RSA key or ES256 for a P-256
// key, and sets the kid header.
func signJWT(t *testing.T, key crypto.Signer, claims any, kid string) string {
	t.Helper()
	var keyOpt clerktest.GenerateJWTOption
	switch k := key.(type) {
	case *rsa.PrivateKey:
		keyOpt = clerktest.WithRSAPrivateKey(k)
	case *ecdsa.PrivateKey:
		keyOpt = clerktest.WithECDSAPrivateKey(k)
	default:
		require.Failf(t, "unsupported key type", "%T", key)
	}
	token, _ := clerktest.GenerateJWT(t, claims, clerktest.WithKID(kid), keyOpt)
	return token
}

// A JWKS entry claiming "alg":"ES256" with a P-384 key must be rejected
// when verifying an ES256 token.
func TestVerify_JWKSKeyOnWrongCurveIsRejected(t *testing.T) {
	t.Parallel()
	const kid = "ins_abc:ik_xyz"
	p256Key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	jwksBody, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
		Key:       p384Key.Public(),
		KeyID:     kid,
		Algorithm: string(jose.ES256),
		Use:       "sig",
	}}})
	require.NoError(t, err)
	require.Contains(t, string(jwksBody), `"crv":"P-384"`)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write(jwksBody)
		require.NoError(t, err)
	}))
	t.Cleanup(ts.Close)
	jwksClient := jwks.NewClient(&clerk.ClientConfig{BackendConfig: clerk.BackendConfig{
		HTTPClient: ts.Client(),
		URL:        &ts.URL,
	}})

	_, err = Verify(context.Background(), &VerifyParams{
		Token: signJWT(t, p256Key, map[string]any{
			"iss": "https://clerk.example.com",
			"sub": "user_123",
			"exp": time.Now().Add(time.Hour).Unix(),
		}, kid),
		JWKSClient: jwksClient,
	})
	require.ErrorContains(t, err, "json web key cannot verify signing algorithm ES256")
}

func TestVerify_TokenCategory(t *testing.T) {
	t.Parallel()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	for _, tc := range []struct {
		name    string
		cat     any
		wantErr bool
	}{
		{name: "session token", cat: SessionTokenCategory},
		{name: "JWT template", cat: "cl_B7d4PD222AAA"},
		{name: "no category", wantErr: true},
		{name: "M2M token", cat: "cl_B7d4PD333AAA", wantErr: true},
		{name: "OIDC ID token", cat: "cl_B7d4PD444AAA", wantErr: true},
		{name: "number category", cat: 111, wantErr: true},
		{name: "array category", cat: []string{SessionTokenCategory}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts := (&jose.SignerOptions{}).WithType("JWT")
			if tc.cat != nil {
				opts.WithHeader("cat", tc.cat)
			}
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, opts)
			require.NoError(t, err)
			token, err := josejwt.Signed(signer).Claims(map[string]any{
				"iss": "https://clerk.example.com",
				"sub": "user_123",
				"exp": time.Now().Add(time.Hour).Unix(),
			}).Serialize()
			require.NoError(t, err)

			claims, err := Verify(context.Background(), &VerifyParams{
				Token: token,
				JWK:   &clerk.JSONWebKey{Key: key.Public(), Algorithm: string(jose.RS256)},
			})
			if tc.wantErr {
				require.ErrorContains(t, err, "invalid token category")
				return
			}
			require.NoError(t, err)
			require.Equal(t, "user_123", claims.Subject)
		})
	}
}

func TestVerify_OAuthAccessTokens(t *testing.T) {
	t.Parallel()
	claims := map[string]any{
		"iss": "https://clerk.example.com",
		"sub": "user_123",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	const m2m, oidc = "cl_B7d4PD333AAA", "cl_B7d4PD444AAA"
	for _, tc := range []struct {
		typ     string
		cat     string
		params  VerifyParams
		wantErr string
	}{
		{"at+jwt", "", VerifyParams{ExpectedJWTHeaderType: "at+jwt"}, ""},
		{"application/at+jwt", "", VerifyParams{ExpectedJWTHeaderType: "application/at+jwt"}, ""},
		{"at+jwt", SessionTokenCategory, VerifyParams{ExpectedJWTHeaderType: "at+jwt"}, ""},
		{"at+jwt", "", VerifyParams{IgnoreJWTHeaderType: true}, "set ExpectedJWTHeaderType"},
		{"at+jwt", "", VerifyParams{ExpectedJWTHeaderType: "at+jwt", IgnoreJWTHeaderType: true}, "set ExpectedJWTHeaderType"},
		{"at+jwt", m2m, VerifyParams{ExpectedJWTHeaderType: "at+jwt"}, "invalid token category"},
		{"at+jwt", oidc, VerifyParams{ExpectedJWTHeaderType: "at+jwt"}, "invalid token category"},
		{"at+jwt", m2m, VerifyParams{IgnoreJWTHeaderType: true}, "invalid token category"},
		{"JWT", "", VerifyParams{}, "invalid token category"},
		{"JWT+custom", "", VerifyParams{ExpectedJWTHeaderType: "JWT+custom"}, "invalid token category"},
		{"JWT+custom", "", VerifyParams{IgnoreJWTHeaderType: true}, "invalid token category"},
	} {
		token, pubKey := clerktest.GenerateJWT(t, claims, clerktest.WithType(tc.typ), clerktest.WithCategory(tc.cat))
		params := tc.params
		params.Token = token
		params.JWK = &clerk.JSONWebKey{Key: pubKey, Algorithm: string(jose.RS256)}
		_, err := Verify(context.Background(), &params)
		if tc.wantErr == "" {
			require.NoError(t, err, tc.typ+" "+tc.cat)
		} else {
			require.ErrorContains(t, err, tc.wantErr, tc.typ+" "+tc.cat)
		}
	}
}

func TestVerify_RequiresSubAndExp(t *testing.T) {
	t.Parallel()
	exp := time.Now().Add(time.Hour).Unix()
	for _, tc := range []struct {
		name   string
		claims map[string]any
	}{
		{"handshake", map[string]any{"handshake": []string{"__session=x; Path=/"}}},
		{"no sub", map[string]any{"iss": "https://clerk.example.com", "exp": exp}},
		{"no exp", map[string]any{"iss": "https://clerk.example.com", "sub": "user_123"}},
	} {
		token, pubKey := clerktest.GenerateJWT(t, tc.claims, clerktest.WithType("JWT"))
		for _, satellite := range []bool{false, true} {
			_, err := Verify(context.Background(), &VerifyParams{
				Token:       token,
				JWK:         &clerk.JSONWebKey{Key: pubKey, Algorithm: string(jose.RS256)},
				IsSatellite: satellite,
			})
			require.Error(t, err, tc.name)
		}
	}
}
