package service

import "testing"

func TestCheckPermission_RoleMatrix(t *testing.T) {
	svc := &AuthService{}

	tests := []struct {
		name   string
		role   string
		action string
		want   bool
	}{
		{
			name:   "system_admin can create schools",
			role:   "system_admin",
			action: "create_school",
			want:   true,
		},
		{
			name:   "admin cannot create schools",
			role:   "admin",
			action: "create_school",
			want:   false,
		},
		{
			name:   "admin can create users",
			role:   "admin",
			action: "create_user",
			want:   true,
		},
		{
			name:   "accountant can allocate payment",
			role:   "accountant",
			action: "allocate_payment",
			want:   true,
		},
		{
			name:   "accountant cannot create users",
			role:   "accountant",
			action: "create_user",
			want:   false,
		},
		{
			name:   "viewer can view reports",
			role:   "viewer",
			action: "view_reports",
			want:   true,
		},
		{
			name:   "viewer cannot create charges",
			role:   "viewer",
			action: "create_charge",
			want:   false,
		},
		{
			name:   "unknown role denied",
			role:   "not_a_role",
			action: "view_reports",
			want:   false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := svc.CheckPermission(tt.role, tt.action)
			if got != tt.want {
				t.Fatalf("CheckPermission(%q, %q) = %v, want %v", tt.role, tt.action, got, tt.want)
			}
		})
	}
}

