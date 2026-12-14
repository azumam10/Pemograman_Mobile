package services

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"desaku/app/support"
)

// UploadedFile = berkas unggahan yang sudah dibaca ke memori (batas ukuran dijaga pemanggil).
type UploadedFile struct {
	Name string
	Data []byte
}

func (f *UploadedFile) Size() int { return len(f.Data) }

// Storage menyimpan berkas di dua "disk" seperti Laravel:
//   - public: dilayani di /storage/* (foto profil, gambar berita)
//   - private: tidak punya URL publik (dokumen pengajuan bantuan)
type Storage struct{ root string }

func NewStorage(root string) *Storage { return &Storage{root: root} }

func (s *Storage) PublicDir() string  { return filepath.Join(s.root, "app", "public") }
func (s *Storage) PrivateDir() string { return filepath.Join(s.root, "app", "private") }

func (s *Storage) dir(disk string) string {
	if disk == "public" {
		return s.PublicDir()
	}
	return s.PrivateDir()
}

// Put menyimpan berkas dengan nama acak dan mengembalikan path relatif (mis. news/ab12.jpg).
func (s *Storage) Put(disk, folder string, f *UploadedFile, ext string) (string, error) {
	rel := filepath.ToSlash(filepath.Join(folder, support.RandomToken(16)+ext))
	full := filepath.Join(s.dir(disk), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	return rel, os.WriteFile(full, f.Data, 0o640)
}

// PutRaw menyimpan byte dengan nama tertentu (dipakai seeder).
func (s *Storage) PutRaw(disk, rel string, data []byte) error {
	full := filepath.Join(s.dir(disk), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o640)
}

// Delete tidak mengeluh bila berkas sudah tidak ada.
func (s *Storage) Delete(disk, rel string) {
	if rel == "" {
		return
	}
	_ = os.Remove(s.safePath(disk, rel))
}

// Path mengembalikan path berkas di disk, atau "" bila mencoba keluar dari folder disk.
func (s *Storage) Path(disk, rel string) string { return s.safePath(disk, rel) }

func (s *Storage) safePath(disk, rel string) string {
	base := s.dir(disk)
	full := filepath.Join(base, filepath.FromSlash(rel))
	if !strings.HasPrefix(full, filepath.Clean(base)+string(os.PathSeparator)) {
		return ""
	}
	return full
}

// ---------------------------------------------------------------- validasi berkas

// FileKind memeriksa isi berkas (bukan hanya nama): hanya jpg/png/pdf yang dikenal.
// Mengembalikan ekstensi (".jpg"/".png"/".pdf"), mime, dan apakah gambar.
func FileKind(f *UploadedFile) (ext, mime string, isImage bool, ok bool) {
	head := f.Data
	if len(head) > 512 {
		head = head[:512]
	}
	switch m := http.DetectContentType(head); m {
	case "image/jpeg":
		return ".jpg", m, true, true
	case "image/png":
		return ".png", m, true, true
	case "application/pdf":
		return ".pdf", m, false, true
	}
	return "", "", false, false
}

// ValidateUpload menambahkan galat ke validator bila berkas tidak sesuai.
// allowPDF=false → hanya gambar. maxKB = batas ukuran.
func ValidateUpload(v *support.Validator, field, label string, f *UploadedFile, allowPDF bool, maxKB int, optional bool) (ext, mime string, ok bool) {
	if f == nil || len(f.Data) == 0 {
		if !optional {
			v.Add(field, label+" wajib diisi.")
		}
		return "", "", false
	}
	if len(f.Data) > maxKB*1024 {
		v.Add(field, fmt.Sprintf("Ukuran %s maksimal %d KB.", label, maxKB))
		return "", "", false
	}
	ext, mime, isImage, known := FileKind(f)
	if !known || (!allowPDF && !isImage) {
		if allowPDF {
			v.Add(field, label+" harus berformat: jpg, jpeg, png, pdf.")
		} else {
			v.Add(field, label+" harus berupa gambar berformat: jpg, jpeg, png.")
		}
		return "", "", false
	}
	return ext, mime, true
}
