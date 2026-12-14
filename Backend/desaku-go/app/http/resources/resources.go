// Package resources membentuk JSON REST yang identik dengan app/Http/Resources di Laravel,
// sehingga aplikasi Flutter lama tetap berjalan tanpa perubahan.
package resources

import (
	"context"

	"desaku/app/models"
	"desaku/app/support"
)

type M = map[string]any

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func User(ctx context.Context, u *models.User) M {
	var nik, kk any
	if u.NIK != "" {
		nik = support.Mask(u.NIK)
	}
	if u.KK != "" {
		kk = support.Mask(u.KK)
	}
	return M{
		"id": u.ID, "name": u.Name, "nik_masked": nik, "kk_masked": kk, "phone": u.Phone,
		"verification_status": u.VerificationStatus, "reject_reason": u.RejectReason, "photo_url": u.PhotoURL(ctx),
	}
}

func News(ctx context.Context, n *models.News) M {
	return M{
		"id": n.ID, "title": n.Title, "body": n.Body, "excerpt": n.Excerpt(),
		"category": n.Category, "category_label": n.Category.Label(), "image_url": n.ImageURL(ctx),
		"published_at": support.ISO(n.PublishedAt), "author": n.AuthorName(),
	}
}

func Activity(a *models.Activity) M {
	return M{
		"id": a.ID, "title": a.Title, "description": a.Description, "starts_at": support.ISO(a.StartsAt),
		"location": a.Location, "organizer": a.Organizer, "category": a.Category, "quota": a.Quota,
		"registered": a.Registered, "remaining": a.Remaining(), "is_full": a.IsFull(),
		"is_past": a.IsPast(), "is_cancelled": a.IsCancelled(),
		"cancel_deadline": support.ISO(a.CancelDeadline()), "can_cancel": a.CanCancel(),
		"is_registered": a.IsRegistered,
	}
}

func Program(p *models.AidProgram) M {
	return M{
		"id": p.ID, "name": p.Name, "description": p.Description, "icon": p.Icon,
		"requirements": orEmpty(p.Requirements), "form_fields": orEmpty(p.FormFields),
		// urutan ini = nomor kolom documents[0], documents[1], … saat mengunggah
		"required_documents": orEmpty(p.RequiredDocuments),
		"period_start":       p.PeriodStartDate(), "period_end": p.PeriodEndDate(),
		"is_open": p.IsOpen(), "not_started": p.NotStarted(), "my_application_id": p.MyApplicationID,
	}
}

func Application(ctx context.Context, a *models.AidApplication) M {
	docs := make([]M, 0, len(a.Documents))
	for _, d := range a.Documents {
		docs = append(docs, M{
			"id": d.ID, "label": d.Label, "file_name": d.OriginalName, "size_bytes": d.Size,
			"download_url": d.DownloadURL(ctx),
		})
	}
	hist := make([]M, 0, len(a.History))
	for _, h := range a.History {
		hist = append(hist, M{
			"status": h.Status, "status_label": h.Status.Label(), "reason": h.Reason, "time": support.ISO(h.CreatedAt),
		})
	}
	out := M{
		"id": a.ID, "program_id": a.AidProgramID,
		"answers": a.Data, // bukan "data": kunci itu dipakai pembungkus respons
		"status":  a.Status, "status_label": a.Status.Label(), "reason": a.StatusReason,
		"submitted_at": support.ISO(a.SubmittedAt), "documents": docs, "history": hist,
	}
	if a.Program != nil {
		out["program"] = Program(a.Program)
	}
	if a.Data == nil {
		out["answers"] = M{}
	}
	return out
}

func Notification(n *models.Notification) M {
	return M{
		"id": n.ID, "title": n.Title, "body": n.Body, "type": n.Type, "target_id": n.TargetID,
		"read": n.Read(), "time": support.ISO(n.CreatedAt),
	}
}

// Meta untuk daftar berhalaman (subset meta Laravel yang dibaca klien).
func Meta(p support.Page) M {
	return M{"current_page": p.Page, "per_page": p.PerPage, "last_page": p.LastPage(), "total": p.Total}
}
