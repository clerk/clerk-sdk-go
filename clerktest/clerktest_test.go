package clerktest

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"testing"

	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/require"
)

func TestConvertToJWKS_AlgorithmComesFromTheKey(t *testing.T) {
	t.Parallel()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	p256Key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	p521Key, err := ecdsa.GenerateKey(elliptic.P521(), rand.Reader)
	require.NoError(t, err)
	edKey, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		key     crypto.PublicKey
		wantAlg string
	}{
		{name: "RSA key gets RS256", key: rsaKey.Public(), wantAlg: "RS256"},
		{name: "P-256 key gets ES256", key: p256Key.Public(), wantAlg: "ES256"},
		{name: "P-384 key gets ES384", key: p384Key.Public(), wantAlg: "ES384"},
		{name: "P-521 key gets ES512", key: p521Key.Public(), wantAlg: "ES512"},
		{name: "Ed25519 key gets EdDSA", key: edKey, wantAlg: "EdDSA"},
		{name: "ECDSA private key keeps RS256", key: p256Key, wantAlg: "RS256"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var set jose.JSONWebKeySet
			require.NoError(t, json.Unmarshal(ConvertToJWKS(t, tc.key, "the-kid"), &set))
			require.Len(t, set.Keys, 1)
			require.Equal(t, "the-kid", set.Keys[0].KeyID)
			require.Equal(t, tc.wantAlg, set.Keys[0].Algorithm)
		})
	}
}

// A nil key means no key was given, so GenerateJWT signs with a random
// RSA key.
func TestGenerateJWT_NilPrivateKeyUsesRandomRSAKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		opt  GenerateJWTOption
	}{
		{name: "WithRSAPrivateKey", opt: WithRSAPrivateKey(nil)},
		{name: "WithECDSAPrivateKey", opt: WithECDSAPrivateKey(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			token, pubKey := GenerateJWT(t, map[string]any{"sub": "user_123"}, tc.opt)
			require.NotEmpty(t, token)
			require.IsType(t, &rsa.PublicKey{}, pubKey)
		})
	}
}
