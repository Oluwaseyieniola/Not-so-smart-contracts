package auth

import "testing"

func TestGenerateAndParseAPIKey(t *testing.T) {
	pepper := "0123456789abcdef0123456789abcdef"
	plain, expectedPrefix, digest, err := GenerateAPIKey(pepper)
	if err != nil {
		t.Fatal(err)
	}
	prefix, secret, err := ParseAPIKey(plain)
	if err != nil {
		t.Fatal(err)
	}
	if prefix != expectedPrefix {
		t.Fatalf("prefix mismatch: got %q want %q", prefix, expectedPrefix)
	}
	if !EqualDigest(digest, HashSecret(pepper, secret)) {
		t.Fatal("generated key digest did not verify")
	}
}

func TestParseRejectsMalformedKey(t *testing.T) {
	for _, value := range []string{"", "cc_test_short_secret", "cc_live_01234567_secret", "cc_test_zzzzzzzz_secret"} {
		if _, _, err := ParseAPIKey(value); err == nil {
			t.Errorf("ParseAPIKey(%q) unexpectedly succeeded", value)
		}
	}
}
