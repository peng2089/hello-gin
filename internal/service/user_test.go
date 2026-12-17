package service

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"hello-gin/internal/model"
)

type svcCtxKey struct{}

type mockRepo struct {
	lastCtx     context.Context
	users       map[string]*model.User
	createErr   error
	findErr     error
	existsErr   error
	createdUser *model.User
}

func newMockRepo() *mockRepo {
	return &mockRepo{users: map[string]*model.User{}}
}

func (m *mockRepo) Create(ctx context.Context, user *model.User) (int64, error) {
	m.lastCtx = ctx
	if m.createErr != nil {
		return 0, m.createErr
	}
	user.ID = int64(len(m.users) + 1)
	cp := *user
	m.users[user.Username] = &cp
	m.createdUser = user
	return user.ID, nil
}

func (m *mockRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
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

func (m *mockRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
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

func TestRegisterSuccess(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)
	user, err := svc.Register(context.Background(), RegisterParams{
		Username: "alice",
		Password: "123456",
		Email:    "alice@example.com",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if user.Username != "alice" || user.Email != "alice@example.com" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if user.Password == "123456" {
		t.Fatal("password must be hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("123456")); err != nil {
		t.Fatalf("password hash mismatch: %v", err)
	}
}

func TestRegisterValidation(t *testing.T) {
	svc := NewUserService(newMockRepo())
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
	repo.users["alice"] = &model.User{ID: 1, Username: "alice"}
	svc := NewUserService(repo)
	_, err := svc.Register(context.Background(), RegisterParams{Username: "alice", Password: "123456"})
	if !errors.Is(err, ErrUsernameExist) {
		t.Fatalf("want ErrUsernameExist, got %v", err)
	}
}

func TestRegisterRepoErrors(t *testing.T) {
	repo := newMockRepo()
	repo.existsErr = errors.New("db down")
	svc := NewUserService(repo)
	if _, err := svc.Register(context.Background(), RegisterParams{Username: "alice", Password: "123456"}); err == nil {
		t.Fatal("expected exists error")
	}

	repo = newMockRepo()
	repo.createErr = errors.New("insert failed")
	svc = NewUserService(repo)
	if _, err := svc.Register(context.Background(), RegisterParams{Username: "alice", Password: "123456"}); err == nil {
		t.Fatal("expected create error")
	}
}

func TestLogin(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)

	if _, err := svc.Login(context.Background(), "alice", "123456"); !errors.Is(err, ErrPasswordIncorrect) {
		t.Fatalf("want ErrPasswordIncorrect for missing user, got %v", err)
	}
	if _, err := svc.Login(context.Background(), "", "123456"); !errors.Is(err, ErrPasswordIncorrect) {
		t.Fatalf("want ErrPasswordIncorrect for empty input, got %v", err)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.MinCost)
	repo.users["alice"] = &model.User{ID: 1, Username: "alice", Password: string(hash)}

	if _, err := svc.Login(context.Background(), "alice", "wrong"); !errors.Is(err, ErrPasswordIncorrect) {
		t.Fatalf("want ErrPasswordIncorrect for wrong password, got %v", err)
	}
	user, err := svc.Login(context.Background(), "alice", "123456")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.Username != "alice" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestLoginRepoError(t *testing.T) {
	repo := newMockRepo()
	repo.findErr = errors.New("db down")
	svc := NewUserService(repo)
	if _, err := svc.Login(context.Background(), "alice", "123456"); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestServicePassesContextToRepository(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)
	ctx := context.WithValue(context.Background(), svcCtxKey{}, "trace")

	if _, err := svc.Register(ctx, RegisterParams{Username: "alice", Password: "123456"}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("register ctx not propagated to repository")
	}

	repo = newMockRepo()
	repo.users["alice"] = &model.User{ID: 1, Username: "alice", Password: string(mustHash(t, "123456"))}
	svc = NewUserService(repo)
	if _, err := svc.Login(ctx, "alice", "123456"); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("login ctx not propagated to repository")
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

func TestGetByID(t *testing.T) {
	repo := newMockRepo()
	repo.users["alice"] = &model.User{ID: 1, Username: "alice"}
	svc := NewUserService(repo)

	user, err := svc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if user.Username != "alice" {
		t.Fatalf("unexpected user: %+v", user)
	}

	if _, err := svc.GetByID(context.Background(), 99); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}

	repo.findErr = errors.New("db down")
	if _, err := svc.GetByID(context.Background(), 1); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestGetByIDPassesContext(t *testing.T) {
	repo := newMockRepo()
	repo.users["alice"] = &model.User{ID: 1, Username: "alice"}
	svc := NewUserService(repo)
	ctx := context.WithValue(context.Background(), svcCtxKey{}, "trace")
	if _, err := svc.GetByID(ctx, 1); err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if repo.lastCtx == nil || repo.lastCtx.Value(svcCtxKey{}) != "trace" {
		t.Fatal("ctx not propagated to repository")
	}
}
