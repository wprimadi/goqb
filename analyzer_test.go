package goqb

import (
	"testing"
)

func TestAnalyzeSelectStar(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users")
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "SELECT * used, all columns will be fetched" {
			found = true
			if w.Level != WarnLow {
				t.Errorf("expected WarnLow, got %v", w.Level)
			}
		}
	}
	if !found {
		t.Error("expected SELECT * warning")
	}
}

func TestAnalyzeNoTable(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil)
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "No table specified" {
			found = true
			if w.Level != WarnHigh {
				t.Errorf("expected WarnHigh, got %v", w.Level)
			}
		}
	}
	if !found {
		t.Error("expected no table warning")
	}
}

func TestAnalyzeNoWhere(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users")
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "Query has no WHERE clause" {
			found = true
		}
	}
	if !found {
		t.Error("expected no WHERE warning")
	}
}

func TestAnalyzeNoLimit(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users")
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "No LIMIT clause, this may return too many rows" {
			found = true
		}
	}
	if !found {
		t.Error("expected no LIMIT warning")
	}
}

func TestAnalyzeOffsetWithoutLimit(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").Offset(10)
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "OFFSET used without LIMIT" {
			found = true
		}
	}
	if !found {
		t.Error("expected OFFSET without LIMIT warning")
	}
}

func TestAnalyzeGroupByWithStar(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").GroupBy("dept")
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "GROUP BY with SELECT * may produce misleading grouped results" {
			found = true
		}
	}
	if !found {
		t.Error("expected GROUP BY with SELECT * warning")
	}
}

func TestAnalyzeJoinWithStar(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		Join("orders", "orders.user_id = users.id")
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "JOIN with SELECT * may cause ambiguous column names" {
			found = true
		}
	}
	if !found {
		t.Error("expected JOIN with SELECT * warning")
	}
}

func TestAnalyzeCleanQuery(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		Select("id", "name").
		Where("active = ?", 1).
		Limit(10)
	warnings := b.Analyze()

	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %d: %+v", len(warnings), warnings)
	}
}

func TestAnalyzeMixedAndOr(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		Select("id").
		Where("a = ?", 1).
		Where("b = ?", 2).
		OrWhere("c = ?", 3).
		Limit(10)
	warnings := b.Analyze()

	found := false
	for _, w := range warnings {
		if w.Message == "Mixed AND/OR conditions without explicit grouping" {
			found = true
		}
	}
	if !found {
		t.Error("expected mixed AND/OR warning")
	}
}

func TestAnalyzeInsertEmpty(t *testing.T) {
	warnings := AnalyzeInsert(map[string]interface{}{})
	if len(warnings) == 0 {
		t.Error("expected empty data warning")
	}
}

func TestAnalyzeInsertNilValue(t *testing.T) {
	warnings := AnalyzeInsert(map[string]interface{}{"name": nil})

	found := false
	for _, w := range warnings {
		if w.Message == `Column "name" has nil value` {
			found = true
		}
	}
	if !found {
		t.Error("expected nil value warning")
	}
}

func TestWarningLevelString(t *testing.T) {
	tests := []struct {
		level    WarningLevel
		expected string
	}{
		{WarnInfo, "INFO"},
		{WarnLow, "LOW"},
		{WarnMedium, "MEDIUM"},
		{WarnHigh, "HIGH"},
		{WarningLevel(99), "UNKNOWN"},
	}
	for _, tt := range tests {
		if s := tt.level.String(); s != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, s)
		}
	}
}
