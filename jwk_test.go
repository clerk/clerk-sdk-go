package clerk

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSONWebKeyFromPEM_AlgorithmComesFromTheKey(t *testing.T) {
	t.Parallel()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	p256Key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	p521Key, err := ecdsa.GenerateKey(elliptic.P521(), rand.Reader)
	require.NoError(t, err)
	p224Key, err := ecdsa.GenerateKey(elliptic.P224(), rand.Reader)
	require.NoError(t, err)
	edKey, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		key     crypto.PublicKey
		wantAlg string
		wantErr string
	}{
		{name: "RSA key gets RS256", key: rsaKey.Public(), wantAlg: "RS256"},
		{name: "P-256 key gets ES256", key: p256Key.Public(), wantAlg: "ES256"},
		{name: "P-384 key gets ES384", key: p384Key.Public(), wantAlg: "ES384"},
		{name: "P-521 key gets ES512", key: p521Key.Public(), wantAlg: "ES512"},
		{name: "P-224 key is rejected", key: p224Key.Public(), wantErr: "unsupported elliptic curve P-224"},
		{name: "Ed25519 key is rejected", key: edKey, wantErr: "unsupported public key type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			der, err := x509.MarshalPKIXPublicKey(tc.key)
			require.NoError(t, err)
			pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))

			jwk, err := JSONWebKeyFromPEM(pemKey)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantAlg, jwk.Algorithm)
			require.Equal(t, tc.key, jwk.Key)
		})
	}
}
