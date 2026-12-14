// Package enums berisi daftar nilai tetap (status, peran, kategori).
// Nilai di database dan REST berupa huruf kecil (needs_fix); di GraphQL menjadi
// HURUF_BESAR (NEEDS_FIX) lewat MarshalGQL/UnmarshalGQL.
package enums

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

func writeEnum(w io.Writer, v string) { _, _ = io.WriteString(w, strconv.Quote(strings.ToUpper(v))) }

func readEnum(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("nilai enum harus berupa string")
	}
	return strings.ToLower(s), nil
}

// ---------------------------------------------------------------- UserRole

type UserRole string

const (
	RoleResident     UserRole = "resident"
	RoleSuperAdmin   UserRole = "super_admin"   // pengelola sistem: semua hak admin + kelola pengguna & peran
	RoleAdmin        UserRole = "admin"         // admin penuh (layanan warga)
	RoleContentAdmin UserRole = "content_admin" // admin konten (kegiatan & berita)
)

func (r UserRole) Label() string {
	switch r {
	case RoleSuperAdmin:
		return "Super Admin"
	case RoleAdmin:
		return "Admin Penuh"
	case RoleContentAdmin:
		return "Admin Konten"
	}
	return "Warga"
}
func (r UserRole) MarshalGQL(w io.Writer) { writeEnum(w, string(r)) }
func (r *UserRole) UnmarshalGQL(v any) error {
	s, err := readEnum(v)
	*r = UserRole(s)
	return err
}

// ---------------------------------------------------------------- VerificationStatus

type VerificationStatus string

const (
	VerificationPending  VerificationStatus = "pending"
	VerificationVerified VerificationStatus = "verified"
	VerificationRejected VerificationStatus = "rejected"
)

func (s VerificationStatus) Label() string {
	switch s {
	case VerificationVerified:
		return "Terverifikasi"
	case VerificationRejected:
		return "Ditolak"
	}
	return "Menunggu Verifikasi"
}

func (s VerificationStatus) Color() string {
	switch s {
	case VerificationVerified:
		return "#1E8E5A"
	case VerificationRejected:
		return "#C62B3B"
	}
	return "#B27A00"
}

// VerificationChartOrder = urutan tetap pada grafik.
func VerificationChartOrder() []VerificationStatus {
	return []VerificationStatus{VerificationVerified, VerificationPending, VerificationRejected}
}

func (s VerificationStatus) MarshalGQL(w io.Writer) { writeEnum(w, string(s)) }
func (s *VerificationStatus) UnmarshalGQL(v any) error {
	x, err := readEnum(v)
	*s = VerificationStatus(x)
	return err
}

// ---------------------------------------------------------------- ApplicationStatus

// ApplicationStatus: FR-21, status pengajuan bantuan.
type ApplicationStatus string

const (
	AppSent      ApplicationStatus = "sent"
	AppVerifying ApplicationStatus = "verifying"
	AppNeedsFix  ApplicationStatus = "needs_fix"
	AppApproved  ApplicationStatus = "approved"
	AppRejected  ApplicationStatus = "rejected"
)

func (s ApplicationStatus) Label() string {
	switch s {
	case AppSent:
		return "Dikirim"
	case AppVerifying:
		return "Sedang Diverifikasi"
	case AppNeedsFix:
		return "Perlu Perbaikan"
	case AppApproved:
		return "Disetujui"
	case AppRejected:
		return "Ditolak"
	}
	return string(s)
}

// Color sama dengan aplikasi mobile (lib/core/app_theme.dart).
func (s ApplicationStatus) Color() string {
	switch s {
	case AppSent:
		return "#2F6FB5"
	case AppVerifying:
		return "#B27A00"
	case AppNeedsFix:
		return "#D2691E"
	case AppApproved:
		return "#1E8E5A"
	case AppRejected:
		return "#C62B3B"
	}
	return "#888888"
}

// Valid true bila nilai dikenal.
func (s ApplicationStatus) Valid() bool {
	switch s {
	case AppSent, AppVerifying, AppNeedsFix, AppApproved, AppRejected:
		return true
	}
	return false
}

// ApplicationChartOrder = urutan tetap pada grafik batang.
func ApplicationChartOrder() []ApplicationStatus {
	return []ApplicationStatus{AppApproved, AppNeedsFix, AppSent, AppVerifying, AppRejected}
}

// RequiresReason FR-24: alasan wajib untuk Perlu Perbaikan dan Ditolak.
func (s ApplicationStatus) RequiresReason() bool { return s == AppNeedsFix || s == AppRejected }

// IsFinal: Disetujui/Ditolak tidak dapat diubah lagi.
func (s ApplicationStatus) IsFinal() bool { return s == AppApproved || s == AppRejected }

// AdminChoices = status yang boleh dipilih admin.
func AdminChoices() []ApplicationStatus {
	return []ApplicationStatus{AppVerifying, AppNeedsFix, AppApproved, AppRejected}
}

func (s ApplicationStatus) MarshalGQL(w io.Writer) { writeEnum(w, string(s)) }
func (s *ApplicationStatus) UnmarshalGQL(v any) error {
	x, err := readEnum(v)
	*s = ApplicationStatus(x)
	return err
}

// ---------------------------------------------------------------- NewsCategory

type NewsCategory string

const (
	NewsBerita     NewsCategory = "berita"
	NewsPengumuman NewsCategory = "pengumuman"
)

func (c NewsCategory) Label() string {
	if c == NewsPengumuman {
		return "Pengumuman"
	}
	return "Berita"
}
func (c NewsCategory) Valid() bool            { return c == NewsBerita || c == NewsPengumuman }
func (c NewsCategory) MarshalGQL(w io.Writer) { writeEnum(w, string(c)) }
func (c *NewsCategory) UnmarshalGQL(v any) error {
	x, err := readEnum(v)
	*c = NewsCategory(x)
	return err
}

// ---------------------------------------------------------------- ActivityStatus

type ActivityStatus string

const (
	ActivityPublished ActivityStatus = "published"
	ActivityCancelled ActivityStatus = "cancelled"
)

func (s ActivityStatus) Label() string {
	if s == ActivityCancelled {
		return "Dibatalkan"
	}
	return "Aktif"
}
func (s ActivityStatus) MarshalGQL(w io.Writer) { writeEnum(w, string(s)) }
func (s *ActivityStatus) UnmarshalGQL(v any) error {
	x, err := readEnum(v)
	*s = ActivityStatus(x)
	return err
}

// ---------------------------------------------------------------- RegistrationStatus

type RegistrationStatus string

const (
	RegistrationRegistered RegistrationStatus = "registered"
	RegistrationCancelled  RegistrationStatus = "cancelled"
)

// ---------------------------------------------------------------- NotifType

type NotifType string

const (
	NotifActivity NotifType = "activity"
	NotifAid      NotifType = "aid"
	NotifNews     NotifType = "news"
	NotifAccount  NotifType = "account"
)

func (t NotifType) MarshalGQL(w io.Writer) { writeEnum(w, string(t)) }
func (t *NotifType) UnmarshalGQL(v any) error {
	x, err := readEnum(v)
	*t = NotifType(x)
	return err
}

// ---------------------------------------------------------------- FieldKind (jenis isian formulir)

type FieldKind string

const (
	KindText      FieldKind = "text"
	KindNumber    FieldKind = "number"
	KindMultiline FieldKind = "multiline"
	KindChoice    FieldKind = "choice"
)

func (k FieldKind) Valid() bool {
	return k == KindText || k == KindNumber || k == KindMultiline || k == KindChoice
}
func (k FieldKind) MarshalGQL(w io.Writer) { writeEnum(w, string(k)) }
func (k *FieldKind) UnmarshalGQL(v any) error {
	x, err := readEnum(v)
	*k = FieldKind(x)
	return err
}
