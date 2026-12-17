package main

import "testing"

// тестик бонусом
func TestUserPermissions(t *testing.T) {
	testCases := []struct {
		user            User
		wantUsername    string
		wantRole        string
		wantPermissions map[string]bool
	}{
		{
			user:         NewBasicUser("Alex"),
			wantUsername: "Alex",
			wantRole:     "BasicUser",
			wantPermissions: map[string]bool{
				"read":         true,
				"edit":         false,
				"ban_user":     false,
				"delete":       false,
				"manage_roles": false,
			},
		},
		{
			user:         NewModerator("Ivan"),
			wantUsername: "Ivan",
			wantRole:     "Moderator",
			wantPermissions: map[string]bool{
				"read":         true,
				"edit":         true,
				"ban_user":     true,
				"delete":       false,
				"manage_roles": false,
			},
		},
		{
			user:         NewAdmin("Egor"),
			wantUsername: "Egor",
			wantRole:     "Admin",
			wantPermissions: map[string]bool{
				"read":         true,
				"edit":         true,
				"ban_user":     true,
				"delete":       true,
				"manage_roles": true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.wantRole, func(t *testing.T) {
			if got := tc.user.GetUsername(); got != tc.wantUsername {
				t.Errorf("имя пользователя: получили %q, ожидали %q",
					got, tc.wantUsername)
			}
			if got := tc.user.GetRole(); got != tc.wantRole {
				t.Errorf("роль: получили %q, ожидали %q",
					got, tc.wantRole)
			}
			for permission, want := range tc.wantPermissions {
				if got := tc.user.HasPermission(permission); got != want {
					t.Errorf("разрешение %q: получили %t, ожидали %t",
						permission, got, want)
				}
			}
		})
	}
}
