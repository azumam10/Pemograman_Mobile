// Package database membuka koneksi dan menjalankan migrasi.
package database

import (
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"desaku/app/models"
	"desaku/config"

	"github.com/glebarez/sqlite"
	mysqldrv "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open membuka koneksi sesuai DB_CONNECTION (mysql untuk produksi, sqlite untuk tes/pengembangan ringan).
func Open(cfg *config.Config) (*gorm.DB, error) {
	gl := logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
		SlowThreshold: 500 * time.Millisecond, LogLevel: logger.Warn, IgnoreRecordNotFoundError: true,
	})
	gcfg := &gorm.Config{Logger: gl, NowFunc: func() time.Time { return time.Now() }}

	switch cfg.DBDriver {
	case "sqlite":
		if cfg.DBSqlite != ":memory:" && !isMemoryDSN(cfg.DBSqlite) {
			_ = os.MkdirAll(filepath.Dir(cfg.DBSqlite), 0o755)
		}
		db, err := gorm.Open(sqlite.Open(cfg.DBSqlite), gcfg)
		if err != nil {
			return nil, err
		}
		sqlDB, _ := db.DB()
		sqlDB.SetMaxOpenConns(1) // SQLite: satu penulis
		return db, nil
	case "mysql":
		// mysql.Config + FormatDSN: kata sandi dengan karakter khusus (@ : / ?) tidak merusak DSN
		mc := mysqldrv.NewConfig()
		mc.User, mc.Passwd, mc.Net = cfg.DBUser, cfg.DBPassword, "tcp"
		mc.Addr = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
		mc.DBName, mc.ParseTime, mc.Loc = cfg.DBName, true, time.Local
		mc.Params = map[string]string{"charset": "utf8mb4"}
		db, err := gorm.Open(mysql.Open(mc.FormatDSN()), gcfg)
		if err != nil {
			return nil, err
		}
		sqlDB, _ := db.DB()
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
		return db, nil
	}
	return nil, fmt.Errorf("DB_CONNECTION %q tidak dikenal (pakai mysql atau sqlite)", cfg.DBDriver)
}

func isMemoryDSN(s string) bool { return len(s) >= 5 && s[:5] == "file:" }

// Migrate membuat/menyesuaikan seluruh tabel (padanan `artisan migrate`).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(models.All()...)
}

// Fresh menghapus semua tabel lalu membuatnya kembali (padanan `migrate:fresh`).
func Fresh(db *gorm.DB) error {
	if err := db.Migrator().DropTable(reverse(models.All())...); err != nil {
		return err
	}
	return Migrate(db)
}

func reverse(in []any) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[len(in)-1-i] = v
	}
	return out
}
