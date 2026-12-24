package main

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type School struct {
	ID                                           uint
	Name, NPSN, Principal, Address, Phone, Email string
	Logo                                         []byte `json:"-"`
	HasLogo                                      bool
	UpdatedAt                                    time.Time
}
type Activity struct {
	ID                     uint
	CreatedAt              time.Time
	ActorID                uint
	Actor, Action, Subject string
	Public                 bool
	Recipient              uint
}
type InboxState struct {
	UserID   uint `gorm:"primaryKey;autoIncrement:false"`
	LastRead uint
}

func record(db *gorm.DB, u *User, action, subject string, public bool, recipient uint) error {
	return db.Create(&Activity{ActorID: u.ID, Actor: u.Name, Action: action, Subject: subject, Public: public, Recipient: recipient}).Error
}
func archiveEvent(tx *gorm.DB, u *User, action string, a *Archive) error {
	return record(tx, u, action, a.Title+" · "+a.Code, true, 0)
}
func features(auth, admin *gin.RouterGroup, db *gorm.DB, me func(*gin.Context) *User) {
	admin.GET("/history", func(c *gin.Context) {
		var rows []Activity
		q := db.Order("id desc")
		if s := strings.TrimSpace(c.Query("q")); s != "" {
			s = "%" + s + "%"
			q = q.Where("actor LIKE ? OR action LIKE ? OR subject LIKE ?", s, s, s)
		}
		if id, e := strconv.ParseUint(c.Query("before"), 10, 64); e == nil {
			q = q.Where("id < ?", id)
		}
		if q.Limit(51).Find(&rows).Error != nil {
			fail(c, 500, "Riwayat tidak dapat dimuat")
			return
		}
		c.JSON(200, rows)
	})
	inbox := func(id uint) *gorm.DB { return db.Model(&Activity{}).Where("(public = ? OR recipient = ?)", true, id) }
	auth.GET("/notifications", func(c *gin.Context) {
		id := me(c).ID
		var state InboxState
		var rows []Activity
		var n int64
		db.Where("user_id = ?", id).Find(&state)
		if inbox(id).Order("id desc").Limit(50).Find(&rows).Error != nil || inbox(id).Where("id > ?", state.LastRead).Count(&n).Error != nil {
			fail(c, 500, "Notifikasi tidak dapat dimuat")
			return
		}
		c.JSON(200, gin.H{"items": rows, "unread": n, "last": state.LastRead})
	})
	auth.POST("/notifications/read", func(c *gin.Context) {
		id := me(c).ID
		var latest Activity
		if inbox(id).Where("id = ?", c.PostForm("ID")).First(&latest).Error != nil {
			fail(c, 400, "Notifikasi tidak ditemukan")
			return
		}
		sql := "INSERT INTO inbox_states(user_id,last_read) VALUES (?,?) ON CONFLICT(user_id) DO UPDATE SET last_read=excluded.last_read WHERE inbox_states.last_read < excluded.last_read"
		if db.Dialector.Name() == "mysql" {
			sql = "INSERT INTO inbox_states(user_id,last_read) VALUES (?,?) ON DUPLICATE KEY UPDATE last_read=GREATEST(last_read,VALUES(last_read))"
		}
		if db.Exec(sql, id, latest.ID).Error != nil {
			fail(c, 500, "Gagal menandai notifikasi")
			return
		}
		c.Status(204)
	})
	auth.GET("/school", func(c *gin.Context) {
		var s School
		if db.Omit("Logo").Where("id = 1").Find(&s).Error != nil {
			fail(c, 500, "Identitas tidak dapat dimuat")
			return
		}
		c.JSON(200, s)
	})
	auth.GET("/school/logo", func(c *gin.Context) {
		var s School
		if db.First(&s, 1).Error != nil || len(s.Logo) == 0 {
			c.Status(404)
			return
		}
		c.Data(200, http.DetectContentType(s.Logo), s.Logo)
	})
	admin.POST("/school", func(c *gin.Context) {
		_, logo, err := upload(c, true)
		if err != nil {
			fail(c, 400, err.Error())
			return
		}
		field := func(k string) string { return strings.TrimSpace(c.PostForm(k)) }
		s := School{ID: 1, Name: field("Name"), NPSN: field("NPSN"), Principal: field("Principal"), Address: field("Address"), Phone: field("Phone"), Email: field("Email")}
		if s.Name == "" {
			fail(c, 400, "Isi nama sekolah")
			return
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			var old School
			if e := tx.Where("id=1").Find(&old).Error; e != nil {
				return e
			}
			if logo == nil && field("RemoveLogo") != "true" {
				logo = old.Logo
			}
			s.Logo = logo
			s.HasLogo = len(logo) > 0
			if e := tx.Save(&s).Error; e != nil {
				return e
			}
			return record(tx, me(c), "memperbarui identitas sekolah", s.Name, true, 0)
		})
		if err != nil {
			fail(c, 500, "Identitas sekolah gagal disimpan")
			return
		}
		c.JSON(200, s)
	})
	admin.GET("/trash", func(c *gin.Context) {
		var rows []Archive
		if db.Unscoped().Omit("Data").Where("deleted_at IS NOT NULL").Order("deleted_at desc").Find(&rows).Error != nil {
			fail(c, 500, "Sampah tidak dapat dimuat")
			return
		}
		c.JSON(200, rows)
	})
	change := func(action string) gin.HandlerFunc {
		return func(c *gin.Context) {
			err := db.Transaction(func(tx *gorm.DB) error {
				var a Archive
				q := tx.Omit("Data")
				if action != "memindahkan ke Sampah" {
					q = q.Unscoped().Where("deleted_at IS NOT NULL")
				}
				if err := q.First(&a, "id = ?", c.Param("id")).Error; err != nil {
					return err
				}
				var result *gorm.DB
				switch action {
				case "memindahkan ke Sampah":
					result = tx.Delete(&a)
				case "memulihkan arsip":
					result = tx.Unscoped().Model(&a).Update("deleted_at", nil)
				default:
					result = tx.Unscoped().Delete(&a)
				}
				if result.Error != nil || result.RowsAffected != 1 {
					return errors.New("archive change failed")
				}
				return archiveEvent(tx, me(c), action, &a)
			})
			if err != nil {
				fail(c, 409, "Arsip tidak ditemukan atau sudah berubah")
				return
			}
			c.Status(204)
		}
	}
	admin.DELETE("/archives/:id", change("memindahkan ke Sampah"))
	admin.POST("/trash/:id/restore", change("memulihkan arsip"))
	admin.DELETE("/trash/:id", change("menghapus permanen arsip"))
}
