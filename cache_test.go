package goqb

import (
	"testing"
	"time"
)

func TestQueryCacheGetHitMiss(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	// Enable query cache
	qb.qCache = newQueryCache()

	qb.DB().Exec("CREATE TABLE cache_users (id INTEGER PRIMARY KEY, name TEXT)")
	qb.DB().Exec("INSERT INTO cache_users (name) VALUES ('Alice'), ('Bob')")

	type User struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	// First call triggers a cache miss and hits the DB
	var users1 []User
	_, err := qb.Table("cache_users").Cache(5 * time.Minute).Get(&users1)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if len(users1) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users1))
	}

	// Insert a new row, but the cache should still return old data
	qb.DB().Exec("INSERT INTO cache_users (name) VALUES ('Charlie')")

	var users2 []User
	_, err = qb.Table("cache_users").Cache(5 * time.Minute).Get(&users2)
	if err != nil {
		t.Fatalf("cached Get failed: %v", err)
	}
	if len(users2) != 2 {
		t.Errorf("expected cache hit with 2 users, got %d", len(users2))
	}

	// NoCache should bypass cache
	var users3 []User
	_, err = qb.Table("cache_users").Cache(5 * time.Minute).NoCache().Get(&users3)
	if err != nil {
		t.Fatalf("NoCache Get failed: %v", err)
	}
	if len(users3) != 3 {
		t.Errorf("expected 3 users with NoCache, got %d", len(users3))
	}
}

func TestQueryCacheFirstHitMiss(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.qCache = newQueryCache()

	qb.DB().Exec("CREATE TABLE cache_products (id INTEGER PRIMARY KEY, name TEXT)")
	qb.DB().Exec("INSERT INTO cache_products (name) VALUES ('Widget')")

	type Product struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	// First call triggers a cache miss
	var p1 Product
	_, err := qb.Table("cache_products").Where("id = ?", 1).Cache(5 * time.Minute).First(&p1)
	if err != nil {
		t.Fatalf("First failed: %v", err)
	}
	if p1.Name != "Widget" {
		t.Fatalf("expected Widget, got %s", p1.Name)
	}

	// Update the name, but the cache should return the old value
	qb.DB().Exec("UPDATE cache_products SET name = 'Updated' WHERE id = 1")

	var p2 Product
	_, err = qb.Table("cache_products").Where("id = ?", 1).Cache(5 * time.Minute).First(&p2)
	if err != nil {
		t.Fatalf("cached First failed: %v", err)
	}
	if p2.Name != "Widget" {
		t.Errorf("expected cache hit 'Widget', got %s", p2.Name)
	}
}

func TestQueryCacheFlush(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.qCache = newQueryCache()

	qb.DB().Exec("CREATE TABLE cache_items (id INTEGER PRIMARY KEY, val TEXT)")
	qb.DB().Exec("INSERT INTO cache_items (val) VALUES ('original')")

	type Item struct {
		ID  int    `db:"id"`
		Val string `db:"val"`
	}

	// Populate cache
	var i1 Item
	qb.Table("cache_items").Where("id = ?", 1).Cache(5 * time.Minute).First(&i1)

	// Update DB
	qb.DB().Exec("UPDATE cache_items SET val = 'updated' WHERE id = 1")

	// Flush cache
	qb.FlushCache()

	// Should now hit DB with fresh data
	var i2 Item
	_, err := qb.Table("cache_items").Where("id = ?", 1).Cache(5 * time.Minute).First(&i2)
	if err != nil {
		t.Fatalf("First after flush failed: %v", err)
	}
	if i2.Val != "updated" {
		t.Errorf("expected 'updated' after flush, got %s", i2.Val)
	}
}

func TestQueryCacheTTLExpiry(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.qCache = newQueryCache()

	qb.DB().Exec("CREATE TABLE cache_ttl (id INTEGER PRIMARY KEY, val TEXT)")
	qb.DB().Exec("INSERT INTO cache_ttl (val) VALUES ('v1')")

	type Row struct {
		ID  int    `db:"id"`
		Val string `db:"val"`
	}

	// Cache with very short TTL
	var r1 Row
	qb.Table("cache_ttl").Where("id = ?", 1).Cache(50 * time.Millisecond).First(&r1)

	// Update DB
	qb.DB().Exec("UPDATE cache_ttl SET val = 'v2' WHERE id = 1")

	// Wait for TTL to expire
	time.Sleep(100 * time.Millisecond)

	// Should get fresh data (TTL expired)
	var r2 Row
	_, err := qb.Table("cache_ttl").Where("id = ?", 1).Cache(50 * time.Millisecond).First(&r2)
	if err != nil {
		t.Fatalf("First after TTL expiry failed: %v", err)
	}
	if r2.Val != "v2" {
		t.Errorf("expected 'v2' after TTL expiry, got %s", r2.Val)
	}
}

func TestQueryCacheDisabledByDefault(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	// qCache is nil so cache calls should be no-ops
	qb.DB().Exec("CREATE TABLE cache_off (id INTEGER PRIMARY KEY, val TEXT)")
	qb.DB().Exec("INSERT INTO cache_off (val) VALUES ('test')")

	type Row struct {
		ID  int    `db:"id"`
		Val string `db:"val"`
	}

	// Cache() is used but not enabled, so it should work normally
	var r Row
	_, err := qb.Table("cache_off").Where("id = ?", 1).Cache(5 * time.Minute).First(&r)
	if err != nil {
		t.Fatalf("First with disabled cache failed: %v", err)
	}
	if r.Val != "test" {
		t.Errorf("expected 'test', got %s", r.Val)
	}

	// FlushCache should be no-op
	qb.FlushCache()
}
