package dto

import (
	"encoding/json"
	"testing"

	"hello-gin/internal/model"
)

func TestNewUserResponse(t *testing.T) {
	if NewUserResponse(nil) != nil {
		t.Fatal("expected nil for nil user")
	}
	u := &model.User{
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
