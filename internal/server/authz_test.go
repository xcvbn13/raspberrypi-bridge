package server

import "testing"

func ptr(s string) *string { return &s }

func TestAllowed(t *testing.T) {
	const me, other = "user-me", "user-other"
	cases := []struct {
		name     string
		u        User
		d        Device
		isMember bool
		want     bool
	}{
		{"admin sees all", User{ID: other, Role: "admin"}, Device{OwnerUserID: ptr(me)}, false, true},
		{"owner-user", User{ID: me, Role: "user"}, Device{OwnerUserID: ptr(me)}, false, true},
		{"other user denied", User{ID: other, Role: "user"}, Device{OwnerUserID: ptr(me)}, true, false},
		{"group member", User{ID: other, Role: "user"}, Device{OwnerGroupID: ptr("g1")}, true, true},
		{"group non-member denied", User{ID: other, Role: "user"}, Device{OwnerGroupID: ptr("g1")}, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := allowed(c.u, c.d, c.isMember); got != c.want {
				t.Fatalf("allowed() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestPassword(t *testing.T) {
	h := hashPassword("correct horse")
	if !verifyPassword(h, "correct horse") {
		t.Fatal("valid password rejected")
	}
	if verifyPassword(h, "wrong") {
		t.Fatal("wrong password accepted")
	}
}
