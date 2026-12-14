package resolvers

import (
	"context"
	"io"
	"strings"
	"time"

	"desaku/app/graphql/model"
	"desaku/app/http/middleware"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"

	"github.com/99designs/gqlgen/graphql"
)

// Resolver memegang service container. Dipakai gqlgen sebagai akar resolver.
type Resolver struct {
	S *services.Services
	L *middleware.Limits
}

func me(ctx context.Context) *models.User { return middleware.UserFrom(ctx) }
func tokenID(ctx context.Context) int     { return middleware.TokenIDFrom(ctx) }

func msg(m string) *model.MessageResult { return &model.MessageResult{Message: m} }

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

// ptrs mengubah []T menjadi []*T (gqlgen memakai slice pointer).
func ptrs[T any](in []T) []*T {
	out := make([]*T, len(in))
	for i := range in {
		out[i] = &in[i]
	}
	return out
}

// readUpload membaca unggahan ke memori dengan batas ukuran (maxBytes+1 dibaca agar ukuran berlebih terdeteksi).
func readUpload(u graphql.Upload, maxBytes int64) (*services.UploadedFile, error) {
	data, err := io.ReadAll(io.LimitReader(u.File, maxBytes+1))
	if err != nil {
		return nil, err
	}
	return &services.UploadedFile{Name: u.Filename, Data: data}, nil
}

// readDocuments: setiap dokumen maksimal 10 MB (+1 byte agar service menolak yang kelebihan).
func readDocuments(in []*model.DocumentInput) (map[int]*services.UploadedFile, error) {
	out := map[int]*services.UploadedFile{}
	for _, d := range in {
		f, err := readUpload(d.File, 10*1024*1024)
		if err != nil {
			return nil, err
		}
		out[d.Index] = f
	}
	return out, nil
}

func answersMap(in []*model.AnswerInput) map[string]string {
	out := make(map[string]string, len(in))
	for _, a := range in {
		out[a.Key] = a.Value
	}
	return out
}

func parseDate(field, s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", s, support.Location)
	if err != nil {
		v := support.NewValidator()
		v.Add(field, "Format tanggal harus YYYY-MM-DD.")
		return time.Time{}, v.Err()
	}
	return t, nil
}

func programInput(in model.AidProgramInput) (services.ProgramInput, error) {
	start, err := parseDate("period_start", in.PeriodStart)
	if err != nil {
		return services.ProgramInput{}, err
	}
	end, err := parseDate("period_end", in.PeriodEnd)
	if err != nil {
		return services.ProgramInput{}, err
	}
	fields := make([]models.FormField, len(in.FormFields))
	for i, f := range in.FormFields {
		fields[i] = *f
	}
	return services.ProgramInput{
		Name: in.Name, Description: in.Description, Icon: in.Icon,
		Requirements: in.Requirements, RequiredDocs: in.RequiredDocuments, FormFields: fields,
		PeriodStart: start, PeriodEnd: end, IsActive: in.IsActive,
	}, nil
}

func activityInput(in model.ActivityInput) services.ActivityInput {
	return services.ActivityInput{Title: in.Title, Description: in.Description, StartsAt: in.StartsAt,
		Location: in.Location, Organizer: in.Organizer, Category: in.Category, Quota: in.Quota}
}

func newsInput(in model.NewsInput) (services.NewsInput, error) {
	out := services.NewsInput{Title: in.Title, Body: in.Body, Category: in.Category, PublishedAt: in.PublishedAt}
	if in.Image != nil {
		f, err := readUpload(*in.Image, 5*1024*1024)
		if err != nil {
			return out, err
		}
		out.Image = f
	}
	return out, nil
}

// loginKey: percobaan dihitung per kombinasi IP + identitas (cegah tebak kata sandi satu akun).
func loginKey(ctx context.Context, identity string) string {
	return middleware.ClientIPFrom(ctx) + "|" + strings.ToLower(strings.TrimSpace(identity))
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
