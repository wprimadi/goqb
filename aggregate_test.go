package goqb

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func phase7TestDB(t *testing.T) *DB {
	t.Helper()
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	_, _ = sqlDB.Exec(`CREATE TABLE products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		qty INTEGER NOT NULL DEFAULT 0
	)`)
	qb := New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))
	// Seed data
	for _, p := range []map[string]interface{}{
		{"name": "Apple", "price": 1.50, "qty": 100},
		{"name": "Banana", "price": 0.75, "qty": 200},
		{"name": "Cherry", "price": 3.00, "qty": 50},
		{"name": "Date", "price": 5.00, "qty": 30},
		{"name": "Elderberry", "price": 8.00, "qty": 10},
	} {
		_, _ = qb.Table("products").Insert(p)
	}
	return qb
}

// --- Aggregation tests ---

func TestSum(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	sum, err := qb.Table("products").Sum("price")
	if err != nil {
		t.Fatalf("sum: %v", err)
	}
	// 1.50 + 0.75 + 3.00 + 5.00 + 8.00 = 18.25
	if sum != 18.25 {
		t.Errorf("expected 18.25, got %f", sum)
	}
}

func TestSumWithWhere(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	sum, err := qb.Table("products").Where("price > ?", 2.0).Sum("price")
	if err != nil {
		t.Fatalf("sum: %v", err)
	}
	// 3.00 + 5.00 + 8.00 = 16.00
	if sum != 16.0 {
		t.Errorf("expected 16.0, got %f", sum)
	}
}

func TestAvg(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	avg, err := qb.Table("products").Avg("price")
	if err != nil {
		t.Fatalf("avg: %v", err)
	}
	// 18.25 / 5 = 3.65
	if avg != 3.65 {
		t.Errorf("expected 3.65, got %f", avg)
	}
}

func TestMin(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	min, err := qb.Table("products").Min("price")
	if err != nil {
		t.Fatalf("min: %v", err)
	}
	if min != 0.75 {
		t.Errorf("expected 0.75, got %f", min)
	}
}

func TestMax(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	max, err := qb.Table("products").Max("price")
	if err != nil {
		t.Fatalf("max: %v", err)
	}
	if max != 8.0 {
		t.Errorf("expected 8.0, got %f", max)
	}
}

func TestSumEmptyTable(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE empty_tbl (id INTEGER PRIMARY KEY, val REAL)")
	qb := New(sqlDB, WithDialect(DialectSQLite))

	sum, err := qb.Table("empty_tbl").Sum("val")
	if err != nil {
		t.Fatalf("sum empty: %v", err)
	}
	if sum != 0 {
		t.Errorf("expected 0 for empty table, got %f", sum)
	}
}

// --- UpdateBatch tests ---

func TestUpdateBatch(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	affected, err := qb.Table("products").UpdateBatch([]map[string]interface{}{
		{"id": 1, "name": "Apple Updated", "price": 2.00},
		{"id": 2, "name": "Banana Updated"},
	}, "id")
	if err != nil {
		t.Fatalf("update batch: %v", err)
	}
	if affected != 2 {
		t.Errorf("expected 2 affected, got %d", affected)
	}

	// Verify
	type Product struct {
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}
	var p Product
	_, _ = qb.Table("products").Where("id = ?", 1).First(&p)
	if p.Name != "Apple Updated" || p.Price != 2.00 {
		t.Errorf("unexpected: %+v", p)
	}
}

func TestUpdateBatchEmpty(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	_, err := qb.Table("products").UpdateBatch(nil, "id")
	if !errors.Is(err, ErrEmptyData) {
		t.Errorf("expected ErrEmptyData, got %v", err)
	}
}

func TestUpdateBatchMissingMatchCol(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	_, err := qb.Table("products").UpdateBatch([]map[string]interface{}{
		{"name": "no id"},
	}, "id")
	if err == nil {
		t.Error("expected error for missing match column")
	}
}

// --- Paginate tests ---

func TestPaginate(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	type Product struct {
		ID    int64   `db:"id"`
		Name  string  `db:"name"`
		Price float64 `db:"price"`
		Qty   int     `db:"qty"`
	}

	var products []Product
	result, err := qb.Table("products").OrderBy("id", "ASC").Paginate(1, 2, &products)
	if err != nil {
		t.Fatalf("paginate: %v", err)
	}

	if result.TotalRows != 5 {
		t.Errorf("expected 5 total rows, got %d", result.TotalRows)
	}
	if result.TotalPages != 3 {
		t.Errorf("expected 3 pages, got %d", result.TotalPages)
	}
	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 items, got %d", len(products))
	}
	if products[0].Name != "Apple" {
		t.Errorf("expected Apple first, got %s", products[0].Name)
	}
}

func TestPaginatePage2(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	type Product struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}

	var products []Product
	result, err := qb.Table("products").OrderBy("id", "ASC").Paginate(2, 2, &products)
	if err != nil {
		t.Fatalf("paginate p2: %v", err)
	}
	if result.Page != 2 {
		t.Errorf("expected page 2, got %d", result.Page)
	}
	if len(products) != 2 {
		t.Fatalf("expected 2, got %d", len(products))
	}
	if products[0].Name != "Cherry" {
		t.Errorf("expected Cherry, got %s", products[0].Name)
	}
}

func TestPaginateLastPage(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	type Product struct {
		Name string `db:"name"`
	}

	var products []Product
	result, err := qb.Table("products").OrderBy("id", "ASC").Paginate(3, 2, &products)
	if err != nil {
		t.Fatalf("paginate last: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 on last page, got %d", len(products))
	}
	if result.TotalPages != 3 {
		t.Errorf("expected 3 total pages, got %d", result.TotalPages)
	}
}

func TestPaginateInvalidPage(t *testing.T) {
	qb := phase7TestDB(t)
	defer qb.Close()

	type Product struct {
		Name string `db:"name"`
	}

	var products []Product
	result, err := qb.Table("products").Paginate(0, 0, &products)
	if err != nil {
		t.Fatalf("paginate invalid: %v", err)
	}
	// Should default to page=1, perPage=10
	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
	if result.PerPage != 10 {
		t.Errorf("expected perPage 10, got %d", result.PerPage)
	}
}
