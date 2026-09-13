package service

import (
	"reflect"
	"testing"
)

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

func TestEffectiveRolesIncludesUserAccessForAdministrators(t *testing.T) {
	tests := []struct {
		name     string
		account  string
		assigned []string
		expected []string
	}{
		{name: "ordinary user fallback", account: "student", expected: []string{"R_USER"}},
		{name: "admin fallback", account: "admin", expected: []string{"R_ADMIN", "R_USER"}},
		{name: "super fallback", account: "root", expected: []string{"R_SUPER", "R_USER"}},
		{name: "assigned admin role", account: "operator", assigned: []string{"R_ADMIN"}, expected: []string{"R_ADMIN", "R_USER"}},
		{name: "deduplicate inherited role", account: "admin", assigned: []string{"R_USER", "R_ADMIN"}, expected: []string{"R_ADMIN", "R_USER"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := effectiveRoles(tt.account, tt.assigned); !reflect.DeepEqual(actual, tt.expected) {
				t.Fatalf("expected roles %v, got %v", tt.expected, actual)
			}
		})
	}
}
