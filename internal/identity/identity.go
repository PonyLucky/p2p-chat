package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"p2p-chat/internal/config"
)

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var (
	privKey ed25519.PrivateKey
	pubKey  ed25519.PublicKey
)

func Init() error {
	keyPath := filepath.Join(config.Dir(), "identity.key")

	data, err := os.ReadFile(keyPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("reading identity key: %w", err)
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return fmt.Errorf("generating key: %w", err)
		}
		privKey = priv
		pubKey = pub
		if err := os.WriteFile(keyPath, []byte(priv), 0600); err != nil {
			return fmt.Errorf("writing identity key: %w", err)
		}
	} else {
		if len(data) != ed25519.PrivateKeySize {
			return fmt.Errorf("invalid key size: %d", len(data))
		}
		privKey = ed25519.PrivateKey(data)
		pubKey = privKey.Public().(ed25519.PublicKey)
	}

	pk := EncodeBase58(pubKey)
	if err := config.SetPublicKey(pk); err != nil {
		return fmt.Errorf("saving public key: %w", err)
	}
	return nil
}

func PublicKeyBase58() string {
	return EncodeBase58(pubKey)
}

func PublicKeyBytes() ed25519.PublicKey {
	return pubKey
}

func SignNonce(nonce []byte) []byte {
	return ed25519.Sign(privKey, nonce)
}

func VerifyNonce(pubKeyBase58 string, nonce, sig []byte) bool {
	pk, err := DecodeBase58(pubKeyBase58)
	if err != nil || len(pk) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pk), nonce, sig)
}

func NewNonce() ([]byte, error) {
	nonce := make([]byte, 32)
	_, err := rand.Read(nonce)
	return nonce, err
}

func NonceHex(nonce []byte) string {
	return hex.EncodeToString(nonce)
}

func NonceFromHex(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

func SigHex(sig []byte) string {
	return hex.EncodeToString(sig)
}

func SigFromHex(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

func EncodeBase58(data []byte) string {
	// Simple base58 encoding
	n := new([64]byte)
	copy(n[:], data)

	var result []byte
	for _, b := range data {
		carry := int(b)
		for j := len(result) - 1; j >= 0; j-- {
			carry += 256 * int(result[j])
			result[j] = byte(carry % 58)
			carry /= 58
		}
		for carry > 0 {
			result = append([]byte{byte(carry % 58)}, result...)
			carry /= 58
		}
	}

	// Count leading zeros
	for _, b := range data {
		if b != 0 {
			break
		}
		result = append([]byte{0}, result...)
	}

	out := make([]byte, len(result))
	for i, b := range result {
		out[i] = base58Alphabet[b]
	}
	return string(out)
}

func DecodeBase58(s string) ([]byte, error) {
	lookup := make(map[byte]int)
	for i, c := range base58Alphabet {
		lookup[byte(c)] = i
	}

	var result []byte
	for _, c := range []byte(s) {
		val, ok := lookup[c]
		if !ok {
			return nil, fmt.Errorf("invalid base58 character: %c", c)
		}
		carry := val
		for j := len(result) - 1; j >= 0; j-- {
			carry += 58 * int(result[j])
			result[j] = byte(carry % 256)
			carry /= 256
		}
		for carry > 0 {
			result = append([]byte{byte(carry % 256)}, result...)
			carry /= 256
		}
	}

	// Count leading '1's (zeros in base58)
	for _, c := range s {
		if c != '1' {
			break
		}
		result = append([]byte{0}, result...)
	}

	return result, nil
}
