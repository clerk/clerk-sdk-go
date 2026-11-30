// Package clerktest provides utilities for testing.
package clerktest

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/require"
)

// RoundTripper can be used as a mock Transport for http.Clients.
// Set the RoundTripper's fields accordingly to determine the
// response or perform assertions on the http.Request properties.
type RoundTripper struct {
	T *testing.T
	// Status is the response Status code.
	Status int
	// Out is the response body.
	Out json.RawMessage
	// Set this field to assert on the request method.
	Method string
	// Set this field to assert that the request path matches.
	Path string
	// Set this field to assert that the request URL querystring matches.
	Query *url.Values
	// Set this field to assert that the request body matches.
	In json.RawMessage
}

// RoundTrip returns an http.Response based on the RoundTripper's fields.
// It will also perform assertions on the http.Request.
func (rt *RoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	if rt.Status == 0 {
		rt.Status = http.StatusOK
	}
	if rt.Method != "" {
		require.Equal(rt.T, rt.Method, r.Method)
	}
	if rt.Path != "" {
		require.Equal(rt.T, rt.Path, r.URL.Path)
	}
	if rt.Query != nil {
		require.Equal(rt.T, rt.Query.Encode(), r.URL.Query().Encode())
	}
	if rt.In != nil {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()
		require.JSONEq(rt.T, string(rt.In), string(body))
	}
	return &http.Response{
		StatusCode: rt.Status,
		Body:       io.NopCloser(bytes.NewReader(rt.Out)),
	}, nil
}

// GenerateJWTOption configures [GenerateJWT].
type GenerateJWTOption interface {
	applyToGenerateJWT(*generateJWTState)
}

type generateJWTState struct {
	priv       crypto.Signer
	signerOpts *jose.SignerOptions
}

type jwtSignerOption struct {
	f func(*jose.SignerOptions)
}

func (o jwtSignerOption) applyToGenerateJWT(s *generateJWTState) {
	o.f(s.signerOpts)
}

type privateKeyOption struct {
	key crypto.Signer
}

func (o privateKeyOption) applyToGenerateJWT(s *generateJWTState) {
	s.priv = o.key
}

// WithKID sets the "kid" (Key ID) header on the JWT.
func WithKID(kid string) GenerateJWTOption {
	return jwtSignerOption{f: func(opts *jose.SignerOptions) {
		if kid != "" {
			opts.WithHeader("kid", kid)
		}
	}}
}

// WithType sets the "typ" (Type) header on the JWT.
// Allows setting to empty string for testing.
func WithType(typ string) GenerateJWTOption {
	return jwtSignerOption{f: func(opts *jose.SignerOptions) {
		opts.WithType(jose.ContentType(typ))
	}}
}

// WithRSAPrivateKey signs the JWT with key instead of generating a random RSA key.
// Use with [ConvertToJWKS] so mock JWKS responses match the token signature.
func WithRSAPrivateKey(key *rsa.PrivateKey) GenerateJWTOption {
	// A nil *rsa.PrivateKey stored as a crypto.Signer is not a nil
	// interface, so GenerateJWT would skip its random key and panic.
	if key == nil {
		return privateKeyOption{}
	}
	return privateKeyOption{key: key}
}

// WithECDSAPrivateKey signs the JWT with ES256 by key, which must be on
// P-256, instead of with RS256 by a random RSA key.
// Use with [ConvertToJWKS] or [ConvertKeysToJWKS] so mock JWKS responses
// match the token signature.
func WithECDSAPrivateKey(key *ecdsa.PrivateKey) GenerateJWTOption {
	// See WithRSAPrivateKey for why a nil key is dropped.
	if key == nil {
		return privateKeyOption{}
	}
	return privateKeyOption{key: key}
}

// ConvertToJWKS returns JSON for a JWKS document containing one key,
// suitable for mocking a Clerk GET /jwks response.
// An ECDSA key is published for ES256, ES384 or ES512, by its curve, and
// an Ed25519 key for EdDSA. Any other key, such as an RSA key, is
// published for RS256.
func ConvertToJWKS(tb testing.TB, pubKey crypto.PublicKey, kid string) []byte {
	tb.Helper()
	return ConvertKeysToJWKS(tb, map[string]crypto.PublicKey{kid: pubKey})
}

// ConvertKeysToJWKS returns JSON for a JWKS document containing every
// public key in keys, by kid, suitable for mocking a Clerk GET /jwks
// response for an instance that publishes both an RSA and an ECDSA
// P-256 key. Keys are published as [ConvertToJWKS] does, sorted by kid.
func ConvertKeysToJWKS(tb testing.TB, keys map[string]crypto.PublicKey) []byte {
	tb.Helper()
	kids := make([]string, 0, len(keys))
	for kid := range keys {
		kids = append(kids, kid)
	}
	sort.Strings(kids)

	keySet := jose.JSONWebKeySet{Keys: make([]jose.JSONWebKey, 0, len(keys))}
	for _, kid := range kids {
		// Same labels as clerk.JSONWebKeyFromPEM, which also falls back
		// to RS256 instead of failing for other keys.
		alg := jose.RS256
		switch k := keys[kid].(type) {
		case *ecdsa.PublicKey:
			switch k.Curve {
			case elliptic.P256():
				alg = jose.ES256
			case elliptic.P384():
				alg = jose.ES384
			case elliptic.P521():
				alg = jose.ES512
			}
		case ed25519.PublicKey:
			alg = jose.EdDSA
		}
		keySet.Keys = append(keySet.Keys, jose.JSONWebKey{
			Key:       keys[kid],
			KeyID:     kid,
			Algorithm: string(alg),
			Use:       "sig",
		})
	}
	raw, err := json.Marshal(keySet)
	require.NoError(tb, err)
	return raw
}

// GenerateJWT creates a JSON web token with the provided claims
// and customized by the given options. It signs with RS256 by a random
// RSA key unless an option provides the key.
func GenerateJWT(t *testing.T, claims any, opts ...GenerateJWTOption) (string, crypto.PublicKey) {
	t.Helper()

	s := &generateJWTState{signerOpts: &jose.SignerOptions{}}
	s.signerOpts.WithType("JWT") // Default to "JWT" type
	for _, opt := range opts {
		opt.applyToGenerateJWT(s)
	}

	privKey := s.priv
	if privKey == nil {
		rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, err)
		privKey = rsaKey
	}

	alg := signatureAlgorithm(t, privKey.Public())
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: privKey}, s.signerOpts)
	require.NoError(t, err)

	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(t, err)

	return token, privKey.Public()
}

// signatureAlgorithm returns the algorithm Clerk signs with for pubKey:
// RS256 for an RSA key and ES256 for an ECDSA P-256 key.
func signatureAlgorithm(tb testing.TB, pubKey crypto.PublicKey) jose.SignatureAlgorithm {
	tb.Helper()
	switch k := pubKey.(type) {
	case *rsa.PublicKey:
		return jose.RS256
	case *ecdsa.PublicKey:
		require.Equal(tb, elliptic.P256(), k.Curve, "only P-256 EC keys are supported")
		return jose.ES256
	}
	require.Failf(tb, "unsupported key type", "%T, expected an RSA or ECDSA P-256 key", pubKey)
	return ""
}

// Clock provides a test clock which can be manually advanced through time.
type Clock struct {
	mu sync.RWMutex
	// The current time of this test clock.
	time time.Time
}

// NewClockAt returns a Clock initialized at the given time.
func NewClockAt(t time.Time) *Clock {
	return &Clock{time: t}
}

// Now returns the clock's current time.
func (c *Clock) Now() time.Time {
	return c.time
}

// Advance moves the test clock to a new point in time.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.time = c.time.Add(d)
}
