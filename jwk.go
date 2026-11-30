package clerk

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/go-jose/go-jose/v4"
)

type JSONWebKeySet struct {
	APIResource
	Keys []*JSONWebKey `json:"keys"`
}

type JSONWebKey struct {
	APIResource
	Key       any    `json:"key"`
	KeyID     string `json:"kid"`
	Algorithm string `json:"alg"`
	Use       string `json:"use"`
	raw       jose.JSONWebKey
}

func (k *JSONWebKey) UnmarshalJSON(data []byte) error {
	err := k.raw.UnmarshalJSON(data)
	if err != nil {
		return err
	}
	k.Key = k.raw.Key
	k.KeyID = k.raw.KeyID
	k.Algorithm = k.raw.Algorithm
	k.Use = k.raw.Use
	return nil
}

// JSONWebKeyFromPEM parses a PEM-encoded public key into a JWK, such as
// the instance's "JWT public key" from the Clerk Dashboard or the public
// half of a custom JWT template signing key.
//
// The JWK algorithm is inferred from the key type: ES256, ES384, or ES512
// for ECDSA P-256, P-384, or P-521 keys, and EdDSA for Ed25519 keys
// (rejecting low-order Ed25519 points). RSA and other key types default
// to RS256.
func JSONWebKeyFromPEM(key string) (*JSONWebKey, error) {
	block, _ := pem.Decode([]byte(key))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM-encoded block")
	}

	if block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("invalid key type, expected a public key")
	}

	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	algorithm := jose.RS256
	switch k := publicKey.(type) {
	case *ecdsa.PublicKey:
		switch k.Curve {
		case elliptic.P256():
			algorithm = jose.ES256
		case elliptic.P384():
			algorithm = jose.ES384
		case elliptic.P521():
			algorithm = jose.ES512
		}
	case ed25519.PublicKey:
		// x509.ParsePKIXPublicKey only checks the key length. Marshaling
		// through go-jose also rejects low-order Ed25519 points, matching
		// how JWKS responses are validated.
		jwk := jose.JSONWebKey{Key: k}
		if _, err := jwk.MarshalJSON(); err != nil {
			return nil, err
		}
		algorithm = jose.EdDSA
	}

	return &JSONWebKey{
		Key:       publicKey,
		Algorithm: string(algorithm),
	}, nil
}
