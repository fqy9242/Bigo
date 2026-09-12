package service

import "testing"

func TestDefaultRoleForAccount(t *testing.T) {
	tests := map[string]string{
		"admin":            "R_ADMIN",
		"root":             "R_SUPER",
		"user@example.com": "R_USER",
	}
	for account, expected := range tests {
		if actual := defaultRoleForAccount(account); actual != expected {
			t.Fatalf("account %q: expected %q, got %q", account, expected, actual)
		}
	}
}
