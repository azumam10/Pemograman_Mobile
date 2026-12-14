// Perintah artisan: alat bantu operasional (padanan `php artisan`).
//
//	artisan key:generate           cetak APP_KEY acak untuk .env
//	artisan migrate                buat/sesuaikan tabel
//	artisan migrate:fresh [--seed] hapus semua tabel lalu buat ulang (HANYA development)
//	artisan db:seed                isi data contoh (HANYA development)
//	artisan admin:create <nama> <email> <sandi> [super_admin|admin|content_admin]
package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"

	"desaku/app/enums"
	"desaku/app/services"
	"desaku/app/support"
	"desaku/config"
	"desaku/database"
	"desaku/database/seeders"

	_ "time/tzdata"
)

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		fail("pemakaian: artisan <key:generate|migrate|migrate:fresh|db:seed|admin:create>")
	}
	cmd := os.Args[1]

	if cmd == "key:generate" {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		fmt.Println("base64:" + base64.StdEncoding.EncodeToString(b))
		return
	}

	cfg := config.Load()
	support.SetTimezone(cfg.Timezone)
	if cfg.AppKey == "" {
		fail("APP_KEY kosong. Jalankan `artisan key:generate` lalu isi APP_KEY di .env.")
	}
	support.SetKey(cfg.AppKey)
	db, err := database.Open(cfg)
	if err != nil {
		fail("gagal membuka database: %v", err)
	}
	svc := services.New(db, services.Options{StoragePath: cfg.StoragePath, Debug: cfg.AppDebug})

	switch cmd {
	case "migrate":
		if err := database.Migrate(db); err != nil {
			fail("migrasi gagal: %v", err)
		}
		fmt.Println("Migrasi selesai.")

	case "migrate:fresh":
		if cfg.IsProduction() {
			fail("migrate:fresh menghapus SEMUA data dan ditolak di production.")
		}
		if err := database.Fresh(db); err != nil {
			fail("migrate:fresh gagal: %v", err)
		}
		fmt.Println("Semua tabel dibuat ulang.")
		if len(os.Args) > 2 && os.Args[2] == "--seed" {
			if err := seeders.Run(db, svc, cfg.IsProduction()); err != nil {
				fail("seed gagal: %v", err)
			}
			fmt.Println("Data contoh terisi.")
		}

	case "db:seed":
		if err := seeders.Run(db, svc, cfg.IsProduction()); err != nil {
			fail("seed gagal: %v", err)
		}
		fmt.Println("Data contoh terisi.")

	case "admin:create":
		if len(os.Args) < 5 {
			fail("pemakaian: artisan admin:create <nama> <email> <sandi> [admin|content_admin]")
		}
		role := enums.RoleAdmin
		if len(os.Args) > 5 {
			role = enums.UserRole(os.Args[5])
		}
		u, err := svc.Admins.Create(nil, services.AdminInput{Name: os.Args[2], Email: os.Args[3], Password: os.Args[4], Role: role})
		if err != nil {
			fail("gagal: %v", err)
		}
		fmt.Printf("Akun %s dibuat (id %d).\n", u.Role.Label(), u.ID)

	default:
		fail("perintah tidak dikenal: %s", cmd)
	}
}
