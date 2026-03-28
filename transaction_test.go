package goqb

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func txTestDB(t *testing.T) *DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	_, err = sqlDB.Exec(`CREATE TABLE accounts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		balance INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))
}

func TestTransactionCommit(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	tx, err := qb.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	_, err = tx.Table("accounts").Insert(map[string]interface{}{
		"name": "Alice", "balance": 1000,
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("commit: %v", err)
	}

	// Verify outside transaction
	var acct struct {
		ID      int64  `db:"id"`
		Name    string `db:"name"`
		Balance int    `db:"balance"`
	}
	_, err = qb.Table("accounts").Where("name = ?", "Alice").First(&acct)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if acct.Balance != 1000 {
		t.Errorf("expected 1000, got %d", acct.Balance)
	}
}

func TestTransactionRollback(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	// Insert first
	_, _ = qb.Table("accounts").Insert(map[string]interface{}{
		"name": "Bob", "balance": 500,
	})

	tx, _ := qb.Begin()
	_, _ = tx.Table("accounts").Update(map[string]interface{}{
		"balance": 0,
	})
	_ = tx.Rollback()

	// Balance should still be 500
	var acct struct {
		Balance int `db:"balance"`
	}
	_, _ = qb.Table("accounts").Where("name = ?", "Bob").First(&acct)
	if acct.Balance != 500 {
		t.Errorf("expected 500 after rollback, got %d", acct.Balance)
	}
}

func TestTransactionHelper(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Table("accounts").Insert(map[string]interface{}{
			"name": "Charlie", "balance": 2000,
		})
		return err
	})
	if err != nil {
		t.Fatalf("transaction: %v", err)
	}

	count, err := qb.Table("accounts").Where("name = ?", "Charlie").Count()
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1, got %d", count)
	}
}

func TestTransactionHelperRollback(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	myErr := errors.New("something went wrong")
	err := qb.Transaction(func(tx *Tx) error {
		_, _ = tx.Table("accounts").Insert(map[string]interface{}{
			"name": "Doomed", "balance": 999,
		})
		return myErr
	})
	if err != myErr {
		t.Errorf("expected myErr, got %v", err)
	}

	count, _ := qb.Table("accounts").Where("name = ?", "Doomed").Count()
	if count != 0 {
		t.Errorf("expected 0 after rollback, got %d", count)
	}
}

func TestTransactionMultipleOps(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	// Seed
	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "Alice", "balance": 1000})
	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "Bob", "balance": 500})

	// Transfer within transaction
	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Table("accounts").Where("name = ?", "Alice").Update(map[string]interface{}{
			"balance": 800,
		})
		if err != nil {
			return err
		}
		_, err = tx.Table("accounts").Where("name = ?", "Bob").Update(map[string]interface{}{
			"balance": 700,
		})
		return err
	})
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}

	type Acct struct {
		Name    string `db:"name"`
		Balance int    `db:"balance"`
	}

	var alice Acct
	_, _ = qb.Table("accounts").Where("name = ?", "Alice").First(&alice)
	if alice.Balance != 800 {
		t.Errorf("Alice: expected 800, got %d", alice.Balance)
	}

	var bob Acct
	_, _ = qb.Table("accounts").Where("name = ?", "Bob").First(&bob)
	if bob.Balance != 700 {
		t.Errorf("Bob: expected 700, got %d", bob.Balance)
	}
}

func TestTxGet(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "Alice", "balance": 100})

	err := qb.Transaction(func(tx *Tx) error {
		type Acct struct {
			Name    string `db:"name"`
			Balance int    `db:"balance"`
		}
		var accts []Acct
		if _, err := tx.Table("accounts").Get(&accts); err != nil {
			return err
		}
		if len(accts) != 1 {
			t.Errorf("expected 1, got %d", len(accts))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("tx get: %v", err)
	}
}

func TestTxDelete(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "ToDelete", "balance": 0})

	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Table("accounts").Where("name = ?", "ToDelete").Delete()
		return err
	})
	if err != nil {
		t.Fatalf("tx delete: %v", err)
	}

	count, _ := qb.Table("accounts").Where("name = ?", "ToDelete").Count()
	if count != 0 {
		t.Errorf("expected 0, got %d", count)
	}
}

func TestTxRawExec(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Raw("INSERT INTO accounts (name, balance) VALUES (?, ?)", "RawUser", 42).Exec()
		return err
	})
	if err != nil {
		t.Fatalf("tx raw exec: %v", err)
	}

	var acct struct {
		Name    string `db:"name"`
		Balance int    `db:"balance"`
	}
	_, _ = qb.Table("accounts").Where("name = ?", "RawUser").First(&acct)
	if acct.Balance != 42 {
		t.Errorf("expected 42, got %d", acct.Balance)
	}
}

func TestTxRawFirst(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "QueryMe", "balance": 77})

	var acct struct {
		Name    string `db:"name"`
		Balance int    `db:"balance"`
	}
	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Raw("SELECT * FROM accounts WHERE name = ?", "QueryMe").First(&acct)
		return err
	})
	if err != nil {
		t.Fatalf("tx raw first: %v", err)
	}
	if acct.Balance != 77 {
		t.Errorf("expected 77, got %d", acct.Balance)
	}
}

func TestTxRawScan(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "A", "balance": 10})
	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "B", "balance": 20})

	type Acct struct {
		Name    string `db:"name"`
		Balance int    `db:"balance"`
	}
	var accts []Acct
	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Raw("SELECT * FROM accounts ORDER BY name").Scan(&accts)
		return err
	})
	if err != nil {
		t.Fatalf("tx raw scan: %v", err)
	}
	if len(accts) != 2 {
		t.Errorf("expected 2, got %d", len(accts))
	}
}

func TestTxBulkInsert(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Table("accounts").BulkInsert([]map[string]interface{}{
			{"name": "X", "balance": 1},
			{"name": "Y", "balance": 2},
		})
		return err
	})
	if err != nil {
		t.Fatalf("tx bulk insert: %v", err)
	}

	count, _ := qb.Table("accounts").Count()
	if count != 2 {
		t.Errorf("expected 2, got %d", count)
	}
}

func TestTxExec(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()
	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "E", "balance": 1})

	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Table("accounts").Where("name = ?", "E").Exec()
		return err
	})
	if err != nil {
		t.Fatalf("tx exec: %v", err)
	}
}

func TestTxFirst(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()
	_, _ = qb.Table("accounts").Insert(map[string]interface{}{"name": "F", "balance": 99})

	var acct struct {
		Name    string `db:"name"`
		Balance int    `db:"balance"`
	}
	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Table("accounts").Where("name = ?", "F").First(&acct)
		return err
	})
	if err != nil {
		t.Fatalf("tx first: %v", err)
	}
	if acct.Balance != 99 {
		t.Errorf("expected 99, got %d", acct.Balance)
	}
}

func TestTransactionPanicRecovery(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic to propagate")
		}
	}()

	_ = qb.Transaction(func(tx *Tx) error {
		_, _ = tx.Table("accounts").Insert(map[string]interface{}{"name": "panic", "balance": 1})
		panic("test panic")
	})
}

func TestBeginCtx(t *testing.T) {
	qb := txTestDB(t)
	defer qb.Close()

	ctx := context.Background()
	tx, err := qb.BeginCtx(ctx)
	if err != nil {
		t.Fatalf("begin ctx: %v", err)
	}
	_ = tx.Rollback()
}
