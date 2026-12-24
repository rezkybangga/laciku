package main

import (
	"os"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Run explicitly against a provisioned TiDB database. No inserts or migrations.
func TestTiDBSchema(t *testing.T) {
	dsn := os.Getenv("LACIKU_TEST_TIDB_DSN")
	if dsn == "" {
		t.Skip("TiDB integration test disabled")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("TiDB connection failed")
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal("no connection pool")
	}
	defer pool.Close()
	for _, model := range []any{&User{}, &Session{}, &Archive{}, &School{}, &Activity{}, &InboxState{}} {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(model); err != nil {
			t.Fatal(err)
		}
		if err := db.Model(model).Select(stmt.Schema.DBNames).Where("1=0").Find(model).Error; err != nil {
			t.Fatalf("%s: %v", stmt.Schema.Table, err)
		}
		t.Logf("%s: %d columns OK", stmt.Schema.Table, len(stmt.Schema.DBNames))
	}
	var s Session
	if err := db.Where("token = ? AND until > ?", "", "2000-01-01").Find(&s).Error; err != nil {
		t.Fatal(err)
	}
}
