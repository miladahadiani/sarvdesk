package utils

import (
	"strings"
	"testing"
	"time"
)

// RFC 6238 appendix B, SHA-1, shortened to six digits.
func TestTotpMatchesTheStandard(t *testing.T) {
	secret := totpEncoding.EncodeToString([]byte("12345678901234567890"))
	for at, want := range map[int64]string{
		59: "287082", 1111111109: "081804", 1111111111: "050471",
		1234567890: "005924", 2000000000: "279037", 20000000000: "353130",
	} {
		got, err := TotpCode(secret, time.Unix(at, 0))
		if err != nil || got != want {
			t.Errorf("at %d: got %s, want %s (%v)", at, got, want, err)
		}
	}
}

func TestMatchTotpWindowAndReplay(t *testing.T) {
	secret, err := NewTotpSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	code := func(d time.Duration) string { c, _ := TotpCode(secret, now.Add(d)); return c }
	for _, d := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		if _, ok := MatchTotp(secret, code(d), now, 0); !ok {
			t.Errorf("a code %v away should match", d)
		}
	}
	step, _ := MatchTotp(secret, code(0), now, 0)
	if _, ok := MatchTotp(secret, code(0), now, step); ok {
		t.Error("a used code matched again")
	}
	if _, ok := MatchTotp(secret, code(-30*time.Second), now, step); ok {
		t.Error("a code older than the last used one matched")
	}
	for _, bad := range []string{"", "12345", "1234567", "abcdef", code(0) + " "} {
		if _, ok := MatchTotp(secret, bad, now, 0); ok {
			t.Errorf("%q matched", bad)
		}
	}
	if _, ok := MatchTotp("", code(0), now, 0); ok {
		t.Error("an empty secret matched")
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes, hashes, err := NewRecoveryCodes(8)
	if err != nil || len(codes) != 8 || len(hashes) != 8 {
		t.Fatal(codes, err)
	}
	seen := map[string]bool{}
	for i, c := range codes {
		if seen[c] || strings.Contains(hashes[i], c) {
			t.Error("repeated or stored in the clear:", c)
		}
		seen[c] = true
		if HashRecoveryCode(strings.ToUpper(strings.ReplaceAll(c, "-", " "))) != hashes[i] {
			t.Error("spelling should not matter:", c)
		}
	}
}

func TestTotpUrl(t *testing.T) {
	got := TotpUrl("Sarvdesk", "a b@c", "ABC")
	if got != "otpauth://totp/Sarvdesk:a%20b@c?issuer=Sarvdesk&secret=ABC" {
		t.Error(got)
	}
}
