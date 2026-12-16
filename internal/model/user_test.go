package model

import "testing"

func TestUserFields(t *testing.T) {
	u := User{ID: 1, Username: "alice", Password: "p", Email: "e", CreatedAt: 10, UpdatedAt: 20}
	if u.ID != 1 || u.Username != "alice" || u.Password != "p" || u.Email != "e" || u.CreatedAt != 10 || u.UpdatedAt != 20 {
		t.Fatalf("unexpected user: %+v", u)
	}
}
