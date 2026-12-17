package persistence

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

	"hello-gin/internal/domain/user"
)

var driverSeq atomic.Int64

type fakeDriver struct{}

func (fakeDriver) Open(name string) (driver.Conn, error) { return &fakeConn{}, nil }

type fakeConn struct{}

func (c *fakeConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeConn) Close() error              { return nil }
func (c *fakeConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }

type fakeResult struct{ lastID int64 }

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

type fakeDB struct{ db *sql.DB }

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
	u := &user.User{Username: "alice", Password: "hash", Email: "a@example.com"}
	id, err := repo.Create(context.Background(), u)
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
	if u.CreatedAt == 0 || u.UpdatedAt == 0 {
		t.Fatalf("timestamps should be set: %+v", u)
	}
}

func TestCreateExecError(t *testing.T) {
	f := newFakeDB(t, func(string, []driver.NamedValue) (driver.Result, error) {
		return nil, errors.New("exec failed")
	}, nil)
	repo := NewUserRepository(f.db, "")
	if _, err := repo.Create(context.Background(), &user.User{}); err == nil {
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

func TestFindByID(t *testing.T) {
	f := newFakeDB(t, nil, func(q string, args []driver.NamedValue) (driver.Rows, error) {
		if !strings.Contains(q, "WHERE id = ?") {
			t.Fatalf("unexpected query: %s", q)
		}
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
}

func TestFindByIDNotFound(t *testing.T) {
	f := newFakeDB(t, nil, func(string, []driver.NamedValue) (driver.Rows, error) {
		return &fakeRows{cols: []string{"id", "username", "password", "email", "created_at", "updated_at"}}, nil
	})
	repo := NewUserRepository(f.db, "")
	if u, err := repo.FindByID(context.Background(), 1); err != nil || u != nil {
		t.Fatalf("want nil,nil; got %+v %v", u, err)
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

func TestListAndCount(t *testing.T) {
	var listQuery string
	var listArgs []driver.NamedValue
	f := newFakeDB(t, nil, func(q string, args []driver.NamedValue) (driver.Rows, error) {
		if strings.Contains(q, "COUNT(*)") {
			return &fakeRows{cols: []string{"total"}, data: [][]driver.Value{{int64(2)}}}, nil
		}
		listQuery, listArgs = q, args
		return &fakeRows{
			cols: []string{"id", "username", "password", "email", "created_at", "updated_at"},
			data: [][]driver.Value{
				{int64(2), "bob", "h", "", int64(10), int64(20)},
				{int64(1), "alice", "h", "", int64(10), int64(20)},
			},
		}, nil
	})
	repo := NewUserRepository(f.db, "tp_")

	list, err := repo.List(context.Background(), 10, 5)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 || list[0].Username != "bob" {
		t.Fatalf("unexpected list: %+v", list)
	}
	if !strings.Contains(listQuery, "ORDER BY id DESC LIMIT ? OFFSET ?") || !strings.Contains(listQuery, "`tp_user`") {
		t.Fatalf("unexpected query: %s", listQuery)
	}
	if len(listArgs) != 2 || listArgs[0].Value != int64(10) || listArgs[1].Value != int64(5) {
		t.Fatalf("unexpected args: %+v", listArgs)
	}

	total, err := repo.Count(context.Background())
	if err != nil || total != 2 {
		t.Fatalf("Count: %d %v", total, err)
	}
}

func TestListAndCountErrors(t *testing.T) {
	f := newFakeDB(t, nil, func(q string, args []driver.NamedValue) (driver.Rows, error) {
		if strings.Contains(q, "COUNT(*)") {
			return nil, errors.New("count failed")
		}
		return nil, errors.New("list failed")
	})
	repo := NewUserRepository(f.db, "")
	if _, err := repo.List(context.Background(), 10, 0); err == nil {
		t.Fatal("expected list error")
	}
	if _, err := repo.Count(context.Background()); err == nil {
		t.Fatal("expected count error")
	}
}
