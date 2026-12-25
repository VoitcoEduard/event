package auth

import "testing"

func TestHasRoleHierarchy(t *testing.T) {
	tests := []struct {
		userRole, minRole string
		want              bool
	}{
		{RoleHost, RoleHost, true},
		{RoleHost, RoleAdmin, false},
		{RoleHost, RoleOwner, false},
		{RoleAdmin, RoleHost, true},
		{RoleAdmin, RoleAdmin, true},
		{RoleAdmin, RoleOwner, false},
		{RoleOwner, RoleHost, true},
		{RoleOwner, RoleAdmin, true},
		{RoleOwner, RoleOwner, true},
		// Unknown roles never satisfy any requirement.
		{"", RoleHost, false},
		{"member", RoleHost, false},
		{"owner ", RoleOwner, false},
		// Unknown requirements are never satisfied, even by the owner.
		{RoleOwner, "", false},
		{RoleOwner, "superuser", false},
	}
	for _, tt := range tests {
		if got := HasRole(tt.userRole, tt.minRole); got != tt.want {
			t.Errorf("HasRole(%q, %q) = %v, want %v", tt.userRole, tt.minRole, got, tt.want)
		}
	}
}

func TestValidAssignableRole(t *testing.T) {
	for _, role := range []string{RoleHost, RoleAdmin} {
		if !ValidAssignableRole(role) {
			t.Errorf("ValidAssignableRole(%q) = false, want true", role)
		}
	}
	for _, role := range []string{"", RoleOwner, "member", "OWNER"} {
		if ValidAssignableRole(role) {
			t.Errorf("ValidAssignableRole(%q) = true, want false", role)
		}
	}
}
