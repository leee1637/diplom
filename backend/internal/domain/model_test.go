package domain

import "testing"

func TestRoleValidTable(t *testing.T) {
	cases := []struct {
		name string
		role Role
		want bool
	}{{"employee", RoleEmployee, true}, {"specialist", RoleSpecialist, true}, {"manager", RoleManager, true}, {"admin", RoleAdmin, true}, {"unknown", Role("owner"), false}, {"empty", Role(""), false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.role.Valid(); got != tc.want {
				t.Fatalf("Valid()=%v want %v", got, tc.want)
			}
		})
	}
}
