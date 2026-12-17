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
	u := &user.User{ID: 1, Username: "alice", Password: "secret-hash", Email: "a@example.com", CreatedAt: 10, UpdatedAt: 20}
	resp := NewUserResponse(u)
	if resp.ID != 1 || resp.Username != "alice" || resp.UpdatedAt != 20 {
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
}

func TestNewListResponse(t *testing.T) {
	resp := NewListResponse(nil, 0, 20, 0)
	if resp.Items == nil || len(resp.Items) != 0 || resp.Total != 0 || resp.Limit != 20 || resp.Offset != 0 {
		t.Fatalf("empty list should be []: %+v", resp)
	}
	resp = NewListResponse([]*user.User{{ID: 1, Username: "alice"}}, 5, 10, 5)
	if len(resp.Items) != 1 || resp.Total != 5 || resp.Items[0].Username != "alice" || resp.Limit != 10 || resp.Offset != 5 {
		t.Fatalf("unexpected list response: %+v", resp)
	}
}
