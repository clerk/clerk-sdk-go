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

// JSONWebKeyFromPEM returns a JWK from a PEM-encoded public key, such
// as the instance's "JWT public key" in the Clerk Dashboard, or the
// public half of a JWT template's custom signing key.
// P-256, P-384 and P-521 keys get ES256, ES384 and ES512, respectively.
// Ed25519 keys get EdDSA. Other keys keep the default RS256 label for
// compatibility with earlier versions.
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
		// x509 checks the key length. go-jose also checks for low-order
		// points when encoding or decoding an Ed25519 JWK.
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
