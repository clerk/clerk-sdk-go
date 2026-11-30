package clerk

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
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
// An RSA key gets the RS256 algorithm. An ECDSA key gets ES256, ES384
// or ES512 for the P-256, P-384 or P-521 curve, since JWT templates can
// be signed with any of them. Any other key type is rejected.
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

	var algorithm jose.SignatureAlgorithm
	switch k := publicKey.(type) {
	case *rsa.PublicKey:
		algorithm = jose.RS256
	case *ecdsa.PublicKey:
		switch k.Curve {
		case elliptic.P256():
			algorithm = jose.ES256
		case elliptic.P384():
			algorithm = jose.ES384
		case elliptic.P521():
			algorithm = jose.ES512
		default:
			return nil, fmt.Errorf("unsupported elliptic curve %s, expected P-256, P-384 or P-521", k.Curve.Params().Name)
		}
	default:
		return nil, fmt.Errorf("unsupported public key type %T, expected an RSA or ECDSA key", publicKey)
	}

	return &JSONWebKey{
		Key:       publicKey,
		Algorithm: string(algorithm),
	}, nil
}
