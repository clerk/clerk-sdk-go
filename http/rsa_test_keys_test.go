package http

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/clerk/clerk-sdk-go/v2/clerktest"
)

// Generating a 3072-bit RSA key takes about 150 ms, so the package's
// tests share a few keys, generated once and in parallel. Consecutive
// calls to rsaTestKey return different keys, for tests that need more
// than one.
var (
	rsaTestKeys = sync.OnceValue(func() []*rsa.PrivateKey {
		keys := make([]*rsa.PrivateKey, 8)
		var wg sync.WaitGroup
		for i := range keys {
			wg.Add(1)
			go func() {
				defer wg.Done()
				key, err := rsa.GenerateKey(rand.Reader, 3072)
				if err != nil {
					panic(err)
				}
				keys[i] = key
			}()
		}
		wg.Wait()
		return keys
	})
	nextRSATestKey atomic.Uint32
)

func rsaTestKey() *rsa.PrivateKey {
	keys := rsaTestKeys()
	return keys[int(nextRSATestKey.Add(1))%len(keys)]
}

// generateJWT is clerktest.GenerateJWT with a shared test key.
func generateJWT(t *testing.T, claims any, kid string) (string, crypto.PublicKey) {
	t.Helper()
	key := rsaTestKey()
	return clerktest.SignJWT(t, key, claims, kid), key.Public()
}
