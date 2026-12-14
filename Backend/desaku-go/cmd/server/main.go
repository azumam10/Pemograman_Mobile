// Perintah server: menjalankan API DesaKu (GraphQL + REST kompatibel).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"desaku/app/services"
	"desaku/app/support"
	"desaku/config"
	"desaku/database"
	"desaku/routes"

	_ "time/tzdata" // zona waktu tersedia di container minimal
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" { // dipakai HEALTHCHECK Docker (image tanpa curl/shell)
		os.Exit(healthcheck())
	}
	cfg := config.Load()
	support.SetTimezone(cfg.Timezone)

	if cfg.AppKey == "" {
		log.Fatal("APP_KEY kosong. Jalankan `artisan key:generate` atau isi APP_KEY di .env (jangan diganti setelah ada data).")
	}
	if cfg.IsProduction() && cfg.AppDebug {
		log.Println("PERINGATAN: APP_DEBUG=true di production akan membocorkan kode OTP pada respons.")
	}
	support.SetKey(cfg.AppKey)

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("gagal membuka database: %v", err)
	}
	if cfg.AutoMigrate {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("migrasi gagal: %v", err)
		}
		log.Println("migrasi selesai")
	}
	svc := services.New(db, services.Options{
		StoragePath: cfg.StoragePath, FCMProjectID: cfg.FCMProjectID, FCMCredentials: cfg.FCMCredentials, Debug: cfg.AppDebug,
		Delivery: deliveryOptions(cfg),
		Meta:     services.SystemMeta{Env: cfg.AppEnv, DBDriver: cfg.DBDriver, Debug: cfg.AppDebug, Playground: cfg.GraphQLPlayground},
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go svc.Delivery.Run(ctx) // antrean email/WhatsApp
	if svc.FCM.Enabled() {
		go svc.Notifications.RunPushWorker(ctx)
		log.Println("push notification FCM aktif")
	} else {
		log.Println("push notification FCM nonaktif (isi FCM_PROJECT_ID dan FCM_CREDENTIALS untuk mengaktifkan)")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.Handler(cfg, svc),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // unggahan berkas
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	go func() {
		log.Printf("DesaKu API berjalan di :%s (env=%s, db=%s)", cfg.Port, cfg.AppEnv, cfg.DBDriver)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("mematikan server…")
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	_ = os.Stdout.Sync()
}

// healthcheck memanggil /healthz di proses server yang sedang berjalan. Exit 0 = sehat.
func healthcheck() int {
	cfg := config.Load()
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + cfg.Port + "/healthz")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// deliveryOptions menyusun pengirim email/WhatsApp dari konfigurasi. Saluran yang tidak dikonfigurasi
// bernilai nil sehingga tidak dipakai (warga tidak melihat opsi yang tidak bisa dijalankan).
func deliveryOptions(cfg *config.Config) services.DeliveryOptions {
	o := services.DeliveryOptions{
		EmailDailyLimit: cfg.EmailDailyLimit,
		WADelay:         time.Duration(cfg.WADelaySeconds) * time.Second,
		Debug:           cfg.AppDebug,
	}
	for _, ch := range strings.Split(cfg.BroadcastChannels, ",") {
		if ch = strings.ToLower(strings.TrimSpace(ch)); ch == services.ChannelEmail || ch == services.ChannelWhatsApp {
			o.BroadcastChannels = append(o.BroadcastChannels, ch)
		}
	}
	switch cfg.EmailDriver {
	case "smtp":
		if cfg.SMTPHost == "" {
			log.Fatal("EMAIL_DRIVER=smtp tetapi SMTP_HOST kosong")
		}
		o.Email = services.NewSMTPSender(services.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort,
			Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, Encryption: cfg.SMTPEncryption,
			FromAddress: cfg.MailFromAddress, FromName: cfg.MailFromName})
	case "log":
		if !cfg.IsProduction() { // di production "log" berarti email nonaktif, bukan pura-pura terkirim
			o.Email = services.LogSender{Ch: services.ChannelEmail, Secret: cfg.AppDebug}
		}
	}
	switch cfg.WADriver {
	case "gateway":
		if cfg.WAGatewayURL == "" || cfg.WAGatewayToken == "" {
			log.Fatal("WHATSAPP_DRIVER=gateway tetapi WA_GATEWAY_URL / WA_GATEWAY_TOKEN kosong")
		}
		o.WhatsApp = services.NewGatewaySender(services.GatewayConfig{URL: cfg.WAGatewayURL, Token: cfg.WAGatewayToken,
			AuthHeader: cfg.WAGatewayHeader, TargetField: cfg.WAGatewayTarget, MessageField: cfg.WAGatewayMessage,
			Extra: services.ParseExtra(cfg.WAGatewayExtra)})
	case "log":
		if !cfg.IsProduction() {
			o.WhatsApp = services.LogSender{Ch: services.ChannelWhatsApp, Secret: cfg.AppDebug}
		}
	}
	return o
}
