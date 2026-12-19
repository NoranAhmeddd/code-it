package auth

import "testing"

func TestGenerateAndHashVerificationToken(t *testing.T) {
	raw1, hash1, err := GenerateVerificationToken()
	if err != nil {
		t.Fatalf("GenerateVerificationToken failed: %v", err)
	}
	raw2, hash2, err := GenerateVerificationToken()
	if err != nil {
		t.Fatalf("GenerateVerificationToken second call failed: %v", err)
	}

	if raw1 == "" || hash1 == "" {
		t.Fatal("expected non-empty token and hash")
	}
	if raw1 == hash1 {
		t.Fatal("raw token must not equal its hash")
	}
	if len(hash1) != 64 {
		t.Fatalf("expected 64-char SHA-256 hex hash, got %d", len(hash1))
	}
	if raw1 == raw2 || hash1 == hash2 {
		t.Fatal("expected distinct random tokens on consecutive calls")
	}
	if got := HashVerificationToken("  " + raw1 + "  "); got != hash1 {
		t.Fatalf("HashVerificationToken mismatch: got %q, want %q", got, hash1)
	}
}
