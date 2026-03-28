package goqb

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

type scanUser struct {
	ID    int64  `db:"id"`
	Name  string `db:"name"`
	Email string `db:"email"`
}

type scanUserIgnored struct {
	ID    int64  `db:"id"`
	Name  string `db:"name"`
	Extra string // no db tag, should be ignored
}

type scanUserSkipped struct {
	ID   int64  `db:"id"`
	Name string `db:"-"` // explicitly skipped
}

func testScanDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT);
		INSERT INTO users (name, email) VALUES ('Alice', 'alice@test.com');
		INSERT INTO users (name, email) VALUES ('Bob', 'bob@test.com');
	`)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	return db
}

func TestScanRows(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id, name, email FROM users ORDER BY id")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var users []scanUser
	err = scanRows(rows, &users)
	if err != nil {
		t.Fatalf("scanRows: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2, got %d", len(users))
	}
	if users[0].Name != "Alice" {
		t.Errorf("expected Alice, got %s", users[0].Name)
	}
	if users[1].Email != "bob@test.com" {
		t.Errorf("expected bob@test.com, got %s", users[1].Email)
	}
}

func TestScanRowsPointerSlice(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id, name, email FROM users ORDER BY id")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var users []*scanUser
	err = scanRows(rows, &users)
	if err != nil {
		t.Fatalf("scanRows ptr: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2, got %d", len(users))
	}
	if users[0].Name != "Alice" {
		t.Errorf("expected Alice, got %s", users[0].Name)
	}
}

func TestScanRow(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id, name, email FROM users WHERE id = 1")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var user scanUser
	err = scanRow(rows, &user)
	if err != nil {
		t.Fatalf("scanRow: %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice, got %s", user.Name)
	}
}

func TestScanRowNoRows(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id, name, email FROM users WHERE id = 999")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var user scanUser
	err = scanRow(rows, &user)
	if err != sql.ErrNoRows {
		t.Errorf("expected ErrNoRows, got %v", err)
	}
}

func TestScanRowsMissingTag(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id, name, email FROM users WHERE id = 1")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var users []scanUserIgnored
	err = scanRows(rows, &users)
	if err != nil {
		t.Fatalf("scanRows ignored: %v", err)
	}
	// Extra field should remain zero
	if users[0].Extra != "" {
		t.Errorf("expected empty Extra, got %s", users[0].Extra)
	}
}

func TestScanRowsSkippedTag(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id, name FROM users WHERE id = 1")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var users []scanUserSkipped
	err = scanRows(rows, &users)
	if err != nil {
		t.Fatalf("scanRows skipped: %v", err)
	}
	// Name should be zero since tag is "-"
	if users[0].Name != "" {
		t.Errorf("expected empty Name with db:\"-\", got %s", users[0].Name)
	}
}

func TestScanRowsInvalidDest(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id FROM users")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var notASlice scanUser
	err = scanRows(rows, &notASlice)
	if err == nil {
		t.Error("expected error for non-slice dest")
	}
}

func TestScanRowInvalidDest(t *testing.T) {
	db := testScanDB(t)
	defer db.Close()

	rows, err := db.Query("SELECT id FROM users")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	var notAStruct string
	err = scanRow(rows, &notAStruct)
	if err == nil {
		t.Error("expected error for non-struct dest")
	}
}
