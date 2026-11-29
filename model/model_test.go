package model

import (
	"encoding/json"
	"math"
	"strings"
	"template/common"
	"template/config"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestBuildDSN(t *testing.T) {
	if _, err := buildDSN(nil); err == nil {
		t.Fatalf("expected error for nil config")
	}

	cfg := &config.AppConfig{
		MysqlUser: "root",
		MysqlPass: "p@ss:word/123?",
		MysqlHost: "127.0.0.1",
		MysqlPort: "3306",
		MysqlName: "appdb",
	}
	dsn, err := buildDSN(cfg)
	if err != nil {
		t.Fatalf("buildDSN failed: %v", err)
	}
	if strings.Contains(dsn, "&&") {
		t.Fatalf("DSN must not contain '&&': %s", dsn)
	}
	if !strings.Contains(dsn, "parseTime=true") || !strings.Contains(dsn, "charset=utf8mb4") {
		t.Fatalf("unexpected DSN: %s", dsn)
	}

	const override = "custom:pass?parseTime=false/word@tcp(db:3306)/custom"
	for _, tc := range []struct {
		query     string
		wantQuery string
		parseTime bool
	}{
		{"", "?parseTime=true", true},
		{"?", "?parseTime=true", true},
		{"?charset=utf8mb4", "?charset=utf8mb4&parseTime=true", true},
		{"?parseTime=false&charset=utf8mb4", "?parseTime=false&charset=utf8mb4", false},
		{"?parseTime=true", "?parseTime=true", true},
	} {
		cfg.MysqlDSN = override + tc.query
		dsn, err := buildDSN(cfg)
		if err != nil || dsn != override+tc.wantQuery {
			t.Fatalf("query %q: got %q, err=%v", tc.query, dsn, err)
		}
		parsed, err := mysqlDriver.ParseDSN(dsn)
		if err != nil || parsed.User != "custom" || parsed.DBName != "custom" || parsed.ParseTime != tc.parseTime {
			t.Fatalf("query %q: unexpected parsed connection settings, err=%v", tc.query, err)
		}
	}
}

func TestPaginateOverflow(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{SkipInitializeWithVersion: true}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close(db) })

	query := db.Scopes(Paginate(common.PagerForm{Page: math.MaxInt, Limit: 20})).Find(&[]Resource{})
	if query.Error != nil || !strings.Contains(query.Statement.SQL.String(), "1 = 0") {
		t.Fatalf("expected overflowing page to return no rows, got %s, err=%v", &query.Statement.SQL, query.Error)
	}
}

func TestFieldsScanAndJSON(t *testing.T) {
	var f Fields
	if err := f.Scan(nil); err != nil || f != nil {
		t.Fatalf("expected nil scan to succeed, got f=%v err=%v", f, err)
	}
	if err := f.Scan([]byte(`{"a":1}`)); err != nil || string(f) != `{"a":1}` {
		t.Fatalf("expected []byte scan to succeed, got %q err=%v", string(f), err)
	}
	if err := f.Scan(`{"b":2}`); err != nil || string(f) != `{"b":2}` {
		t.Fatalf("expected string scan to succeed, got %q err=%v", string(f), err)
	}
	if err := f.Scan(123); err == nil {
		t.Fatalf("expected unsupported type scan to fail")
	}

	b, err := json.Marshal(f)
	if err != nil || string(b) != `{"b":2}` {
		t.Fatalf("unexpected MarshalJSON output: %s err=%v", string(b), err)
	}

	var empty Fields
	b, err = json.Marshal(empty)
	if err != nil || string(b) != "null" {
		t.Fatalf("expected empty Fields to marshal as null, got %s err=%v", string(b), err)
	}
}

func TestOpenCloseAutoMigrateNilGuards(t *testing.T) {
	if _, err := Open(nil); err == nil {
		t.Fatalf("expected Open(nil) to fail")
	}
	if err := Close(nil); err != nil {
		t.Fatalf("expected Close(nil) to succeed, got %v", err)
	}
	if err := AutoMigrate(nil); err == nil {
		t.Fatalf("expected AutoMigrate(nil) to fail")
	}
}
