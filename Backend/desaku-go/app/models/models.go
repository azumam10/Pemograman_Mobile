// Package models mewakili tabel database (padanan app/Models di Laravel).
// Metode bantu (IsPast, CanCancel, …) juga dipakai langsung oleh GraphQL dan REST,
// sehingga aturan turunan hanya ditulis sekali.
package models

import (
	"context"
	"reflect"
	"sort"
	"time"

	"desaku/app/enums"
	"desaku/app/support"

	"gorm.io/gorm/schema"
)

func init() {
	schema.RegisterSerializer("encrypted", encryptedSerializer{})
}

// encryptedSerializer menyimpan kolom teks terenkripsi (AES-GCM) dan membacanya kembali
// sebagai teks biasa. Dipakai untuk NIK dan No. KK.
type encryptedSerializer struct{}

func (encryptedSerializer) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) error {
	var enc string
	switch v := dbValue.(type) {
	case nil:
		return nil
	case string:
		enc = v
	case []byte:
		enc = string(v)
	}
	plain, err := support.Decrypt(enc)
	if err != nil {
		return err
	}
	field.ReflectValueOf(ctx, dst).SetString(plain)
	return nil
}

func (encryptedSerializer) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	s, _ := fieldValue.(string)
	if s == "" {
		return nil, nil
	}
	return support.Encrypt(s)
}

// ---------------------------------------------------------------- User

type User struct {
	ID                 int                      `gorm:"primaryKey"`
	Name               string                   `gorm:"size:100;not null"`
	Email              *string                  `gorm:"size:150;uniqueIndex"`
	Phone              *string                  `gorm:"size:20;uniqueIndex"`
	NIK                string                   `gorm:"column:nik;type:text;serializer:encrypted"`
	NIKHash            *string                  `gorm:"column:nik_hash;size:64;uniqueIndex"`
	KK                 string                   `gorm:"column:kk;type:text;serializer:encrypted"`
	Password           string                   `gorm:"size:100;not null"`
	Role               enums.UserRole           `gorm:"size:20;not null;index"`
	VerificationStatus enums.VerificationStatus `gorm:"size:20;not null;index"`
	RejectReason       *string
	PhotoPath          *string
	VerifiedAt         *time.Time
	VerifiedBy         *int
	// DisabledAt != nil: akun dinonaktifkan (tidak bisa masuk, token dicabut). Data tidak dihapus.
	DisabledAt   *time.Time
	LastActiveAt *time.Time `gorm:"-"` // diisi daftar pengguna dari pemakaian token terakhir

	// Kontak untuk pemberitahuan di luar aplikasi. Email baru dipakai setelah diverifikasi dengan kode.
	ContactEmail           *string `gorm:"size:150"`
	ContactEmailVerifiedAt *time.Time
	// Opt-out (bukan opt-in) agar nilai default false aman di GORM. Warga bisa mematikan tiap saluran.
	WhatsappOptOut bool
	EmailOptOut    bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u *User) NotifyWhatsapp() bool { return !u.WhatsappOptOut }
func (u *User) NotifyEmail() bool    { return !u.EmailOptOut }

// ContactEmailVerified true bila email kontak sudah dikonfirmasi dengan kode.
func (u *User) ContactEmailVerified() bool {
	return u.ContactEmail != nil && u.ContactEmailVerifiedAt != nil
}

func (u *User) IsResident() bool { return u.Role == enums.RoleResident }
func (u *User) IsVerified() bool {
	return u.IsResident() && u.VerificationStatus == enums.VerificationVerified
}
func (u *User) IsStaff() bool {
	return u.Role == enums.RoleSuperAdmin || u.Role == enums.RoleAdmin || u.Role == enums.RoleContentAdmin
}

// HasFullAccess: hak admin penuh (layanan warga, program, log). Super Admin mencakup semuanya.
func (u *User) HasFullAccess() bool {
	return u.Role == enums.RoleSuperAdmin || u.Role == enums.RoleAdmin
}
func (u *User) IsSuperAdmin() bool { return u.Role == enums.RoleSuperAdmin }
func (u *User) IsDisabled() bool   { return u.DisabledAt != nil }

func (u *User) NIKMasked() *string {
	if u.NIK == "" {
		return nil
	}
	return support.Ptr(support.Mask(u.NIK))
}
func (u *User) KKMasked() *string {
	if u.KK == "" {
		return nil
	}
	return support.Ptr(support.Mask(u.KK))
}

func (u *User) PhotoURL(ctx context.Context) *string {
	if u.PhotoPath == nil || *u.PhotoPath == "" {
		return nil
	}
	return support.Ptr(support.BaseURL(ctx) + "/storage/" + *u.PhotoPath)
}

// PhoneValue = nomor HP atau string kosong (GraphQL/REST).
func (u *User) PhoneValue() string {
	if u.Phone == nil {
		return ""
	}
	return *u.Phone
}

// ---------------------------------------------------------------- token & OTP & perangkat

// PersonalAccessToken = token API (padanan Sanctum). Yang disimpan hanya hash SHA-256.
type PersonalAccessToken struct {
	ID         int    `gorm:"primaryKey"`
	UserID     int    `gorm:"index;not null"`
	Name       string `gorm:"size:60"`
	TokenHash  string `gorm:"size:64;uniqueIndex;not null"`
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

type VerificationCode struct {
	ID         int    `gorm:"primaryKey"`
	Phone      string `gorm:"size:20;index;not null"`
	Purpose    string `gorm:"size:30;not null"`
	CodeHash   string `gorm:"size:100;not null"`
	Attempts   int
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

type DeviceToken struct {
	ID        int    `gorm:"primaryKey"`
	UserID    int    `gorm:"index;not null"`
	Token     string `gorm:"size:512;uniqueIndex;not null"`
	Platform  string `gorm:"size:20;default:android"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ---------------------------------------------------------------- Notification

type Notification struct {
	ID        string          `gorm:"primaryKey;size:36"`
	UserID    int             `gorm:"index;not null"`
	Type      enums.NotifType `gorm:"size:20;not null"`
	Title     string          `gorm:"size:255;not null"`
	Body      string          `gorm:"type:text"`
	TargetID  *string         `gorm:"size:40"`
	ReadAt    *time.Time
	CreatedAt time.Time `gorm:"index"`
}

func (n *Notification) Read() bool { return n.ReadAt != nil }

// Time dipakai REST/GraphQL sebagai waktu notifikasi.
func (n *Notification) Time() time.Time { return n.CreatedAt }

// ---------------------------------------------------------------- Activity

type Activity struct {
	ID          int                  `gorm:"primaryKey"`
	Title       string               `gorm:"size:150;not null"`
	Description string               `gorm:"type:text;not null"`
	StartsAt    time.Time            `gorm:"index;not null"`
	Location    string               `gorm:"size:150;not null"`
	Organizer   string               `gorm:"size:150;not null"`
	Category    string               `gorm:"size:60;index;not null"`
	Quota       int                  `gorm:"not null"`
	Status      enums.ActivityStatus `gorm:"size:20;default:published;index"`
	CreatedBy   *int
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Diisi service, bukan kolom database.
	Registered   int  `gorm:"-"`
	IsRegistered bool `gorm:"-"`
}

func (a *Activity) IsPast() bool      { return a.StartsAt.Before(support.Now()) }
func (a *Activity) IsCancelled() bool { return a.Status == enums.ActivityCancelled }
func (a *Activity) Remaining() int {
	if r := a.Quota - a.Registered; r > 0 {
		return r
	}
	return 0
}
func (a *Activity) IsFull() bool { return a.Registered >= a.Quota }

// CancelDeadline: pembatalan hanya sampai 24 jam sebelum kegiatan dimulai.
func (a *Activity) CancelDeadline() time.Time { return a.StartsAt.Add(-24 * time.Hour) }
func (a *Activity) CanCancel() bool           { return support.Now().Before(a.CancelDeadline()) }

type ActivityRegistration struct {
	ID           int                      `gorm:"primaryKey"`
	UserID       int                      `gorm:"not null;uniqueIndex:uq_user_activity"`
	ActivityID   int                      `gorm:"not null;uniqueIndex:uq_user_activity;index"`
	Status       enums.RegistrationStatus `gorm:"size:20;default:registered;index"`
	RegisteredAt time.Time
	CancelledAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time

	User *User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

// ---------------------------------------------------------------- Bantuan

// FormField = definisi satu isian formulir dinamis pada program bantuan.
type FormField struct {
	Key     string          `json:"key"`
	Label   string          `json:"label"`
	Kind    enums.FieldKind `json:"kind"`
	Hint    *string         `json:"hint,omitempty"`
	Options []string        `json:"options,omitempty"`
}

type AidProgram struct {
	ID                int         `gorm:"primaryKey"`
	Name              string      `gorm:"size:150;not null"`
	Description       string      `gorm:"type:text;not null"`
	Icon              string      `gorm:"size:60;default:volunteer_activism"`
	Requirements      []string    `gorm:"serializer:json;type:text"`
	FormFields        []FormField `gorm:"serializer:json;type:text"`
	RequiredDocuments []string    `gorm:"serializer:json;type:text"`
	PeriodStart       time.Time   `gorm:"type:date;not null"`
	PeriodEnd         time.Time   `gorm:"type:date;not null"`
	IsActive          bool        `gorm:"default:true"`
	CreatedAt         time.Time
	UpdatedAt         time.Time

	MyApplicationID   *int `gorm:"-"`
	ApplicationsCount int  `gorm:"-"`
}

func (p *AidProgram) start() string { return p.PeriodStart.Format("2006-01-02") }
func (p *AidProgram) end() string   { return p.PeriodEnd.Format("2006-01-02") }

func (p *AidProgram) NotStarted() bool { return support.Today() < p.start() }
func (p *AidProgram) IsOpen() bool {
	t := support.Today()
	return p.IsActive && t >= p.start() && t <= p.end()
}

// PeriodStartDate / PeriodEndDate = YYYY-MM-DD.
func (p *AidProgram) PeriodStartDate() string { return p.start() }
func (p *AidProgram) PeriodEndDate() string   { return p.end() }

type AidApplication struct {
	ID           int                     `gorm:"primaryKey"`
	UserID       int                     `gorm:"not null;uniqueIndex:uq_user_program"`
	AidProgramID int                     `gorm:"not null;uniqueIndex:uq_user_program;index"`
	Data         map[string]string       `gorm:"serializer:json;type:text"`
	Status       enums.ApplicationStatus `gorm:"size:20;default:sent;index"`
	StatusReason *string
	SubmittedAt  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time

	User      *User                      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Program   *AidProgram                `gorm:"foreignKey:AidProgramID;constraint:OnDelete:CASCADE"`
	Documents []ApplicationDocument      `gorm:"foreignKey:AidApplicationID;constraint:OnDelete:CASCADE"`
	History   []ApplicationStatusHistory `gorm:"foreignKey:AidApplicationID;constraint:OnDelete:CASCADE"`
}

func (a *AidApplication) StatusLabel() string { return a.Status.Label() }

// Answer = satu isian jawaban warga beserta labelnya.
type Answer struct {
	Key   string
	Label string
	Value string
}

// Answers mengurutkan jawaban mengikuti urutan form_fields program (bila program dimuat).
func (a *AidApplication) Answers() []*Answer {
	out := []*Answer{}
	seen := map[string]bool{}
	if a.Program != nil {
		for _, f := range a.Program.FormFields {
			if v, ok := a.Data[f.Key]; ok {
				out = append(out, &Answer{Key: f.Key, Label: f.Label, Value: v})
				seen[f.Key] = true
			}
		}
	}
	rest := []string{}
	for k := range a.Data {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		out = append(out, &Answer{Key: k, Label: k, Value: a.Data[k]})
	}
	return out
}

type ApplicationStatusHistory struct {
	ID               int                     `gorm:"primaryKey"`
	AidApplicationID int                     `gorm:"index;not null"`
	Status           enums.ApplicationStatus `gorm:"size:20;not null"`
	Reason           *string
	ChangedBy        *int
	CreatedAt        time.Time
}

func (h *ApplicationStatusHistory) StatusLabel() string { return h.Status.Label() }
func (h *ApplicationStatusHistory) Time() time.Time     { return h.CreatedAt }

type ApplicationDocument struct {
	ID               int    `gorm:"primaryKey"`
	AidApplicationID int    `gorm:"index;not null"`
	Label            string `gorm:"size:255;not null"`
	OriginalName     string `gorm:"size:255;not null"`
	Path             string `gorm:"size:255;not null"`
	Mime             string `gorm:"size:100"`
	Size             int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (d *ApplicationDocument) FileName() string { return d.OriginalName }
func (d *ApplicationDocument) SizeBytes() int   { return d.Size }

// DownloadURL mengarah ke endpoint REST (berkas butuh header Bearer, tidak bisa lewat GraphQL).
func (d *ApplicationDocument) DownloadURL(ctx context.Context) string {
	return support.BaseURL(ctx) + "/api/v1/applications/" + itoa(d.AidApplicationID) + "/documents/" + itoa(d.ID)
}

// ---------------------------------------------------------------- Berita & log

type News struct {
	ID          int                `gorm:"primaryKey"`
	Title       string             `gorm:"size:200;not null"`
	Body        string             `gorm:"type:text;not null"`
	Category    enums.NewsCategory `gorm:"size:20;index;not null"`
	ImagePath   *string
	PublishedAt time.Time `gorm:"index;not null"`
	AuthorID    *int
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Author *User `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`
}

func (n *News) Excerpt() string       { return support.FirstLine(n.Body) }
func (n *News) CategoryLabel() string { return n.Category.Label() }
func (n *News) AuthorName() string {
	if n.Author != nil && n.Author.Name != "" {
		return n.Author.Name
	}
	return "Admin Desa"
}
func (n *News) ImageURL(ctx context.Context) *string {
	if n.ImagePath == nil || *n.ImagePath == "" {
		return nil
	}
	return support.Ptr(support.BaseURL(ctx) + "/storage/" + *n.ImagePath)
}

// ActivityLog FR-30: log aktivitas admin.
type ActivityLog struct {
	ID          int     `gorm:"primaryKey"`
	AdminID     *int    `gorm:"index"`
	Action      string  `gorm:"size:60;index;not null"`
	SubjectType *string `gorm:"size:60"`
	SubjectID   *int
	Description string    `gorm:"type:text;not null"`
	CreatedAt   time.Time `gorm:"index"`

	Admin *User `gorm:"foreignKey:AdminID;constraint:OnDelete:SET NULL"`
}

// Delivery = satu pesan di luar aplikasi (email/WhatsApp) dalam antrean pengiriman.
// Antrean disimpan di database agar tidak hilang saat server restart, dan agar batas harian
// layanan gratis (mis. 300 email/hari) bisa dihormati dengan menunda sisanya ke esok hari.
type Delivery struct {
	ID            int    `gorm:"primaryKey"`
	UserID        *int   `gorm:"index"`
	Channel       string `gorm:"size:20;index:idx_delivery_due,priority:1;not null"` // email | whatsapp
	Kind          string `gorm:"size:20;not null"`                                   // otp | status | account | activity | news | verify
	Recipient     string `gorm:"size:190;not null"`
	Subject       string `gorm:"size:255"`
	Body          string `gorm:"type:text"`
	Priority      int    `gorm:"index:idx_delivery_due,priority:3"`                  // OTP lebih dulu daripada siaran
	Status        string `gorm:"size:20;index:idx_delivery_due,priority:2;not null"` // pending | sent | failed | skipped
	Attempts      int
	MaxAttempts   int
	NextAttemptAt time.Time
	ExpiresAt     *time.Time
	Fallback      string `gorm:"size:100"` // saluran cadangan (dipisah koma) bila saluran ini gagal
	LastError     *string
	SentAt        *time.Time
	CreatedAt     time.Time `gorm:"index"`
}

// All = daftar model untuk AutoMigrate (urutan: induk dulu).
func All() []any {
	return []any{
		&User{}, &PersonalAccessToken{}, &VerificationCode{}, &DeviceToken{}, &Notification{},
		&Activity{}, &ActivityRegistration{},
		&AidProgram{}, &AidApplication{}, &ApplicationStatusHistory{}, &ApplicationDocument{},
		&News{}, &ActivityLog{}, &Delivery{},
	}
}
