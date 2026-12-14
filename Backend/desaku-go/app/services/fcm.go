package services

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"desaku/app/models"

	"gorm.io/gorm"
)

// FCM = push notification lewat Firebase Cloud Messaging HTTP v1.
// Nonaktif sampai FCM_PROJECT_ID dan FCM_CREDENTIALS (service account JSON) diisi.
// BELUM DIUJI dengan project Firebase sungguhan.
type FCM struct {
	projectID string
	credPath  string
	queue     chan pushJob
	client    *http.Client

	mu       sync.Mutex
	token    string
	tokenExp time.Time
}

type pushJob struct {
	userID      int
	title, body string
	data        map[string]string
	tries       int
}

func NewFCM(projectID, credPath string) *FCM {
	return &FCM{projectID: projectID, credPath: credPath, queue: make(chan pushJob, 1024),
		client: &http.Client{Timeout: 10 * time.Second}}
}

func (f *FCM) Enabled() bool {
	if f == nil || f.projectID == "" || f.credPath == "" {
		return false
	}
	_, err := os.Stat(f.credPath)
	return err == nil
}

// Enqueue tidak pernah memblokir permintaan: bila antrean penuh, push dilewati (riwayat tetap tersimpan).
func (f *FCM) Enqueue(userID int, title, body string, data map[string]string) {
	select {
	case f.queue <- pushJob{userID: userID, title: title, body: body, data: data}:
	default:
		log.Printf("antrean push penuh, push untuk user %d dilewati", userID)
	}
}

// Run memproses antrean; tiap tugas dicoba maksimal 3 kali.
func (f *FCM) Run(ctx context.Context, db *gorm.DB) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-f.queue:
			if err := f.deliver(ctx, db, job); err != nil {
				job.tries++
				if job.tries < 3 {
					time.AfterFunc(time.Duration(job.tries)*5*time.Second, func() {
						select {
						case f.queue <- job:
						default:
						}
					})
				} else {
					log.Printf("FCM gagal setelah 3 percobaan: %v", err)
				}
			}
		}
	}
}

func (f *FCM) deliver(ctx context.Context, db *gorm.DB, job pushJob) error {
	var tokens []string
	db.Model(&models.DeviceToken{}).Where("user_id = ?", job.userID).Pluck("token", &tokens)
	if len(tokens) == 0 {
		return nil
	}
	access, err := f.accessToken(ctx)
	if err != nil {
		return err
	}
	endpoint := "https://fcm.googleapis.com/v1/projects/" + f.projectID + "/messages:send"
	for _, tk := range tokens {
		payload, _ := json.Marshal(map[string]any{"message": map[string]any{
			"token":        tk,
			"notification": map[string]string{"title": job.title, "body": job.body},
			"data":         job.data,
		}})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+access)
		req.Header.Set("Content-Type", "application/json")
		res, err := f.client.Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound { // token perangkat sudah tidak berlaku
			db.Where("token = ?", tk).Delete(&models.DeviceToken{})
		}
	}
	return nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (f *FCM) accessToken(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.token != "" && time.Now().Before(f.tokenExp) {
		return f.token, nil
	}
	raw, err := os.ReadFile(f.credPath)
	if err != nil {
		return "", err
	}
	var cred struct {
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
	}
	if err := json.Unmarshal(raw, &cred); err != nil {
		return "", err
	}
	block, _ := pem.Decode([]byte(cred.PrivateKey))
	if block == nil {
		return "", fmt.Errorf("private_key FCM tidak valid")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("private_key FCM bukan RSA")
	}

	now := time.Now().Unix()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{
		"iss": cred.ClientEmail, "scope": "https://www.googleapis.com/auth/firebase.messaging",
		"aud": "https://oauth2.googleapis.com/token", "iat": now, "exp": now + 3600,
	})
	unsigned := b64(header) + "." + b64(claims)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}

	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {unsigned + "." + b64(sig)}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := f.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("gagal mengambil access token FCM (status %d)", res.StatusCode)
	}
	f.token, f.tokenExp = out.AccessToken, time.Now().Add(50*time.Minute)
	return f.token, nil
}
