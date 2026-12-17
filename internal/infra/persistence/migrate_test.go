package persistence

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
)

var seq atomic.Int64

type testDriver struct {
	execFn func(string) error
}

func (d *testDriver) Open(string) (driver.Conn, error) { return &testConn{execFn: d.execFn}, nil }

type testConn struct{ execFn func(string) error }

func (c *testConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *testConn) Close() error                        { return nil }
func (c *testConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }
func (c *testConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.execFn(query); err != nil {
		return nil, err
	}
	return driver.RowsAffected(0), nil
}

func openTestDB(t *testing.T, execFn func(string) error) *sql.DB {
	t.Helper()
	name := fmt.Sprintf("migrate_fake_%d", seq.Add(1))
	sql.Register(name, &testDriver{execFn: execFn})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestMigrate(t *testing.T) {
	var queries []string
	db := openTestDB(t, func(q string) error {
		queries = append(queries, q)
		return nil
	})
	if err := Migrate(db, "tbl_"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if len(queries) == 0 {
		t.Fatal("expected create table statement")
	}
	if !strings.Contains(queries[0], "`tbl_user`") || !strings.Contains(queries[0], "CREATE TABLE IF NOT EXISTS") {
		t.Fatalf("unexpected query: %s", queries[0])
	}
}

func TestMigrateError(t *testing.T) {
	db := openTestDB(t, func(string) error { return errors.New("ddl failed") })
	if err := Migrate(db, ""); err == nil {
		t.Fatal("expected error")
	}
}
