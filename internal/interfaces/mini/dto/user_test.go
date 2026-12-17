package dto

import (
	"encoding/json"
	"testing"

	"hello-gin/internal/domain/user"
)

func TestNewUserResponse(t *testing.T) {
	if NewUserResponse(nil) != nil {
		t.Fatal("expected nil for nil user")
	}
	u := &user.User{
		ID:        1,
		Username:  "alice",
		Password:  "secret-hash",
		Email:     "a@example.com",
		CreatedAt: 1700000000,
		UpdatedAt: 1700000001,
	}
	resp := NewUserResponse(u)
	if resp.ID != 1 || resp.Username != "alice" || resp.Email != "a@example.com" || resp.CreatedAt != 1700000000 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["password"]; ok {
		t.Fatal("password must not be serialized")
	}
	if _, ok := m["updated_at"]; ok {
		t.Fatal("updated_at must not be serialized")
	}
	if m["created_at"].(float64) != 1700000000 {
		t.Fatalf("unexpected created_at: %v", m["created_at"])
	}
}

func TestNewLoginResponse(t *testing.T) {
	resp := NewLoginResponse("tk", 1700000000, &user.User{ID: 2, Username: "alice"})
	if resp.Token != "tk" || resp.ExpiresAt != 1700000000 || resp.User == nil || resp.User.ID != 2 {
		t.Fatalf("unexpected login response: %+v", resp)
	}
	if NewLoginResponse("tk", 0, nil).User != nil {
		t.Fatal("nil user should map to nil UserResponse")
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["user"].(map[string]any); !ok {
		t.Fatalf("user should be nested object: %+v", m)
	}
}
