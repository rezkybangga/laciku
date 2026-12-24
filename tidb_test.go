package main

import (
	"os"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	if err := db.Where("token = ?", "").Where(clause.Gt{Column: "until", Value: "2000-01-01"}).Find(&s).Error; err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"SELECT id,name,position,school,job_desk,coalesce(length(photo),0)>0 as has_photo FROM users WHERE 1=0 ORDER BY lower(name),id",
		"SELECT id FROM activities WHERE (public = true OR recipient = 0) AND 1=0",
		"SELECT id FROM activities WHERE (actor LIKE '' OR action LIKE '' OR subject LIKE '') AND 1=0",
	} {
		rows, err := db.Raw(q).Rows()
		if err != nil {
			t.Fatal(err)
		}
		rows.Close()
	}
}
