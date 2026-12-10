package http

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/clerktest"
	"github.com/clerk/clerk-sdk-go/v3/jwks"
	"github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/require"
)

func TestWithHeaderAuthorization_InvalidAuthorization(t *testing.T) {
	kid := "kid-" + t.Name()
	// Mock the Clerk API server. We expect requests to GET /jwks.
	clerkAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			_, err := fmt.Fprintf(w,
				`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
				kid)
			require.NoError(t, err)
			return
		}
	}))
	defer clerkAPI.Close()

	// Mock the clerk backend
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: clerkAPI.Client(),
		URL:        &clerkAPI.URL,
	}))

	// This is the user's server, guarded by Clerk's middleware.
	ts := httptest.NewServer(WithHeaderAuthorization()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := clerk.SessionClaimsFromContext(r.Context())
		require.False(t, ok)
		_, err := w.Write([]byte("{}"))
		require.NoError(t, err)
	})))
	defer ts.Close()

	// Request without Authorization header
	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	res, err := ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)

	// Request with invalid Authorization header
	req.Header.Add("authorization", "Bearer whatever")
	res, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)

	// Request with unverifiable Bearer token
	tokenClaims := map[string]any{
		"sid": "sess_123",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	req, err = http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	require.NoError(t, err)
	res, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestWithHeaderAuthorization_JWTHeaderType(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	kid := "kid-" + t.Name()
	jwksBody := clerktest.ConvertToJWKS(t, priv.Public(), kid)

	// Mock the Clerk API server. We expect requests to GET /jwks.
	clerkAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			_, err := w.Write(jwksBody)
			require.NoError(t, err)
			return
		}
	}))
	defer clerkAPI.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: clerkAPI.Client(),
		URL:        &clerkAPI.URL,
	}))

	tokenClaims := map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
		"exp": time.Now().Add(time.Hour).Unix(),
	}

	t.Run("default accepts typ JWT", func(t *testing.T) {
		ts := httptest.NewServer(WithHeaderAuthorization()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			require.True(t, ok)
			require.Equal(t, "user_123", claims.Subject)
			_, err := w.Write([]byte("{}"))
			require.NoError(t, err)
		})))
		defer ts.Close()

		// Generate a valid JWT with the default typ "JWT"
		tokenGood, _ := clerktest.GenerateJWT(t, tokenClaims,
			clerktest.WithType("JWT"), clerktest.WithRSAPrivateKey(priv), clerktest.WithKID(kid))
		req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+tokenGood)
		res, err := ts.Client().Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.StatusCode)
	})

	t.Run("default rejects wrong typ", func(t *testing.T) {
		ts := httptest.NewServer(WithHeaderAuthorization()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("{}"))
			require.NoError(t, err)
		})))
		defer ts.Close()

		// Generate a valid JWT with the wrong typ "at+jwt"
		tokenWrongTyp, _ := clerktest.GenerateJWT(t, tokenClaims,
			clerktest.WithType("at+jwt"), clerktest.WithRSAPrivateKey(priv), clerktest.WithKID(kid))
		req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+tokenWrongTyp)
		res, err := ts.Client().Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusUnauthorized, res.StatusCode)
	})

	t.Run("ignore succeeds for wrong typ", func(t *testing.T) {
		// Setup middleware to ignore the typ header
		ts := httptest.NewServer(WithHeaderAuthorization(IgnoreJWTHeaderType())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			require.True(t, ok)
			require.Equal(t, "user_123", claims.Subject)
			_, err := w.Write([]byte("{}"))
			require.NoError(t, err)
		})))
		defer ts.Close()

		// Generate a valid JWT with the wrong typ "at+jwt"
		tokenWrongTyp, _ := clerktest.GenerateJWT(t, tokenClaims,
			clerktest.WithType("at+jwt"), clerktest.WithRSAPrivateKey(priv), clerktest.WithKID(kid))
		req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+tokenWrongTyp)
		res, err := ts.Client().Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.StatusCode)
	})

	t.Run("custom expected typ matches", func(t *testing.T) {
		// Setup middleware to expect custom type "custom+abc"
		customType := "custom+abc"
		ts := httptest.NewServer(WithHeaderAuthorization(ExpectedJWTHeaderType(customType))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			require.True(t, ok)
			require.Equal(t, "user_123", claims.Subject)
			_, err := w.Write([]byte("{}"))
			require.NoError(t, err)
		})))
		defer ts.Close()

		// Generate a valid JWT with the typ "custom+abc"
		tokenAtJWT, _ := clerktest.GenerateJWT(t, tokenClaims,
			clerktest.WithType(customType), clerktest.WithRSAPrivateKey(priv), clerktest.WithKID(kid))
		req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+tokenAtJWT)
		res, err := ts.Client().Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.StatusCode)
	})
}

func TestRequireHeaderAuthorization_InvalidAuthorization(t *testing.T) {
	ts := httptest.NewServer(RequireHeaderAuthorization()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("{}"))
		require.NoError(t, err)
	})))
	defer ts.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: ts.Client(),
		URL:        &ts.URL,
	}))

	// Request without Authorization header
	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	res, err := ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, res.StatusCode)

	// Request with invalid Authorization header
	req.Header.Add("authorization", "Bearer whatever")
	res, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestWithHeaderAuthorization_Caching(t *testing.T) {
	kid := "kid-" + t.Name()
	clock := clerktest.NewClockAt(time.Now().UTC())

	// Mock the Clerk API server. We expect requests to GET /jwks.
	totalJWKSRequests := 0
	clerkAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			// Count the number of requests to the JWKS endpoint
			totalJWKSRequests++
			_, err := fmt.Fprintf(w,
				`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
				kid)
			require.NoError(t, err)
			return
		}
	}))
	defer clerkAPI.Close()

	// Mock the clerk backend
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: clerkAPI.Client(),
		URL:        &clerkAPI.URL,
	}))

	// This is the user's server, guarded by Clerk's http middleware.
	ts := httptest.NewServer(WithHeaderAuthorization(Clock(clock))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("{}"))
		require.NoError(t, err)
	})))
	defer ts.Close()

	// Generate a token with the claims below.
	tokenClaims := map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	// The first request needs to fetch the JSON web key set, because
	// the cache is empty.
	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	require.NoError(t, err)
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 1, totalJWKSRequests)

	// The next request will use the cached value
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 1, totalJWKSRequests)

	// If we move past the cache's expiry date, the JWKS will be fetched again.
	clock.Advance(2 * time.Hour)
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 2, totalJWKSRequests)

	// The next time the JWKS will be cached again.
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 2, totalJWKSRequests)
}

// Regression test: cache entries must expire at a fixed TTL from their
// original fetch time, not on a sliding window that resets on every
// cache hit. Otherwise a revoked key could remain trusted indefinitely
// on a server that receives at least one request per TTL window.
func TestWithHeaderAuthorization_CacheFixedTTL(t *testing.T) {
	kid := "kid-" + t.Name()
	clock := clerktest.NewClockAt(time.Now().UTC())

	totalJWKSRequests := 0
	clerkAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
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
	defer clerkAPI.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: clerkAPI.Client(),
		URL:        &clerkAPI.URL,
	}))

	ts := httptest.NewServer(WithHeaderAuthorization(Clock(clock))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("{}"))
		require.NoError(t, err)
	})))
	defer ts.Close()

	tokenClaims := map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	require.NoError(t, err)

	// Initial fetch populates the cache at t=0. Expiry is t=60min.
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 1, totalJWKSRequests)

	// At t=30min, cache is still valid and must be used without refetching.
	// Critically, this hit must NOT extend the expiry (no sliding window).
	clock.Advance(30 * time.Minute)
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 1, totalJWKSRequests)

	// At t=65min, the original TTL has elapsed. If the previous cache hit
	// had extended the expiry to t=90min (sliding window), this request
	// would still use the stale cache and totalJWKSRequests would be 1.
	// With a fixed TTL, the cache is expired and the JWKS is refetched.
	clock.Advance(35 * time.Minute)
	_, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, 2, totalJWKSRequests)
}

// Regression test for SDK-149: the package-level JWK cache was keyed on the
// bare kid, so a key fetched for one Clerk instance was served to any other
// instance in the same process. A token minted by tenant B then authenticated
// against tenant A. Cache entries must be scoped to the instance they were
// fetched for.
func TestWithHeaderAuthorization_CacheIsScopedPerInstance(t *testing.T) {
	newTenant := func(name string) (*jwks.Client, string, *int) {
		kid := "kid-" + name
		claims := map[string]any{
			"sid": "sess_" + name,
			"sub": "user_" + name,
			"iss": "https://clerk.com",
			"exp": time.Now().Add(time.Hour).Unix(),
		}
		token, pubKey := clerktest.GenerateJWT(t, claims, clerktest.WithKID(kid))
		jwksBody := clerktest.ConvertToJWKS(t, pubKey, kid)

		requests := 0
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
				requests++
				_, err := w.Write(jwksBody)
				require.NoError(t, err)
			}
		}))
		t.Cleanup(api.Close)

		client := &jwks.Client{Backend: clerk.NewBackend(&clerk.BackendConfig{
			HTTPClient: api.Client(),
			URL:        &api.URL,
			Key:        clerk.String("sk_test_" + name),
		})}
		return client, token, &requests
	}

	clientA, _, requestsA := newTenant("tenantA")
	clientB, tokenB, requestsB := newTenant("tenantB")

	// Each tenant's endpoint is guarded by middleware bound to its own instance.
	serverFor := func(client *jwks.Client) *httptest.Server {
		ts := httptest.NewServer(WithHeaderAuthorization(JWKSClient(client))(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				claims, _ := clerk.SessionClaimsFromContext(r.Context())
				_, err := fmt.Fprintf(w, `{"sub":%q}`, claims.Subject)
				require.NoError(t, err)
			})))
		t.Cleanup(ts.Close)
		return ts
	}
	serverA, serverB := serverFor(clientA), serverFor(clientB)

	get := func(ts *httptest.Server, token string) *http.Response {
		req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := ts.Client().Do(req)
		require.NoError(t, err)
		t.Cleanup(func() { _ = res.Body.Close() })
		return res
	}

	// Legitimate tenant-B request warms the cache with tenant B's key.
	res := get(serverB, tokenB)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, 1, *requestsB)

	// The same token presented to tenant A must be rejected. Tenant A's
	// JWKS is fetched under tenant A's credentials and has no such kid.
	res = get(serverA, tokenB)
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
	require.Equal(t, 1, *requestsA, "tenant A must fetch its own JWKS instead of reusing tenant B's cached key")

	// Tenant B's own cache entry survives: still served from cache.
	res = get(serverB, tokenB)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, 1, *requestsB)
}

// unscopedBackend deliberately does not implement clerk.CacheScoper.
type unscopedBackend struct{ backend clerk.Backend }

func (b unscopedBackend) Call(ctx context.Context, req *clerk.APIRequest, reader clerk.ResponseReader) error {
	return b.backend.Call(ctx, req, reader)
}

// A custom Backend cannot tell us which instance it authenticates as, so its
// keys are not cached at all rather than risking reuse across instances.
func TestWithHeaderAuthorization_UnscopedBackendIsNotCached(t *testing.T) {
	kid := "kid-" + t.Name()
	token, pubKey := clerktest.GenerateJWT(t, map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
		"exp": time.Now().Add(time.Hour).Unix(),
	}, clerktest.WithKID(kid))
	jwksBody := clerktest.ConvertToJWKS(t, pubKey, kid)

	requests := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			requests++
			_, err := w.Write(jwksBody)
			require.NoError(t, err)
		}
	}))
	defer api.Close()

	backend := clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: api.Client(),
		URL:        &api.URL,
		Key:        clerk.String("sk_test_unscoped"),
	})
	client := &jwks.Client{Backend: unscopedBackend{backend}}

	ts := httptest.NewServer(WithHeaderAuthorization(JWKSClient(client))(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("{}"))
			require.NoError(t, err)
		})))
	defer ts.Close()

	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)

	for i := 1; i <= 2; i++ {
		res, err := ts.Client().Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.StatusCode)
		require.Equal(t, i, requests, "an unscopable Backend must not be cached")
	}
}

func TestWithHeaderAuthorization_CustomFailureHandler(t *testing.T) {
	kid := "kid-" + t.Name()
	// Mock the Clerk API server. We expect requests to GET /jwks.
	clerkAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			_, err := fmt.Fprintf(w,
				`{"keys":[{"use":"sig","kty":"RSA","kid":"%s","alg":"RS256","n":"ypsS9Iq26F71B3lPjT_IMtglDXo8Dko9h5UBmrvkWo6pdH_4zmMjeghozaHY1aQf1dHUBLsov_XvG_t-1yf7tFfO_ImC1JqSQwdSjrXZp3oMNFHwdwAknvtlBg3sBxJ8nM1WaCWaTlb2JhEmczIji15UG6V0M2cAp2VK_brcylQROaJLC2zVa4usGi4AHzAHaRUTv6XB9bGYMvkM-ZniuXgp9dPurisIIWg25DGrTaH-kg8LPaqGwa54eLEnvfAe0ZH_MvA4_bn_u_iDkQ9ZI_CD1vwf0EDnzLgd9ZG1khGsqmXY_4WiLRGsPqZe90HzaBJma9sAxXB4qj_aNnwD5w","e":"AQAB"}]}`,
				kid)
			require.NoError(t, err)
			return
		}
	}))
	defer clerkAPI.Close()

	// Define a custom failure handler which returns a custom HTTP
	// status code.
	customFailureHandler := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}

	// Apply the custom failure handler to the WithHeaderAuthorization
	// middleware.
	middleware := WithHeaderAuthorization(
		AuthorizationFailureHandler(http.HandlerFunc(customFailureHandler)),
	)
	// This is the user's server, guarded by Clerk's http middleware.
	ts := httptest.NewServer(middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := clerk.SessionClaimsFromContext(r.Context())
		require.False(t, ok)
		_, err := w.Write([]byte("{}"))
		require.NoError(t, err)
	})))
	defer ts.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: clerkAPI.Client(),
		URL:        &clerkAPI.URL,
	}))

	tokenClaims := map[string]any{
		"sid": "sess_123",
	}
	token, _ := clerktest.GenerateJWT(t, tokenClaims, clerktest.WithKID(kid))
	// Request with invalid Authorization header
	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusTeapot, res.StatusCode)
}

func TestAuthorizedPartyFunc(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		azp     string
		parties []string
		want    bool
	}{
		{
			azp:     "clerk.com",
			parties: []string{"clerk.com", "clerk.dev"},
			want:    true,
		},
		{
			azp:     "clerk.com",
			parties: []string{"clerk.dev"},
			want:    false,
		},
		{
			azp:     "",
			parties: []string{"clerk.com"},
			want:    true,
		},
		{
			azp:     "clerk.com",
			parties: []string{},
			want:    true,
		},
	} {
		options := &AuthorizationParams{}
		err := AuthorizedPartyMatches(tc.parties...)(options)
		require.NoError(t, err)
		require.Equal(t, tc.want, options.AuthorizedPartyHandler(tc.azp))
	}
}

func TestAuthorizationJWTExtractor(t *testing.T) {
	middleware := RequireHeaderAuthorization(AuthorizationJWTExtractor(func(r *http.Request) string {
		return r.Header.Get("X-Clerk-JWT-Test")
	}))
	ts := httptest.NewServer(middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("{}"))
		require.NoError(t, err)
	})))
	defer ts.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: ts.Client(),
		URL:        &ts.URL,
	}))

	// Request without JWT
	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	res, err := ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, res.StatusCode)

	// Request with invalid JWT
	req.Header.Add("X-Clerk-JWT-Test", "whatever")
	res, err = ts.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestNeedsSessionReverification(t *testing.T) {
	for _, tc := range []struct {
		name           string
		factorAges     [2]int64
		policy         clerk.SessionReverificationPolicy
		expectedStatus int
	}{
		{
			name:       "first factor - valid",
			factorAges: [2]int64{5, -1},
			policy: clerk.SessionReverificationPolicy{
				AfterMinutes: 10,
				Level:        clerk.SessionReverificationLevelFirstFactor,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "first factor - needs reverification",
			factorAges: [2]int64{15, -1},
			policy: clerk.SessionReverificationPolicy{
				AfterMinutes: 10,
				Level:        clerk.SessionReverificationLevelFirstFactor,
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:       "second factor - valid",
			factorAges: [2]int64{20, 5},
			policy: clerk.SessionReverificationPolicy{
				AfterMinutes: 10,
				Level:        clerk.SessionReverificationLevelSecondFactor,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "second factor - needs reverification",
			factorAges: [2]int64{20, 15},
			policy: clerk.SessionReverificationPolicy{
				AfterMinutes: 10,
				Level:        clerk.SessionReverificationLevelSecondFactor,
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:       "multi factor - valid",
			factorAges: [2]int64{5, -1},
			policy: clerk.SessionReverificationPolicy{
				AfterMinutes: 10,
				Level:        clerk.SessionReverificationLevelSecondFactor,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "multi factor - needs reverification",
			factorAges: [2]int64{5, 15},
			policy: clerk.SessionReverificationPolicy{
				AfterMinutes: 10,
				Level:        clerk.SessionReverificationLevelMultiFactor,
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "using predefined policy",
			factorAges:     [2]int64{15, 15},
			policy:         clerk.SessionReverificationStrictMFA,
			expectedStatus: http.StatusForbidden,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			includeSessionClaims := func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					claims := &clerk.SessionClaims{
						Claims: clerk.Claims{
							FactorVerificationAge: tc.factorAges,
						},
					}
					ctx := clerk.ContextWithSessionClaims(r.Context(), claims)
					next.ServeHTTP(w, r.WithContext(ctx))
				})
			}

			// This is the user's server, using the NeedsSessionReverification middleware.
			ts := httptest.NewServer(includeSessionClaims(NeedsSessionReverification(tc.policy)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, err := w.Write([]byte("{}"))
				require.NoError(t, err)
			}))))
			defer ts.Close()

			req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
			require.NoError(t, err)

			// Send the request
			resp, err := ts.Client().Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Verify the response status
			require.Equal(t, tc.expectedStatus, resp.StatusCode)

			if resp.StatusCode == http.StatusOK {
				return
			}

			// Verify the error response has the expected structure and reason
			var errResp ClerkErrorResponse
			err = json.NewDecoder(resp.Body).Decode(&errResp)
			require.NoError(t, err)
			require.Equal(t, "reverification-error", errResp.ClerkError.Reason)
		})
	}
}

// TestNeedsSessionReverification_NoFactorVerificationAge tests that a route
// gated on reverification rejects a genuine Clerk-signed token that carries no
// 'fva' claim, rather than treating the absent claim as a fresh verification.
// A JWT template token is the example here: it authenticates as its subject and
// uses the default typ, but describes no session step-up.
func TestNeedsSessionReverification_NoFactorVerificationAge(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	kid := "kid-" + t.Name()
	jwksBody := clerktest.ConvertToJWKS(t, priv.Public(), kid)

	// Mock the Clerk API server. We expect requests to GET /jwks.
	clerkAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jwks" && r.Method == http.MethodGet {
			_, err := w.Write(jwksBody)
			require.NoError(t, err)
			return
		}
	}))
	defer clerkAPI.Close()

	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: clerkAPI.Client(),
		URL:        &clerkAPI.URL,
	}))

	token, _ := clerktest.GenerateJWT(t, map[string]any{
		"sid": "sess_123",
		"sub": "user_123",
		"iss": "https://clerk.com",
		"exp": time.Now().Add(time.Hour).Unix(),
	}, clerktest.WithType("JWT"), clerktest.WithRSAPrivateKey(priv), clerktest.WithKID(kid))

	for _, policy := range []clerk.SessionReverificationPolicy{
		clerk.SessionReverificationStrictMFA,
		clerk.SessionReverificationStrict,
	} {
		// This is the user's server, gating a sensitive route on reverification.
		ts := httptest.NewServer(RequireHeaderAuthorization()(
			NeedsSessionReverification(policy)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, err := w.Write([]byte("{}"))
				require.NoError(t, err)
			}))))
		defer ts.Close()

		req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := ts.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// The token authenticates, but must not satisfy the reverification gate.
		require.Equal(t, http.StatusForbidden, resp.StatusCode)

		var errResp ClerkErrorResponse
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errResp))
		require.Equal(t, "reverification-error", errResp.ClerkError.Reason)
	}
}

// jwksServer mocks a Clerk JWKS endpoint whose response can change
// between requests, and counts incoming requests.
type jwksServer struct {
	mu       sync.Mutex
	body     []byte
	status   int
	requests int
	// url and client are populated by start.
	url    string
	client *http.Client
}

// fail makes the mock server reply with status for JWKS requests.
// Pass 0 to resume serving the configured JWKS body.
func (s *jwksServer) fail(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

func (s *jwksServer) serve(body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.body = body
}

func (s *jwksServer) totalRequests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

// start launches the mock server and returns a jwks.Client with a
// per-test secret key so cache entries are isolated across tests.
func (s *jwksServer) start(t *testing.T) *jwks.Client {
	t.Helper()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Count every request so tests can assert when no HTTP call occurred.
		s.mu.Lock()
		s.requests++
		body, status := s.body, s.status
		s.mu.Unlock()
		if r.URL.Path != "/jwks" || r.Method != http.MethodGet {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		_, err := w.Write(body)
		require.NoError(t, err)
	}))
	t.Cleanup(api.Close)
	s.url, s.client = api.URL, api.Client()
	return &jwks.Client{Backend: clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: api.Client(),
		URL:        &api.URL,
		Key:        clerk.String("sk_test_" + t.Name()),
	})}
}

// authorize sends token to a handler wrapped with WithHeaderAuthorization
// and returns the HTTP status code and verified subject (if any).
func authorize(t *testing.T, opts []AuthorizationOption, token string) (int, string) {
	t.Helper()
	ts := httptest.NewServer(WithHeaderAuthorization(opts...)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := clerk.SessionClaimsFromContext(r.Context())
		if ok {
			_, err := w.Write([]byte(claims.Subject))
			require.NoError(t, err)
		}
	})))
	defer ts.Close()

	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := ts.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, string(body)
}

func sessionClaims(sub string) map[string]any {
	return map[string]any{
		"sid": "sess_123",
		"sub": sub,
		"iss": "https://clerk.com",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

// An instance can publish multiple signing keys at once (here an RSA key
// under the instance ID and a P-256 key under "ins_<id>:<key id>").
// Tokens signed with either key should verify from a single JWKS fetch.
func TestWithHeaderAuthorization_ES256_JWKSWithRSAAndECKeys(t *testing.T) {
	const rsaKID, ecKID = "ins_abc", "ins_abc:ik_xyz"
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	api := &jwksServer{}
	api.serve(clerktest.ConvertKeysToJWKS(t, map[string]crypto.PublicKey{
		rsaKID: rsaKey.Public(),
		ecKID:  ecKey.Public(),
	}))
	opts := []AuthorizationOption{JWKSClient(api.start(t))}

	status, sub := authorize(t, opts, signJWT(t, ecKey, sessionClaims("user_es256"), ecKID))
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_es256", sub)

	status, sub = authorize(t, opts, signJWT(t, rsaKey, sessionClaims("user_rs256"), rsaKID))
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_rs256", sub)
	require.Equal(t, 1, api.totalRequests(), "both keys come from one cached JWKS")

	// Reject tokens whose alg does not match the key referenced by kid.
	status, _ = authorize(t, opts, signJWT(t, ecKey, sessionClaims("user_123"), rsaKID))
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = authorize(t, opts, signJWT(t, rsaKey, sessionClaims("user_123"), ecKID))
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, 1, api.totalRequests())
}

// When a token carries a kid absent from the cached JWKS, the middleware
// refetches the JWKS once and replaces the cache so removed keys are no
// longer trusted.
func TestWithHeaderAuthorization_UnknownKIDRefetchesOnce(t *testing.T) {
	const rsaKID, ecKID = "ins_abc", "ins_abc:ik_xyz"
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	clock := clerktest.NewClockAt(time.Now().UTC())
	api := &jwksServer{}
	api.serve(clerktest.ConvertToJWKS(t, rsaKey.Public(), rsaKID))
	opts := []AuthorizationOption{JWKSClient(api.start(t)), Clock(clock)}
	rsaToken := signJWT(t, rsaKey, sessionClaims("user_rs256"), rsaKID)
	ecToken := signJWT(t, ecKey, sessionClaims("user_es256"), ecKID)

	// GIVEN a cached JWKS that holds only the RSA key
	status, _ := authorize(t, opts, rsaToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 1, api.totalRequests())

	// WHEN the instance publishes a new EC key within the cache TTL
	api.serve(clerktest.ConvertKeysToJWKS(t, map[string]crypto.PublicKey{
		rsaKID: rsaKey.Public(),
		ecKID:  ecKey.Public(),
	}))
	clock.Advance(time.Minute)

	// THEN the first token with the new kid refetches the JWKS once
	status, sub := authorize(t, opts, ecToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_es256", sub)
	require.Equal(t, 2, api.totalRequests())

	// AND the refetched JWKS is cached for both keys
	status, _ = authorize(t, opts, ecToken)
	require.Equal(t, http.StatusOK, status)
	status, _ = authorize(t, opts, rsaToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 2, api.totalRequests())

	// WHEN the instance drops the RSA key and a token arrives with an
	// unknown kid, the middleware refetches once and rejects it
	api.serve(clerktest.ConvertToJWKS(t, ecKey.Public(), ecKID))
	unknownToken := signJWT(t, ecKey, sessionClaims("user_123"), "ins_abc:ik_unknown")
	status, _ = authorize(t, opts, unknownToken)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, 3, api.totalRequests())

	// THEN the refetch replaced the cache: the EC key stays cached while
	// the removed RSA key is no longer trusted
	status, _ = authorize(t, opts, ecToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 3, api.totalRequests())
	status, _ = authorize(t, opts, rsaToken)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, 4, api.totalRequests())
}

// A pinned key passed via JSONWebKey (such as the Dashboard's "JWT public
// key" without PEM headers) only verifies tokens signed with its own
// algorithm and never fetches the JWKS, even when the JWKS holds a valid
// key for the token.
func TestWithHeaderAuthorization_JSONWebKeyOption(t *testing.T) {
	const rsaKID, ecKID = "ins_abc", "ins_abc:ik_xyz"
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	bareKey := func(key crypto.PublicKey) string {
		der, err := x509.MarshalPKIXPublicKey(key)
		require.NoError(t, err)
		return base64.StdEncoding.EncodeToString(der)
	}
	jwksBody := clerktest.ConvertKeysToJWKS(t, map[string]crypto.PublicKey{
		rsaKID: rsaKey.Public(),
		ecKID:  ecKey.Public(),
	})

	for _, tc := range []struct {
		name       string
		pinned     crypto.PublicKey
		token      string
		wantStatus int
	}{
		{
			name:       "RSA pin verifies an RS256 token",
			pinned:     rsaKey.Public(),
			token:      signJWT(t, rsaKey, sessionClaims("user_rs256"), rsaKID),
			wantStatus: http.StatusOK,
		},
		{
			name:       "EC pin verifies an ES256 token",
			pinned:     ecKey.Public(),
			token:      signJWT(t, ecKey, sessionClaims("user_es256"), ecKID),
			wantStatus: http.StatusOK,
		},
		{
			name:       "RSA pin rejects an ES256 token",
			pinned:     rsaKey.Public(),
			token:      signJWT(t, ecKey, sessionClaims("user_es256"), ecKID),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "EC pin rejects an RS256 token",
			pinned:     ecKey.Public(),
			token:      signJWT(t, rsaKey, sessionClaims("user_rs256"), rsaKID),
			wantStatus: http.StatusUnauthorized,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN a JWKS containing both keys, configured via both
			// JWKSClient and the default Backend
			api := &jwksServer{}
			api.serve(jwksBody)
			client := api.start(t)
			clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
				HTTPClient: api.client,
				URL:        clerk.String(api.url),
				Key:        clerk.String("sk_test_pinned"),
			}))
			t.Cleanup(func() { clerk.SetBackend(nil) })
			opts := []AuthorizationOption{JSONWebKey(bareKey(tc.pinned)), JWKSClient(client)}

			// WHEN the request is authorized
			status, _ := authorize(t, opts, tc.token)

			// THEN only the pinned key is used and no JWKS request is made
			require.Equal(t, tc.wantStatus, status)
			require.Equal(t, 0, api.totalRequests(), "a pinned key never fetches the JWKS")
		})
	}
}

// If a refetch for an unknown kid fails, the existing cached JWKS stays
// intact so tokens for previously cached keys continue to verify.
func TestWithHeaderAuthorization_FailedRefetchKeepsTheCache(t *testing.T) {
	const rsaKID = "ins_abc"
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	api := &jwksServer{}
	api.serve(clerktest.ConvertToJWKS(t, rsaKey.Public(), rsaKID))
	opts := []AuthorizationOption{JWKSClient(api.start(t))}
	rsaToken := signJWT(t, rsaKey, sessionClaims("user_rs256"), rsaKID)

	// GIVEN a cached JWKS that holds the RSA key
	status, _ := authorize(t, opts, rsaToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 1, api.totalRequests())

	// WHEN a token with an unknown kid arrives while the API fails
	api.fail(http.StatusInternalServerError)
	status, _ = authorize(t, opts, signJWT(t, ecKey, sessionClaims("user_123"), "ins_abc:ik_unknown"))
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, 2, api.totalRequests())

	// THEN the RSA token still verifies from the cache
	status, sub := authorize(t, opts, rsaToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_rs256", sub)
	require.Equal(t, 2, api.totalRequests())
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

// generateES256JWT generates a P-256 key, signs claims with ES256 and
// the given kid, and returns the token and public key.
func generateES256JWT(t *testing.T, claims any, kid string) (string, crypto.PublicKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	return signJWT(t, key, claims, kid), key.Public()
}

func TestWithHeaderAuthorization_OverlappingRefreshesKeepNewerKeys(t *testing.T) {
	const oldKID, newKID = "ins_abc", "ins_abc:ik_xyz"
	oldToken, oldKey := clerktest.GenerateJWT(t, sessionClaims("user_rs256"), clerktest.WithKID(oldKID))
	newToken, newKey := generateES256JWT(t, sessionClaims("user_es256"), newKID)
	validOldBody := clerktest.ConvertToJWKS(t, oldKey, oldKID)
	newBody := clerktest.ConvertToJWKS(t, newKey, newKID)
	for _, tc := range []struct {
		name    string
		oldBody []byte
	}{
		{"older set is valid", validOldBody},
		{"older set has a null entry", []byte(strings.Replace(string(validOldBody), `"keys":[`, `"keys":[null,`, 1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldBody := tc.oldBody
			oldStarted, releaseOld := make(chan struct{}), make(chan struct{})
			finishOld := sync.OnceFunc(func() { close(releaseOld) })
			var requests atomic.Int32
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				switch requests.Add(1) {
				case 1:
					close(oldStarted)
					<-releaseOld
					_, _ = w.Write(oldBody)
				case 2:
					_, _ = w.Write(newBody)
				default:
					w.WriteHeader(http.StatusServiceUnavailable)
				}
			}))
			t.Cleanup(api.Close)
			t.Cleanup(finishOld)
			client := jwks.NewClient(&clerk.ClientConfig{BackendConfig: clerk.BackendConfig{
				HTTPClient: api.Client(),
				URL:        &api.URL,
				Key:        clerk.String("sk_test_" + t.Name()),
			}})
			handler := RequireHeaderAuthorization(JWKSClient(client))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			authorize := func(token string) int {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("Authorization", "Bearer "+token)
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, req)
				return response.Code
			}

			oldStatus := make(chan int, 1)
			go func() { oldStatus <- authorize(oldToken) }()
			select {
			case <-oldStarted:
			case status := <-oldStatus:
				t.Fatalf("older request never reached the API, status %d", status)
			}
			newStatus := authorize(newToken)
			finishOld()
			lateStatus := <-oldStatus
			cachedStatus := authorize(newToken)

			require.Equal(t, http.StatusNoContent, newStatus)
			require.Equal(t, http.StatusUnauthorized, lateStatus)
			require.Equal(t, http.StatusNoContent, cachedStatus)
			require.Equal(t, int32(2), requests.Load())
		})
	}
}

func TestWithHeaderAuthorization_RefreshRequiresKeysArray(t *testing.T) {
	const kid = "ins_abc"
	token, key := clerktest.GenerateJWT(t, sessionClaims("user_123"), clerktest.WithKID(kid))
	unknownToken, _ := generateES256JWT(t, sessionClaims("user_unknown"), "ins_abc:ik_unknown")
	validBody := clerktest.ConvertToJWKS(t, key, kid)
	for _, tc := range []struct {
		name       string
		body       string
		wantStatus int
		wantCalls  int
	}{
		{"blank body", "", http.StatusOK, 2},
		{"missing keys", `{}`, http.StatusOK, 2},
		{"null body", `null`, http.StatusOK, 2},
		{"null keys", `{"keys":null}`, http.StatusOK, 2},
		{"null key", `{"keys":[null]}`, http.StatusOK, 2},
		{"empty keys", `{"keys":[]}`, http.StatusUnauthorized, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &jwksServer{}
			api.serve(validBody)
			opts := []AuthorizationOption{JWKSClient(api.start(t))}
			status, _ := authorize(t, opts, token)
			require.Equal(t, http.StatusOK, status)

			api.serve([]byte(tc.body))
			status, _ = authorize(t, opts, unknownToken)
			require.Equal(t, http.StatusUnauthorized, status)
			api.fail(http.StatusServiceUnavailable)

			status, _ = authorize(t, opts, token)
			require.Equal(t, tc.wantStatus, status)
			require.Equal(t, tc.wantCalls, api.totalRequests())
		})
	}
}

// A JWKS response containing a null entry keeps existing cached keys
// while adding any valid keys from the response.
func TestWithHeaderAuthorization_NullKeyAddsOtherKeys(t *testing.T) {
	cachedToken, cachedKey := clerktest.GenerateJWT(t, sessionClaims("user_cached"), clerktest.WithKID("ins_abc"))
	newToken, newKey := clerktest.GenerateJWT(t, sessionClaims("user_new"), clerktest.WithKID("ins_new"))
	api := &jwksServer{}
	api.serve(clerktest.ConvertToJWKS(t, cachedKey, "ins_abc"))
	opts := []AuthorizationOption{JWKSClient(api.start(t))}
	status, _ := authorize(t, opts, cachedToken)
	require.Equal(t, http.StatusOK, status)

	withNull := strings.Replace(string(clerktest.ConvertToJWKS(t, newKey, "ins_new")), `"keys":[`, `"keys":[null,`, 1)
	api.serve([]byte(withNull))
	status, sub := authorize(t, opts, newToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_new", sub)

	api.fail(http.StatusServiceUnavailable)
	status, _ = authorize(t, opts, cachedToken)
	require.Equal(t, http.StatusOK, status, "the cached keys are kept")
	status, _ = authorize(t, opts, newToken)
	require.Equal(t, http.StatusOK, status, "the other keys are added to the cache")
	require.Equal(t, 2, api.totalRequests())
}

// When no live cache entry exists, valid keys from a JWKS response with
// a null entry are still cached so the middleware does not refetch on
// every request.
func TestWithHeaderAuthorization_NullKeyIsCachedWithoutLiveEntry(t *testing.T) {
	token, key := clerktest.GenerateJWT(t, sessionClaims("user_123"), clerktest.WithKID("ins_abc"))
	api := &jwksServer{}
	api.serve([]byte(strings.Replace(string(clerktest.ConvertToJWKS(t, key, "ins_abc")), `"keys":[`, `"keys":[null,`, 1)))
	opts := []AuthorizationOption{JWKSClient(api.start(t))}

	status, _ := authorize(t, opts, token)
	require.Equal(t, http.StatusOK, status)
	status, _ = authorize(t, opts, token)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 1, api.totalRequests())
}

func TestWithHeaderAuthorization_DuplicateKIDKeepsFirstKey(t *testing.T) {
	const kid = "ins_abc"
	token, rsaKey := clerktest.GenerateJWT(t, sessionClaims("user_rs256"), clerktest.WithKID(kid))
	_, ecKey := generateES256JWT(t, sessionClaims("user_es256"), kid)
	body, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
		{Key: rsaKey, KeyID: kid, Algorithm: string(jose.RS256)},
		{Key: ecKey, KeyID: kid, Algorithm: string(jose.ES256)},
	}})
	require.NoError(t, err)
	api := &jwksServer{}
	api.serve(body)
	opts := []AuthorizationOption{JWKSClient(api.start(t))}

	status, _ := authorize(t, opts, token)
	require.Equal(t, http.StatusOK, status)
	status, _ = authorize(t, opts, token)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 1, api.totalRequests())
}

func TestWithHeaderAuthorization_TokenCategory(t *testing.T) {
	const kid = "ins_abc"
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	api := &jwksServer{}
	api.serve(clerktest.ConvertToJWKS(t, key.Public(), kid))
	opts := []AuthorizationOption{JWKSClient(api.start(t))}

	sign := func(cat string) string {
		token, _ := clerktest.GenerateJWT(t, sessionClaims("user_123"),
			clerktest.WithRSAPrivateKey(key), clerktest.WithKID(kid), clerktest.WithCategory(cat))
		return token
	}
	signRawCategory := func(cat any) string {
		signer, err := jose.NewSigner(
			jose.SigningKey{Algorithm: jose.RS256, Key: key},
			(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid).WithHeader("cat", cat),
		)
		require.NoError(t, err)
		token, err := josejwt.Signed(signer).Claims(sessionClaims("user_123")).Serialize()
		require.NoError(t, err)
		return token
	}

	rejected := []string{
		sign(""),
		sign("cl_B7d4PD222AAA"),
		sign("cl_B7d4PD333AAA"),
		sign("cl_B7d4PD444AAA"),
		signRawCategory(""),
		signRawCategory(111),
		signRawCategory([]string{"cl_B7d4PD111AAA"}),
	}
	for i, token := range rejected {
		status, sub := authorize(t, opts, token)
		require.Equal(t, http.StatusUnauthorized, status, i)
		require.Empty(t, sub, i)
	}
	require.Equal(t, 0, api.totalRequests())

	status, sub := authorize(t, opts, sign("cl_B7d4PD111AAA"))
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_123", sub)
}

func TestWithHeaderAuthorization_IgnoreJWTHeaderTypeKeepsCategoryCheck(t *testing.T) {
	const kid = "ins_abc"
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	api := &jwksServer{}
	api.serve(clerktest.ConvertToJWKS(t, key.Public(), kid))
	opts := []AuthorizationOption{JWKSClient(api.start(t)), IgnoreJWTHeaderType()}

	for _, cat := range []string{"", "cl_B7d4PD222AAA", "cl_B7d4PD333AAA"} {
		token, _ := clerktest.GenerateJWT(t, sessionClaims("user_123"),
			clerktest.WithRSAPrivateKey(key), clerktest.WithKID(kid), clerktest.WithType("at+jwt"), clerktest.WithCategory(cat))
		status, sub := authorize(t, opts, token)
		require.Equal(t, http.StatusUnauthorized, status, cat)
		require.Empty(t, sub, cat)
	}
	require.Equal(t, 0, api.totalRequests())

	token, _ := clerktest.GenerateJWT(t, sessionClaims("user_123"),
		clerktest.WithRSAPrivateKey(key), clerktest.WithKID(kid), clerktest.WithType("at+jwt"))
	status, sub := authorize(t, opts, token)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "user_123", sub)
}

func TestRequireHeaderAuthorization_JWTTemplateIsRejected(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	token, _ := clerktest.GenerateJWT(t, sessionClaims("user_123"),
		clerktest.WithRSAPrivateKey(key), clerktest.WithKID("ins_abc"), clerktest.WithCategory("cl_B7d4PD222AAA"))

	pubKey, err := x509.MarshalPKIXPublicKey(key.Public())
	require.NoError(t, err)
	ts := httptest.NewServer(RequireHeaderAuthorization(JSONWebKey(base64.StdEncoding.EncodeToString(pubKey)))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	defer ts.Close()

	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := ts.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}
