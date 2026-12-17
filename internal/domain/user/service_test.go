package user

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

type svcCtxKey struct{}

type mockRepo struct {
	lastCtx     context.Context
	users       map[string]*User
	createErr   error
	findErr     error
	existsErr   error
	listErr     error
	countErr    error
	createdUser *User
}

func newMockRepo() *mockRepo {
	return &mockRepo{users: map[string]*User{}}
}

func (m *mockRepo) Create(ctx context.Context, u *User) (int64, error) {
	m.lastCtx = ctx
	if m.createErr != nil {
		return 0, m.createErr
	}
	u.ID = int64(len(m.users) + 1)
	cp := *u
	m.users[u.Username] = &cp
	m.createdUser = u
	return u.ID, nil
}

func (m *mockRepo) FindByUsername(ctx context.Context, username string) (*User, error) {
	m.lastCtx = ctx
	if m.findErr != nil {
		return nil, m.findErr
	}
	u, ok := m.users[username]
	if !ok {
		return nil, nil
	}
	cp := *u
	return &cp, nil
}

func (m *mockRepo) FindByID(ctx context.Context, id int64) (*User, error) {
	m.lastCtx = ctx
	if m.findErr != nil {
		return nil, m.findErr
	}
	for _, u := range m.users {
		if u.ID == id {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	m.lastCtx = ctx
	if m.existsErr != nil {
		return false, m.existsErr
	}
	_, ok := m.users[username]
	return ok, nil
}

func (m *mockRepo) List(ctx context.Context, limit, offset int) ([]*User, error) {
	m.lastCtx = ctx
	if m.listErr != nil {
		return nil, m.listErr
	}
	var out []*User
	for _, u := range m.users {
		cp := *u
		out = append(out, &cp)
	}
	return out, nil
}

func (m *mockRepo) Count(ctx context.Context) (int64, error) {
	m.lastCtx = ctx
	if m.countErr != nil {
		return 0, m.countErr
	}
	return int64(len(m.users)), nil
}

func TestRegisterSuccess(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	u, err := svc.Register(context.Background(), RegisterParams{
		Username: "alice",
		Password: "123456",
		Email:    "alice@example.com",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.Username != "alice" || u.Email != "alice@example.com" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if u.Password == "123456" {
		t.Fatal("password must be hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte("123456")); err != nil {
		t.Fatalf("password hash mismatch: %v", err)
	}
}

func TestRegisterValidation(t *testing.T) {
	svc := NewService(newMockRepo())
	cases := []struct {
		name string
		p    RegisterParams
		want error
	}{
		{"empty username", RegisterParams{Username: "", Password: "123456"}, nil},
		{"short username", RegisterParams{Username: "ab", Password: "123456"}, ErrInvalidUsername},
		{"long username", RegisterParams{Username: string(make([]byte, 33)), Password: "123456"}, ErrInvalidUsername},
		{"empty password", RegisterParams{Username: "alice", Password: ""}, nil},
		{"short password", RegisterParams{Username: "alice", Password: "123"}, ErrInvalidPassword},
		{"invalid email", RegisterParams{Username: "alice", Password: "123456", Email: "bad"}, ErrInvalidEmail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Register(context.Background(), tc.p)
			if err == nil {
				t.Fatal("expected error")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
}

func TestRegisterDuplicateUsername(t *testing.T) {
	repo := newMockRepo()
	repo.users["alice"] = &User{ID: 1, Username: "alice"}
	svc := NewService(repo)
	_, err := svc.Register(context.Background(), RegisterParams{Username: "alice", Password: "123456"})
	if !errors.Is(err, ErrUsernameExist) {
		t.Fatalf("want ErrUsernameExist, got %v", err)
	}
}

func TestRegisterRepoErrors(t *testing.T) {
	repo := newMockRepo()
	repo.existsErr = errors.New("db down")
	svc := NewService(repo)
	if _, err := svc.Register(context.Background(), RegisterParams{Username: "alice", Password: "123456"}); err == nil {
		t.Fatal("expected exists error")
	}

	repo = newMockRepo()
	repo.createErr = errors.New("insert failed")
	svc = NewService(repo)
	if _, err := svc.Register(context.Background(), RegisterParams{Username: "alice", Password: "123456"}); err == nil {
		t.Fatal("expected create error")
	}
}

func TestLogin(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	if _, err := svc.Login(context.Background(), "alice", "123456"); !errors.Is(err, ErrPasswordIncorrect) {
		t.Fatalf("want ErrPasswordIncorrect for missing user, got %v", err)
	}
	if _, err := svc.Login(context.Background(), "", "123456"); !errors.Is(err, ErrPasswordIncorrect) {
		t.Fatalf("want ErrPasswordIncorrect for empty input, got %v", err)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.MinCost)
	repo.users["alice"] = &User{ID: 1, Username: "alice", Password: string(hash)}

	if _, err := svc.Login(context.Background(), "alice", "wrong"); !errors.Is(err, ErrPasswordIncorrect) {
		t.Fatalf("want ErrPasswordIncorrect for wrong password, got %v", err)
	}
	u, err := svc.Login(context.Background(), "alice", "123456")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if u.Username != "alice" {
		t.Fatalf("unexpected user: %+v", u)
	}
}

func TestLoginRepoError(t *testing.T) {
	repo := newMockRepo()
	repo.findErr = errors.New("db down")
	svc := NewService(repo)
	if _, err := svc.Login(context.Background(), "alice", "123456"); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestGetByID(t *testing.T) {
	repo := newMockRepo()
	repo.users["alice"] = &User{ID: 1, Username: "alice"}
	svc := NewService(repo)

	u, err := svc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if u.Username != "alice" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if _, err := svc.GetByID(context.Background(), 99); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}

	repo.findErr = errors.New("db down")
	if _, err := svc.GetByID(context.Background(), 1); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestList(t *testing.T) {
	repo := newMockRepo()
	repo.users["alice"] = &User{ID: 1, Username: "alice"}
	svc := NewService(repo)

	items, total, err := svc.List(context.Background(), 0, -1)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("unexpected list: items=%d total=%d", len(items), total)
	}

	repo.countErr = errors.New("count failed")
	if _, _, err := svc.List(context.Background(), 10, 0); err == nil {
		t.Fatal("expected count error")
	}
	repo.countErr = nil
	repo.listErr = errors.New("list failed")
	if _, _, err := svc.List(context.Background(), 10, 0); err == nil {
		t.Fatal("expected list error")
	}
}

func TestServicePassesContextToRepository(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.WithValue(context.Background(), svcCtxKey{}, "trace")

	if _, err := svc.Register(ctx, RegisterParams{Username: "alice", Password: "123456"}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("register ctx not propagated to repository")
	}

	repo = newMockRepo()
	repo.users["alice"] = &User{ID: 1, Username: "alice", Password: string(mustHash(t, "123456"))}
	svc = NewService(repo)
	if _, err := svc.Login(ctx, "alice", "123456"); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("login ctx not propagated to repository")
	}

	repo.lastCtx = nil
	if _, err := svc.GetByID(ctx, 1); err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("profile ctx not propagated to repository")
	}

	repo.lastCtx = nil
	if _, _, err := svc.List(ctx, 10, 0); err != nil {
		t.Fatalf("List: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("list ctx not propagated to repository")
	}
}

func mustHash(t *testing.T, pwd string) []byte {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}
