package services

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

// ---------------------------------------------------------------- log (pengembangan)

// LogSender hanya mencatat pesan ke log server. Dipakai saat saluran belum dikonfigurasi (development).
type LogSender struct {
	Ch     string
	Secret bool // true: isi pesan ikut dicatat (hanya pengembangan, agar OTP bisa dilihat)
}

func (l LogSender) Channel() string { return l.Ch }
func (l LogSender) Send(_ context.Context, to, subject, body string) error {
	if l.Secret {
		log.Printf("[%s→%s] %s\n%s", l.Ch, to, subject, body)
	} else {
		log.Printf("[%s→%s] %s (isi tidak dicatat)", l.Ch, to, subject)
	}
	return nil
}

// ---------------------------------------------------------------- email (SMTP)

// SMTPConfig: cocok untuk Brevo (smtp-relay.brevo.com:587), Gmail (smtp.gmail.com:587 + sandi aplikasi),
// SMTP2GO, Mailgun, dsb. Encryption: starttls (587), tls (465), none (hanya jaringan lokal/uji).
type SMTPConfig struct {
	Host, Port, Username, Password, Encryption string
	FromAddress, FromName                      string
}

type SMTPSender struct{ cfg SMTPConfig }

func NewSMTPSender(cfg SMTPConfig) *SMTPSender { return &SMTPSender{cfg: cfg} }

func (s *SMTPSender) Channel() string { return ChannelEmail }

// cleanHeader membuang CR/LF supaya input tak bisa menyisipkan header baru (header injection).
func cleanHeader(v string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(strings.TrimSpace(v))
}

func (s *SMTPSender) Send(ctx context.Context, to, subject, body string) error {
	to = cleanHeader(to)
	if _, err := mail.ParseAddress(to); err != nil {
		return fmt.Errorf("alamat email tujuan tidak valid")
	}
	from := mail.Address{Name: cleanHeader(s.cfg.FromName), Address: cleanHeader(s.cfg.FromAddress)}

	var msg strings.Builder
	msg.WriteString("From: " + from.String() + "\r\n")
	msg.WriteString("To: " + to + "\r\n")
	msg.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", cleanHeader(subject)) + "\r\n")
	msg.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	enc := base64.StdEncoding.EncodeToString([]byte(strings.ReplaceAll(body, "\n", "\r\n")))
	for len(enc) > 76 {
		msg.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	msg.WriteString(enc + "\r\n")

	addr := net.JoinHostPort(s.cfg.Host, s.cfg.Port)
	d := net.Dialer{Timeout: 15 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("koneksi SMTP gagal: %w", err)
	}
	if s.cfg.Encryption == "tls" {
		conn = tls.Client(conn, &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12})
	}
	_ = conn.SetDeadline(time.Now().Add(45 * time.Second))
	c, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("salam SMTP gagal: %w", err)
	}
	defer c.Close()

	if s.cfg.Encryption == "starttls" {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("server SMTP tidak mendukung STARTTLS (kredensial tidak akan dikirim tanpa enkripsi)")
		}
		if err := c.StartTLS(&tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("STARTTLS gagal: %w", err)
		}
	}
	if s.cfg.Username != "" {
		if s.cfg.Encryption == "none" {
			return errors.New("login SMTP tanpa enkripsi ditolak")
		}
		if err := c.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)); err != nil {
			return fmt.Errorf("login SMTP gagal: %w", err)
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return fmt.Errorf("pengirim ditolak: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("penerima ditolak: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := io.WriteString(w, msg.String()); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// ---------------------------------------------------------------- WhatsApp (gateway HTTP)

// GatewayConfig menggambarkan gateway WhatsApp berbasis HTTP POST form. Bentuk umum yang dipakai banyak
// penyedia: header token + field nomor tujuan + field pesan. Nama field dapat diatur lewat .env sehingga
// tidak terkunci ke satu penyedia.
type GatewayConfig struct {
	URL, Token, AuthHeader, TargetField, MessageField string
	Extra                                             url.Values // field tetap tambahan, mis. countryCode=62
}

type GatewaySender struct {
	cfg    GatewayConfig
	client *http.Client
}

func NewGatewaySender(cfg GatewayConfig) *GatewaySender {
	return &GatewaySender{cfg: cfg, client: &http.Client{Timeout: 20 * time.Second}}
}

func (g *GatewaySender) Channel() string { return ChannelWhatsApp }

func (g *GatewaySender) Send(ctx context.Context, to, _, body string) error {
	form := url.Values{}
	for k, v := range g.cfg.Extra {
		form[k] = v
	}
	form.Set(g.cfg.TargetField, to)
	form.Set(g.cfg.MessageField, body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.cfg.URL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set(g.cfg.AuthHeader, g.cfg.Token)
	res, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("gateway WhatsApp tidak terjangkau: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("gateway WhatsApp membalas HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(raw)))
	}
	// Banyak gateway membalas 200 dengan {"status":false,"reason":"..."} saat gagal: jangan dianggap sukses.
	low := strings.ToLower(string(raw))
	if strings.Contains(low, `"status":false`) || strings.Contains(low, `"status": false`) || strings.Contains(low, `"success":false`) {
		return fmt.Errorf("gateway WhatsApp menolak pesan: %s", strings.TrimSpace(string(raw)))
	}
	return nil
}

// ParseExtra memecah "k=v&k2=v2" menjadi url.Values.
func ParseExtra(s string) url.Values {
	v, _ := url.ParseQuery(s)
	return v
}
