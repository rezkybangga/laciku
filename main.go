package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	mysqldriver "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

//go:embed dist
var frontend embed.FS

type User struct {
	JobDesk                                                       string
	SharePersonal                                                 bool
	ID                                                            uint
	Name, Address, Phone, Position, School, Birth, NIP, ASN, Role string
	Email                                                         string `gorm:"uniqueIndex"`
	Hash, Photo                                                   []byte `json:"-"`
}
type Session struct {
	Token  string `gorm:"primaryKey"`
	UserID uint
	Until  time.Time
}
type Archive struct {
	DeletedAt                                    gorm.DeletedAt `gorm:"index"`
	ID                                           uint
	Title, Category, Date, Note, Filename, Owner string
	Code                                         string `gorm:"uniqueIndex"`
	Data                                         []byte `json:"-"`
	UpdatedAt                                    time.Time
}

func fail(c *gin.Context, status int, msg string) { c.AbortWithStatusJSON(status, gin.H{"error": msg}) }
func validDate(d string) bool                     { _, e := time.Parse("2006-01-02", d); return e == nil }
func upload(c *gin.Context, photo bool) (string, []byte, error) {
	f, e := c.FormFile("File")
	if errors.Is(e, http.ErrMissingFile) || errors.Is(e, http.ErrNotMultipart) {
		return "", nil, nil
	}
	limit := int64(50 << 20)
	if photo {
		limit = 2 << 20
	}
	if e != nil || f.Size > limit {
		return "", nil, fmt.Errorf("Batas ukuran berkas %d MB", limit>>20)
	}
	file, e := f.Open()
	if e != nil {
		return "", nil, e
	}
	defer file.Close()
	data, e := io.ReadAll(file)
	if e != nil {
		return "", nil, e
	}
	typ := http.DetectContentType(data)
	if typ != "image/jpeg" && typ != "image/png" && (photo || typ != "application/pdf") {
		return "", nil, errors.New("Format berkas tidak didukung")
	}
	// Keep the exact original PDF bytes, including digital signatures.
	if typ == "application/pdf" && len(data) > 15<<20 {
		var packed bytes.Buffer
		w := gzip.NewWriter(&packed)
		if _, err := w.Write(data); err != nil {
			return "", nil, err
		}
		if err := w.Close(); err != nil {
			return "", nil, err
		}
		if packed.Len() < len(data) {
			data = packed.Bytes()
		}
	}
	return f.Filename, data, nil
}
func router(db *gorm.DB, online bool) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	assets, err := fs.Sub(frontend, "dist/assets")
	if err != nil {
		panic(err)
	}
	index, err := frontend.ReadFile("dist/index.html")
	if err != nil {
		panic(err)
	}
	r.GET("/", func(c *gin.Context) { c.Data(200, "text/html; charset=utf-8", index) })
	r.StaticFS("/assets", http.FS(assets))
	if db == nil {
		r.GET("/api/state", func(c *gin.Context) {
			c.Header("Cache-Control", "no-store")
			c.JSON(200, gin.H{"preview": true})
		})
		return r
	}
	// TiDB is provisioned by laciku-tidb.sql. Never alter the production
	// schema as a side effect of starting a serverless instance.
	if db.Dialector.Name() != "mysql" {
		if e := db.AutoMigrate(&User{}, &Session{}, &Archive{}, &School{}, &Activity{}, &InboxState{}); e != nil {
			panic("database migration failed")
		}
	}
	api := r.Group("/api", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		limit := int64(3 << 20)
		if c.Request.URL.Path == "/api/archives" {
			limit = 51 << 20
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		if c.Request.Method != "GET" && c.GetHeader("X-Laciku") != "1" {
			fail(c, 403, "Permintaan ditolak")
		}
	})
	count := func(tx *gorm.DB) int64 {
		var n int64
		if tx.Model(&User{}).Count(&n).Error != nil {
			return -1
		}
		return n
	}
	current := func(c *gin.Context) *User {
		token, _ := c.Cookie("sid")
		var s Session
		var u User
		if token == "" || db.Where("token = ?", token).Where(clause.Gt{Column: "until", Value: time.Now()}).First(&s).Error != nil || db.Omit("Photo").First(&u, s.UserID).Error != nil {
			return nil
		}
		return &u
	}
	api.GET("/state", func(c *gin.Context) {
		n := count(db)
		if n < 0 {
			fail(c, 503, "Database belum dapat diakses")
			return
		}
		c.JSON(200, gin.H{"setup": n == 0, "online": online, "user": current(c)})
	})
	create := func(c *gin.Context, first bool) (User, bool) {
		var u User
		u.Name = strings.TrimSpace(c.PostForm("Name"))
		u.Email = strings.ToLower(strings.TrimSpace(c.PostForm("Email")))
		u.School = strings.TrimSpace(c.PostForm("School"))
		u.Role = c.PostForm("Role")
		if first {
			u.Role = "Superadmin"
		}
		p := c.PostForm("Password")
		if u.Name == "" || !strings.Contains(u.Email, "@") || len(p) < 8 || len(p) > 72 || (u.Role != "Petugas" && u.Role != "Pembaca" && u.Role != "Superadmin") || (first && u.School == "") {
			fail(c, 400, "Lengkapi data dan gunakan kata sandi 8–72 byte")
			return u, false
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
		if e != nil {
			fail(c, 500, "Gagal membuat akun")
			return u, false
		}
		u.Hash = hash
		e = db.Transaction(func(tx *gorm.DB) error {
			if first && tx.Dialector.Name() == "postgres" {
				if err := tx.Exec("LOCK TABLE users IN EXCLUSIVE MODE").Error; err != nil {
					return err
				}
			}
			if first && count(tx) != 0 {
				return errors.New("setup")
			}
			if first && tx.Dialector.Name() == "mysql" {
				// Concurrent first-account requests must compete for the same key.
				u.ID = 1
			}
			if err := tx.Create(&u).Error; err != nil {
				return err
			}
			actor := &u
			if !first {
				actor = c.MustGet("user").(*User)
			}
			return record(tx, actor, "membuat akun", u.Name+" · "+u.Role, false, u.ID)
		})
		if e != nil {
			fail(c, 409, "Email sudah terdaftar atau akun telah disiapkan")
			return u, false
		}
		return u, true
	}
	api.POST("/login", func(c *gin.Context) {
		var u User
		if c.PostForm("setup") == "true" {
			if online {
				key := os.Getenv("LACIKU_SETUP_KEY")
				if len(key) < 24 || subtle.ConstantTimeCompare([]byte(key), []byte(c.PostForm("SetupKey"))) != 1 {
					fail(c, 403, "Kode aktivasi salah atau belum dikonfigurasi")
					return
				}
			}
			var ok bool
			u, ok = create(c, true)
			if !ok {
				return
			}
		} else if db.Omit("Photo").First(&u, "email = ?", strings.ToLower(strings.TrimSpace(c.PostForm("Email")))).Error != nil || bcrypt.CompareHashAndPassword(u.Hash, []byte(c.PostForm("Password"))) != nil {
			fail(c, 401, "Email atau kata sandi salah")
			return
		}
		b := make([]byte, 32)
		rand.Read(b)
		token := hex.EncodeToString(b)
		db.Where(clause.Lte{Column: "until", Value: time.Now()}).Delete(&Session{})
		if db.Create(&Session{token, u.ID, time.Now().Add(8 * time.Hour)}).Error != nil {
			fail(c, 500, "Gagal membuat sesi")
			return
		}
		c.SetSameSite(http.SameSiteStrictMode)
		record(db, &u, "masuk ke aplikasi", "", false, 0)
		c.SetCookie("sid", token, 28800, "/", "", online || c.Request.TLS != nil, true)
		c.JSON(200, u)
	})
	auth := api.Group("", func(c *gin.Context) {
		u := current(c)
		if u == nil {
			fail(c, 401, "Silakan masuk kembali")
			return
		}
		c.Set("user", u)
	})
	me := func(c *gin.Context) *User { return c.MustGet("user").(*User) }
	auth.POST("/logout", func(c *gin.Context) {
		t, _ := c.Cookie("sid")
		db.Delete(&Session{}, "token = ?", t)
		record(db, me(c), "keluar dari aplikasi", "", false, 0)
		c.SetCookie("sid", "", -1, "/", "", online, true)
		c.Status(204)
	})
	auth.GET("/staff", func(c *gin.Context) {
		var people []struct {
			ID                              uint
			Name, Position, School, JobDesk string
			HasPhoto                        bool
		}
		if db.Model(&User{}).Select("id,name,position,school,job_desk,coalesce(length(photo),0)>0 as has_photo").Order("lower(name), id").Find(&people).Error != nil {
			fail(c, 500, "Profil SDM gagal dimuat")
			return
		}
		c.JSON(200, people)
	})
	auth.GET("/staff/:id", func(c *gin.Context) {
		var u User
		if db.Omit("Photo", "Hash").First(&u, "id = ?", c.Param("id")).Error != nil {
			fail(c, 404, "Profil tidak ditemukan")
			return
		}
		if me(c).Role != "Superadmin" && me(c).ID != u.ID && !u.SharePersonal {
			c.JSON(200, gin.H{"ID": u.ID, "Name": u.Name, "School": u.School, "Position": u.Position, "JobDesk": u.JobDesk, "ASN": u.ASN, "Limited": true})
			return
		}
		c.JSON(200, u)
	})
	showPhoto := func(c *gin.Context) {
		var u User
		var id any = me(c).ID
		if c.Param("id") != "" {
			id = c.Param("id")
		}
		db.Select("Photo").First(&u, "id = ?", id)
		if len(u.Photo) == 0 {
			c.Status(204)
			return
		}
		c.Data(200, http.DetectContentType(u.Photo), u.Photo)
	}
	auth.GET("/photo", showPhoto)
	auth.GET("/staff/:id/photo", showPhoto)
	auth.POST("/profile", func(c *gin.Context) {
		u := me(c)
		_, photo, e := upload(c, true)
		if e != nil {
			fail(c, 400, e.Error())
			return
		}
		fields := map[string]any{}
		if job, ok := c.GetPostForm("JobDesk"); ok {
			fields["JobDesk"] = strings.TrimSpace(job)
		}
		if shared, ok := c.GetPostForm("SharePersonal"); ok {
			fields["SharePersonal"] = shared == "true"
		}
		for _, k := range strings.Fields("Name Address Phone Position School Birth NIP ASN") {
			fields[k] = strings.TrimSpace(c.PostForm(k))
		}
		if fields["Name"] == "" || (fields["Birth"] != "" && !validDate(c.PostForm("Birth"))) {
			fail(c, 400, "Periksa nama dan tanggal lahir")
			return
		}
		if photo != nil {
			fields["Photo"] = photo
		}
		if db.Transaction(func(tx *gorm.DB) error {
			if e := tx.Model(u).Updates(fields).Error; e != nil {
				return e
			}
			return record(tx, u, "memperbarui profil", "", false, u.ID)
		}) != nil {
			fail(c, 500, "Profil gagal disimpan")
			return
		}
		c.JSON(200, u)
	})
	admin := auth.Group("", func(c *gin.Context) {
		if me(c).Role != "Superadmin" {
			fail(c, 403, "Khusus Superadmin")
		}
	})
	admin.GET("/users", func(c *gin.Context) {
		var users []User
		db.Select("ID", "Name", "Email", "Role", "School").Find(&users)
		c.JSON(200, users)
	})
	admin.POST("/users", func(c *gin.Context) {
		if u, ok := create(c, false); ok {
			c.JSON(201, u)
		}
	})
	accountRoutes(auth, db, me)
	features(auth, admin, db, me)
	auth.GET("/archives", func(c *gin.Context) {
		var rows []Archive
		if db.Omit("Data").Order("updated_at desc").Find(&rows).Error != nil {
			fail(c, 500, "Gagal memuat arsip")
			return
		}
		c.JSON(200, rows)
	})
	auth.GET("/archives/:id", func(c *gin.Context) {
		var a Archive
		if db.First(&a, "id = ?", c.Param("id")).Error != nil {
			fail(c, 404, "Berkas tidak ditemukan")
			return
		}
		if bytes.HasPrefix(a.Data, []byte{0x1f, 0x8b}) {
			reader, err := gzip.NewReader(bytes.NewReader(a.Data))
			if err != nil {
				fail(c, 500, "PDF tidak dapat dibuka")
				return
			}
			defer reader.Close()
			a.Data, err = io.ReadAll(io.LimitReader(reader, (50<<20)+1))
			if err != nil || len(a.Data) > 50<<20 {
				fail(c, 500, "PDF rusak")
				return
			}
		}
		disposition := "attachment"
		if c.Query("preview") == "1" {
			disposition = "inline"
		} else {
			record(db, me(c), "mengunduh arsip", a.Title+" · "+a.Code, false, 0)
		}
		c.Header("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": a.Filename}))
		c.Data(200, http.DetectContentType(a.Data), a.Data)
	})
	auth.POST("/archives", func(c *gin.Context) {
		if me(c).Role == "Pembaca" {
			fail(c, 403, "Akses hanya baca")
			return
		}
		name, data, e := upload(c, false)
		if e != nil {
			fail(c, 400, e.Error())
			return
		}
		var a Archive
		id := c.PostForm("ID")
		if id != "" && db.Omit("Data").First(&a, "id = ?", id).Error != nil {
			fail(c, 404, "Arsip tidak ditemukan")
			return
		}
		a.Title = strings.TrimSpace(c.PostForm("Title"))
		a.Code = strings.TrimSpace(c.PostForm("Code"))
		a.Category = c.PostForm("Category")
		a.Note = c.PostForm("Note")
		a.Date = c.PostForm("Date")
		a.Owner = me(c).Name
		if data != nil {
			a.Filename = name
			a.Data = data
		}
		if a.Title == "" || a.Code == "" || !slices.Contains([]string{"Surat Masuk", "Surat Keluar", "Kepegawaian", "Kurikulum", "Lainnya"}, a.Category) || !validDate(a.Date) || a.Filename == "" {
			fail(c, 400, "Lengkapi data dan lampiran arsip")
			return
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			var result *gorm.DB
			action := "menambahkan arsip"
			if id == "" {
				result = tx.Create(&a)
			} else {
				action = "mengedit arsip"
				q := tx.Model(&a).Select("*").Omit("DeletedAt")
				if data == nil {
					q = q.Omit("Data", "DeletedAt")
				}
				result = q.Updates(&a)
			}
			if result.Error != nil || result.RowsAffected != 1 {
				return errors.New("archive write failed")
			}
			return archiveEvent(tx, me(c), action, &a)
		})
		if err != nil {
			fail(c, 409, "Gagal menyimpan. Pastikan nomor arsip unik, termasuk di Sampah.")
			return
		}
		c.JSON(200, a)
	})
	return r
}
func main() {
	gin.SetMode(gin.ReleaseMode)
	path := os.Getenv("LACIKU_DB")
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(filepath.Dir(exe), "laciku.db")
	}
	address := "127.0.0.1:8080"
	online := os.Getenv("VERCEL") == "1" || os.Getenv("PORT") != ""
	var driver gorm.Dialector = sqlite.Open(path)
	if online {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		address = ":" + port
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			dsn = os.Getenv("POSTGRES_URL")
		}
		if tidb := strings.TrimSpace(os.Getenv("TIDB_DSN")); tidb != "" {
			cfg, err := mysqldriver.ParseDSN(tidb)
			if err != nil || cfg.DBName == "" || cfg.Net != "tcp" {
				log.Fatal("Invalid TiDB configuration")
			}
			cfg.TLSConfig = "true"
			cfg.TLS = nil
			cfg.ParseTime = true
			cfg.Timeout = 10 * time.Second
			cfg.ClientFoundRows = true
			driver = mysql.New(mysql.Config{DSN: cfg.FormatDSN(), SkipInitializeWithVersion: true})
		} else if dsn == "" {
			log.Fatal(router(nil, true).Run(address))
		} else {
			driver = postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true})
		}
	} else if path == ":memory:" {
		address = "127.0.0.1:18081"
	}
	db, e := gorm.Open(driver, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if e != nil {
		log.Fatal("Database connection failed")
	}
	pool, _ := db.DB()
	pool.SetMaxOpenConns(1)
	log.Println("LaciKu http://" + address)
	log.Fatal(router(db, online).Run(address))
}
