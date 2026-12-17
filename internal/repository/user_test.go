package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"hello-gin/internal/model"
)

// ---- 轻量 fake driver，用于在不依赖真实 MySQL 的情况下验证 SQL 与扫描逻辑 ----

var driverSeq atomic.Int64

type fakeDriver struct{}

func (fakeDriver) Open(name string) (driver.Conn, error) { return &fakeConn{}, nil }

type fakeConn struct{}

func (c *fakeConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeConn) Close() error              { return nil }
func (c *fakeConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }

type fakeResult struct {
	lastID int64
}

func (r fakeResult) LastInsertId() (int64, error) { return r.lastID, nil }
func (r fakeResult) RowsAffected() (int64, error) { return 1, nil }

type fakeRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

// fakeDB 封装可注入行为的连接
type fakeDB struct {
	db *sql.DB
}

func newFakeDB(t *testing.T, execFn func(string, []driver.NamedValue) (driver.Result, error), queryFn func(string, []driver.NamedValue) (driver.Rows, error)) *fakeDB {
	t.Helper()
	drv := &funcDriver{driver: fakeDriver{}, execFn: execFn, queryFn: queryFn}
	name := fmt.Sprintf("fake_%d", driverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &fakeDB{db: db}
}

type funcDriver struct {
	driver  driver.Driver
	execFn  func(string, []driver.NamedValue) (driver.Result, error)
	queryFn func(string, []driver.NamedValue) (driver.Rows, error)
}

func (d *funcDriver) Open(name string) (driver.Conn, error) {
	c, err := d.driver.Open(name)
	if err != nil {
		return nil, err
	}
	return &funcConn{Conn: c, execFn: d.execFn, queryFn: d.queryFn}, nil
}

type funcConn struct {
	driver.Conn
	execFn  func(string, []driver.NamedValue) (driver.Result, error)
	queryFn func(string, []driver.NamedValue) (driver.Rows, error)
}

func (c *funcConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return c.execFn(query, args)
}

func (c *funcConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	return c.queryFn(query, args)
}

func TestCreate(t *testing.T) {
	var gotQuery string
	var gotArgs []driver.NamedValue
	f := newFakeDB(t,
		func(q string, args []driver.NamedValue) (driver.Result, error) {
			gotQuery, gotArgs = q, args
			return fakeResult{lastID: 5}, nil
		},
		nil,
	)
	repo := NewUserRepository(f.db, "tbl_")
	user := &model.User{Username: "alice", Password: "hash", Email: "a@example.com"}
	id, err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id != 5 {
		t.Fatalf("want id 5, got %d", id)
	}
	if !strings.Contains(gotQuery, "`tbl_user`") || !strings.Contains(gotQuery, "INSERT INTO") {
		t.Fatalf("unexpected query: %s", gotQuery)
	}
	if len(gotArgs) != 5 || gotArgs[0].Value != "alice" || gotArgs[1].Value != "hash" || gotArgs[2].Value != "a@example.com" {
		t.Fatalf("unexpected args: %+v", gotArgs)
	}
	if user.CreatedAt == 0 || user.UpdatedAt == 0 {
		t.Fatalf("timestamps should be set: %+v", user)
	}
}

func TestCreateExecError(t *testing.T) {
	f := newFakeDB(t, func(string, []driver.NamedValue) (driver.Result, error) {
		return nil, errors.New("exec failed")
	}, nil)
	repo := NewUserRepository(f.db, "")
	if _, err := repo.Create(context.Background(), &model.User{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestFindByUsernameFound(t *testing.T) {
	var gotQuery string
	f := newFakeDB(t, nil, func(q string, args []driver.NamedValue) (driver.Rows, error) {
		gotQuery = q
		return &fakeRows{
			cols: []string{"id", "username", "password", "email", "created_at", "updated_at"},
			data: [][]driver.Value{{int64(3), "alice", "hash", "a@example.com", int64(100), int64(200)}},
		}, nil
	})
	repo := NewUserRepository(f.db, "tp_")
	u, err := repo.FindByUsername(context.Background(), "alice")
	if err != nil {
		t.Fatalf("FindByUsername: %v", err)
	}
	if u == nil || u.ID != 3 || u.Username != "alice" || u.Password != "hash" || u.CreatedAt != 100 || u.UpdatedAt != 200 {
		t.Fatalf("unexpected user: %+v", u)
	}
	if !strings.Contains(gotQuery, "`tp_user`") {
		t.Fatalf("unexpected query: %s", gotQuery)
	}
}

func TestFindByUsernameNotFound(t *testing.T) {
	f := newFakeDB(t, nil, func(string, []driver.NamedValue) (driver.Rows, error) {
		return &fakeRows{cols: []string{"id", "username", "password", "email", "created_at", "updated_at"}}, nil
	})
	repo := NewUserRepository(f.db, "")
	u, err := repo.FindByUsername(context.Background(), "nobody")
	if err != nil || u != nil {
		t.Fatalf("want nil,nil; got %+v %v", u, err)
	}
}

func TestFindByUsernameQueryError(t *testing.T) {
	f := newFakeDB(t, nil, func(string, []driver.NamedValue) (driver.Rows, error) {
		return nil, errors.New("query failed")
	})
	repo := NewUserRepository(f.db, "")
	if _, err := repo.FindByUsername(context.Background(), "alice"); err == nil {
		t.Fatal("expected error")
	}
}

func TestExistsByUsername(t *testing.T) {
	for _, tc := range []struct {
		count int64
		want  bool
	}{
		{1, true},
		{0, false},
	} {
		count := tc.count
		f := newFakeDB(t, nil, func(q string, args []driver.NamedValue) (driver.Rows, error) {
			if !strings.Contains(q, "SELECT COUNT(*)") {
				t.Fatalf("unexpected query: %s", q)
			}
			return &fakeRows{cols: []string{"count"}, data: [][]driver.Value{{count}}}, nil
		})
		repo := NewUserRepository(f.db, "p_")
		got, err := repo.ExistsByUsername(context.Background(), "alice")
		if err != nil {
			t.Fatalf("ExistsByUsername: %v", err)
		}
		if got != tc.want {
			t.Fatalf("count %d: want %v, got %v", count, tc.want, got)
		}
	}
}

func TestExistsByUsernameQueryError(t *testing.T) {
	f := newFakeDB(t, nil, func(string, []driver.NamedValue) (driver.Rows, error) {
		return nil, errors.New("query failed")
	})
	repo := NewUserRepository(f.db, "")
	if _, err := repo.ExistsByUsername(context.Background(), "alice"); err == nil {
		t.Fatal("expected error")
	}
}

func TestFindByIDFound(t *testing.T) {
	var gotQuery string
	var gotArgs []driver.NamedValue
	f := newFakeDB(t, nil, func(q string, args []driver.NamedValue) (driver.Rows, error) {
		gotQuery, gotArgs = q, args
		return &fakeRows{
			cols: []string{"id", "username", "password", "email", "created_at", "updated_at"},
			data: [][]driver.Value{{int64(9), "alice", "hash", "a@example.com", int64(100), int64(200)}},
		}, nil
	})
	repo := NewUserRepository(f.db, "tp_")
	u, err := repo.FindByID(context.Background(), 9)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if u == nil || u.ID != 9 || u.Username != "alice" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if !strings.Contains(gotQuery, "`tp_user`") || !strings.Contains(gotQuery, "WHERE id = ?") {
		t.Fatalf("unexpected query: %s", gotQuery)
	}
	if len(gotArgs) != 1 || gotArgs[0].Value != int64(9) {
		t.Fatalf("unexpected args: %+v", gotArgs)
	}
}

func TestFindByIDNotFoundAndError(t *testing.T) {
	f := newFakeDB(t, nil, func(string, []driver.NamedValue) (driver.Rows, error) {
		return &fakeRows{cols: []string{"id", "username", "password", "email", "created_at", "updated_at"}}, nil
	})
	repo := NewUserRepository(f.db, "")
	if u, err := repo.FindByID(context.Background(), 1); err != nil || u != nil {
		t.Fatalf("want nil,nil; got %+v %v", u, err)
	}

	f = newFakeDB(t, nil, func(string, []driver.NamedValue) (driver.Rows, error) {
		return nil, errors.New("query failed")
	})
	repo = NewUserRepository(f.db, "")
	if _, err := repo.FindByID(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}
