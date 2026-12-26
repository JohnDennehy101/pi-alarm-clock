package auth

import (
	"strings"
	"testing"
)

func TestNewToken(t *testing.T) {
	token, hash := NewToken()

	// token.go prefixes tokens with "dt_".
	if !strings.HasPrefix(token, "dt_") {
		t.Errorf("NewToken() token = %q, want prefix %q", token, "dt_")
	}
	if hash == "" {
		t.Error("NewToken() hash is empty")
	}
}

func TestHashTokenRelationship(t *testing.T) {
	token, hash := NewToken()

	if got := HashToken(token); got != hash {
		t.Errorf("HashToken(token) = %q, want %q (hash returned by NewToken)",
			got, hash)
	}
}

func TestHashTokenDeterministicAndDistinct(t *testing.T) {
	token1, hash1 := NewToken()
	token2, hash2 := NewToken()

	if token1 == token2 {
		t.Fatal("NewToken() returned the same token twice")
	}
	if hash1 == hash2 {
		t.Errorf("two different tokens produced the same hash %q", hash1)
	}

	// Hashing is deterministic.
	if HashToken(token1) != hash1 {
		t.Error("HashToken is not deterministic")
	}
}

func TestHashTokenIsSHA256Hex(t *testing.T) {
	hash := HashToken("dt_test")

	if len(hash) != 64 {
		t.Errorf("HashToken() length = %d, want 64 (SHA-256 hex)", len(hash))
	}
	for _, r := range hash {
		if !strings.ContainsRune("0123456789abcdef", r) {
			t.Errorf("HashToken() = %q is not lowercase hex", hash)
			break
		}
	}
}
