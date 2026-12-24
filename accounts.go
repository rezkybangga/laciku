package main

import (
	"errors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/mail"
	"slices"
	"strconv"
	"strings"
)

func accountRoutes(auth *gin.RouterGroup, db *gorm.DB, me func(*gin.Context) *User) {
	target := auth.Group("/users/:id", func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			fail(c, 400, "ID pengguna tidak valid")
			return
		}
		if uint(id) != me(c).ID && me(c).Role != "Superadmin" {
			fail(c, 403, "Anda hanya dapat mengubah akun sendiri")
			return
		}
		var u User
		if db.Omit("Photo").First(&u, uint(id)).Error != nil {
			fail(c, 404, "Akun tidak ditemukan")
			return
		}
		c.Set("target", &u)
	})
	target.POST("", func(c *gin.Context) {
		u := c.MustGet("target").(*User)
		role := c.DefaultPostForm("Role", u.Role)
		if role != u.Role && (me(c).ID == u.ID || me(c).Role != "Superadmin" || !slices.Contains([]string{"Superadmin", "Petugas", "Pembaca"}, role)) {
			fail(c, 403, "Perubahan peran ditolak")
			return
		}
		email := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("Email", u.Email)))
		addr, err := mail.ParseAddress(email)
		name := strings.TrimSpace(c.DefaultPostForm("Name", u.Name))
		if err != nil || addr.Address != email || name == "" {
			fail(c, 400, "Periksa nama dan email")
			return
		}
		updates := map[string]any{"Name": name, "Email": email, "School": strings.TrimSpace(c.DefaultPostForm("School", u.School))}
		if me(c).ID != u.ID {
			updates["Role"] = role
		}
		if db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(u).Updates(updates).Error; err != nil {
				return err
			}
			return record(tx, me(c), "memperbarui akun", name+" · "+role, false, u.ID)
		}) != nil {
			fail(c, 409, "Gagal menyimpan akun. Periksa apakah email sudah digunakan.")
			return
		}
		c.JSON(200, u)
	})
	target.POST("/password", func(c *gin.Context) {
		u := c.MustGet("target").(*User)
		self := me(c).ID == u.ID
		if self && bcrypt.CompareHashAndPassword(u.Hash, []byte(c.PostForm("Current"))) != nil {
			fail(c, 400, "Kata sandi saat ini salah")
			return
		}
		p := c.PostForm("Password")
		if len([]rune(p)) < 8 || len(p) > 72 || p != c.PostForm("Confirm") {
			fail(c, 400, "Gunakan minimal 8 karakter, maksimal 72 byte, dan pastikan konfirmasi sama")
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
		if err != nil {
			fail(c, 500, "Gagal membuat kata sandi")
			return
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			if tx.Model(u).Where("hash = ?", u.Hash).Update("Hash", hash).RowsAffected != 1 {
				return errors.New("password changed")
			}
			q := tx.Where("user_id = ?", u.ID)
			if self {
				token, _ := c.Cookie("sid")
				q = q.Where("token <> ?", token)
			}
			if e := q.Delete(&Session{}).Error; e != nil {
				return e
			}
			return record(tx, me(c), "mengganti kata sandi", u.Name, false, u.ID)
		})
		if err != nil {
			fail(c, 409, "Kata sandi gagal diubah. Silakan coba lagi.")
			return
		}
		c.Status(204)
	})
}
