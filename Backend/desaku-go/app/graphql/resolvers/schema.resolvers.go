package resolvers

// THIS CODE WILL BE UPDATED WITH SCHEMA CHANGES. PREVIOUS IMPLEMENTATION FOR SCHEMA CHANGES WILL BE KEPT IN THE COMMENT SECTION. IMPLEMENTATION FOR UNCHANGED SCHEMA WILL BE KEPT.

import (
	"context"
	"desaku/app/enums"
	"desaku/app/graphql/generated"
	"desaku/app/graphql/model"
	"desaku/app/http/middleware"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
)

// Register is the resolver for the register field.
func (r *mutationResolver) Register(ctx context.Context, input model.RegisterInput) (*model.AuthPayload, error) {
	if err := r.L.Register.Check(middleware.ClientIPFrom(ctx)); err != nil {
		return nil, err
	}
	u, tok, err := r.S.Auth.Register(services.RegisterInput{
		Name: input.Name, NIK: input.Nik, KK: input.Kk, Phone: input.Phone, Password: input.Password,
	})
	if err != nil {
		return nil, err
	}
	return &model.AuthPayload{Token: tok, User: u}, nil
}

// Login is the resolver for the login field.
func (r *mutationResolver) Login(ctx context.Context, identifier string, password string) (*model.AuthPayload, error) {
	if err := r.L.Login.Check(loginKey(ctx, identifier)); err != nil {
		return nil, err
	}
	u, tok, err := r.S.Auth.Login(identifier, password)
	if err != nil {
		return nil, err
	}
	return &model.AuthPayload{Token: tok, User: u}, nil
}

// AdminLogin is the resolver for the adminLogin field.
func (r *mutationResolver) AdminLogin(ctx context.Context, email string, password string) (*model.AuthPayload, error) {
	if err := r.L.Login.Check(loginKey(ctx, email)); err != nil {
		return nil, err
	}
	u, tok, err := r.S.Auth.AdminLogin(email, password)
	if err != nil {
		return nil, err
	}
	return &model.AuthPayload{Token: tok, User: u}, nil
}

// ForgotPassword is the resolver for the forgotPassword field.
func (r *mutationResolver) ForgotPassword(ctx context.Context, phone string) (*model.OtpRequestResult, error) {
	if err := r.L.OTP.Check("forgot|" + middleware.ClientIPFrom(ctx)); err != nil {
		return nil, err
	}
	code, err := r.S.Auth.ForgotPassword(phone)
	if err != nil {
		return nil, err
	}
	return &model.OtpRequestResult{Message: "Jika nomor terdaftar, kode OTP telah dikirim.", DebugCode: code}, nil
}

// ResetPassword is the resolver for the resetPassword field.
func (r *mutationResolver) ResetPassword(ctx context.Context, phone string, code string, password string) (*model.MessageResult, error) {
	if err := r.L.OTP.Check("reset|" + middleware.ClientIPFrom(ctx)); err != nil {
		return nil, err
	}
	if err := r.S.Auth.ResetPassword(phone, code, password); err != nil {
		return nil, err
	}
	return msg("Kata sandi berhasil diubah. Silakan masuk kembali."), nil
}

// Logout is the resolver for the logout field.
func (r *mutationResolver) Logout(ctx context.Context) (*model.MessageResult, error) {
	if err := r.S.Auth.Logout(tokenID(ctx)); err != nil {
		return nil, err
	}
	return msg("Berhasil keluar."), nil
}

// UpdatePhone is the resolver for the updatePhone field.
func (r *mutationResolver) UpdatePhone(ctx context.Context, phone string) (*models.User, error) {
	return r.S.Profile.UpdatePhone(me(ctx), phone)
}

// UploadPhoto is the resolver for the uploadPhoto field.
func (r *mutationResolver) UploadPhoto(ctx context.Context, photo graphql.Upload) (*models.User, error) {
	f, err := readUpload(photo, 5*1024*1024)
	if err != nil {
		return nil, err
	}
	return r.S.Profile.SetPhoto(me(ctx), f)
}

// RequestEmailVerification is the resolver for the requestEmailVerification field.
func (r *mutationResolver) RequestEmailVerification(ctx context.Context, email string) (*model.MessageResult, error) {
	if err := r.L.OTP.Check("verify-email|" + middleware.ClientIPFrom(ctx)); err != nil {
		return nil, err
	}
	if err := r.S.Profile.RequestEmailVerification(me(ctx), email); err != nil {
		return nil, err
	}
	return &model.MessageResult{Message: "Kode konfirmasi telah dikirim ke email Anda."}, nil
}

// ConfirmEmail is the resolver for the confirmEmail field.
func (r *mutationResolver) ConfirmEmail(ctx context.Context, code string) (*models.User, error) {
	if err := r.L.OTP.Check("confirm-email|" + middleware.ClientIPFrom(ctx)); err != nil {
		return nil, err
	}
	return r.S.Profile.ConfirmEmail(me(ctx), code)
}

// RemoveContactEmail is the resolver for the removeContactEmail field.
func (r *mutationResolver) RemoveContactEmail(ctx context.Context) (*models.User, error) {
	return r.S.Profile.RemoveEmail(me(ctx))
}

// SetNotificationPrefs is the resolver for the setNotificationPrefs field.
func (r *mutationResolver) SetNotificationPrefs(ctx context.Context, whatsapp bool, email bool) (*models.User, error) {
	return r.S.Profile.SetNotificationPrefs(me(ctx), whatsapp, email)
}

// SaveDeviceToken is the resolver for the saveDeviceToken field.
func (r *mutationResolver) SaveDeviceToken(ctx context.Context, token string, platform *string) (*model.MessageResult, error) {
	p := ""
	if platform != nil {
		p = *platform
	}
	if err := r.S.Profile.SaveDeviceToken(me(ctx).ID, token, p); err != nil {
		return nil, err
	}
	return msg("Token perangkat disimpan."), nil
}

// RemoveDeviceToken is the resolver for the removeDeviceToken field.
func (r *mutationResolver) RemoveDeviceToken(ctx context.Context, token string) (*model.MessageResult, error) {
	if err := r.S.Profile.RemoveDeviceToken(me(ctx).ID, token); err != nil {
		return nil, err
	}
	return msg("Token perangkat dihapus."), nil
}

// RegisterForActivity is the resolver for the registerForActivity field.
func (r *mutationResolver) RegisterForActivity(ctx context.Context, activityID int) (*models.Activity, error) {
	return r.S.Activities.Register(me(ctx), activityID)
}

// CancelActivityRegistration is the resolver for the cancelActivityRegistration field.
func (r *mutationResolver) CancelActivityRegistration(ctx context.Context, activityID int) (*models.Activity, error) {
	return r.S.Activities.Cancel(me(ctx), activityID)
}

// SubmitApplication is the resolver for the submitApplication field.
func (r *mutationResolver) SubmitApplication(ctx context.Context, programID int, answers []*model.AnswerInput, documents []*model.DocumentInput) (*models.AidApplication, error) {
	files, err := readDocuments(documents)
	if err != nil {
		return nil, err
	}
	return r.S.Aid.Submit(me(ctx), programID, answersMap(answers), files)
}

// ResubmitApplication is the resolver for the resubmitApplication field.
func (r *mutationResolver) ResubmitApplication(ctx context.Context, applicationID int, answers []*model.AnswerInput, documents []*model.DocumentInput) (*models.AidApplication, error) {
	files, err := readDocuments(documents)
	if err != nil {
		return nil, err
	}
	return r.S.Aid.Resubmit(me(ctx), applicationID, answersMap(answers), files)
}

// MarkNotificationRead is the resolver for the markNotificationRead field.
func (r *mutationResolver) MarkNotificationRead(ctx context.Context, id string) (*models.Notification, error) {
	return r.S.Notifications.MarkRead(me(ctx).ID, id)
}

// MarkAllNotificationsRead is the resolver for the markAllNotificationsRead field.
func (r *mutationResolver) MarkAllNotificationsRead(ctx context.Context) (*model.MessageResult, error) {
	if err := r.S.Notifications.MarkAllRead(me(ctx).ID); err != nil {
		return nil, err
	}
	return msg("Semua notifikasi ditandai sudah dibaca."), nil
}

// ApproveResident is the resolver for the approveResident field.
func (r *mutationResolver) ApproveResident(ctx context.Context, id int) (*models.User, error) {
	return r.S.Residents.Approve(me(ctx), id)
}

// RejectResident is the resolver for the rejectResident field.
func (r *mutationResolver) RejectResident(ctx context.Context, id int, reason string) (*models.User, error) {
	return r.S.Residents.Reject(me(ctx), id, reason)
}

// ChangeApplicationStatus is the resolver for the changeApplicationStatus field.
func (r *mutationResolver) ChangeApplicationStatus(ctx context.Context, applicationID int, status enums.ApplicationStatus, reason *string) (*models.AidApplication, error) {
	return r.S.Aid.ChangeStatus(me(ctx), applicationID, status, reason)
}

// CreateAidProgram is the resolver for the createAidProgram field.
func (r *mutationResolver) CreateAidProgram(ctx context.Context, input model.AidProgramInput) (*models.AidProgram, error) {
	in, err := programInput(input)
	if err != nil {
		return nil, err
	}
	return r.S.Aid.CreateProgram(me(ctx), in)
}

// UpdateAidProgram is the resolver for the updateAidProgram field.
func (r *mutationResolver) UpdateAidProgram(ctx context.Context, id int, input model.AidProgramInput) (*models.AidProgram, error) {
	in, err := programInput(input)
	if err != nil {
		return nil, err
	}
	return r.S.Aid.UpdateProgram(me(ctx), id, in)
}

// DeleteAidProgram is the resolver for the deleteAidProgram field.
func (r *mutationResolver) DeleteAidProgram(ctx context.Context, id int) (*model.MessageResult, error) {
	if err := r.S.Aid.DeleteProgram(me(ctx), id); err != nil {
		return nil, err
	}
	return msg("Program dihapus."), nil
}

// CreateAdminUser is the resolver for the createAdminUser field.
func (r *mutationResolver) CreateAdminUser(ctx context.Context, input model.AdminUserInput) (*models.User, error) {
	return r.S.Admins.Create(me(ctx), services.AdminInput{
		Name: input.Name, Email: input.Email, Password: input.Password, Role: input.Role,
	})
}

// DeleteAdminUser is the resolver for the deleteAdminUser field.
func (r *mutationResolver) DeleteAdminUser(ctx context.Context, id int) (*model.MessageResult, error) {
	if err := r.S.Admins.Delete(me(ctx), id); err != nil {
		return nil, err
	}
	return msg("Akun admin dihapus."), nil
}

// UpdateUser is the resolver for the updateUser field.
func (r *mutationResolver) UpdateUser(ctx context.Context, id int, input model.UserUpdateInput) (*models.User, error) {
	return r.S.Admins.Update(me(ctx), id, services.UserUpdate{Name: input.Name, Email: input.Email, Role: input.Role})
}

// SetUserDisabled is the resolver for the setUserDisabled field.
func (r *mutationResolver) SetUserDisabled(ctx context.Context, id int, disabled bool) (*models.User, error) {
	return r.S.Admins.SetDisabled(me(ctx), id, disabled)
}

// ResetUserPassword is the resolver for the resetUserPassword field.
func (r *mutationResolver) ResetUserPassword(ctx context.Context, id int, password string) (*model.MessageResult, error) {
	if err := r.S.Admins.ResetPassword(me(ctx), id, password); err != nil {
		return nil, err
	}
	return msg("Kata sandi direset. Semua sesi akun itu dicabut."), nil
}

// CreateActivity is the resolver for the createActivity field.
func (r *mutationResolver) CreateActivity(ctx context.Context, input model.ActivityInput) (*models.Activity, error) {
	return r.S.Activities.Create(me(ctx), activityInput(input))
}

// UpdateActivity is the resolver for the updateActivity field.
func (r *mutationResolver) UpdateActivity(ctx context.Context, id int, input model.ActivityInput) (*models.Activity, error) {
	return r.S.Activities.Update(me(ctx), id, activityInput(input))
}

// CancelActivity is the resolver for the cancelActivity field.
func (r *mutationResolver) CancelActivity(ctx context.Context, id int) (*models.Activity, error) {
	return r.S.Activities.CancelByAdmin(me(ctx), id)
}

// DeleteActivity is the resolver for the deleteActivity field.
func (r *mutationResolver) DeleteActivity(ctx context.Context, id int) (*model.MessageResult, error) {
	if err := r.S.Activities.Delete(me(ctx), id); err != nil {
		return nil, err
	}
	return msg("Kegiatan dihapus."), nil
}

// CreateNews is the resolver for the createNews field.
func (r *mutationResolver) CreateNews(ctx context.Context, input model.NewsInput) (*models.News, error) {
	in, err := newsInput(input)
	if err != nil {
		return nil, err
	}
	return r.S.News.Create(me(ctx), in)
}

// UpdateNews is the resolver for the updateNews field.
func (r *mutationResolver) UpdateNews(ctx context.Context, id int, input model.NewsInput) (*models.News, error) {
	in, err := newsInput(input)
	if err != nil {
		return nil, err
	}
	return r.S.News.Update(me(ctx), id, in)
}

// DeleteNews is the resolver for the deleteNews field.
func (r *mutationResolver) DeleteNews(ctx context.Context, id int) (*model.MessageResult, error) {
	if err := r.S.News.Delete(me(ctx), id); err != nil {
		return nil, err
	}
	return msg("Dihapus."), nil
}

// RetryDelivery is the resolver for the retryDelivery field.
func (r *mutationResolver) RetryDelivery(ctx context.Context, id int) (*models.Delivery, error) {
	d, err := r.S.Delivery.Retry(id)
	if err != nil {
		return nil, err
	}
	r.S.Logs.Record(me(ctx), "delivery_retry", "Mengirim ulang pesan #"+strconv.Itoa(id), "Delivery", id)
	return d, nil
}

// Total is the resolver for the total field.
func (r *pageInfoResolver) Total(ctx context.Context, obj *support.Page) (int, error) {
	return int(obj.Total), nil
}

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*models.User, error) {
	return me(ctx), nil
}

// News is the resolver for the news field.
func (r *queryResolver) News(ctx context.Context, category *enums.NewsCategory, page *int, perPage *int) (*model.NewsPage, error) {
	cat := ""
	if category != nil {
		cat = string(*category)
	}
	items, p, err := r.S.News.List(cat, intOr(page, 1), intOr(perPage, 20))
	if err != nil {
		return nil, err
	}
	return &model.NewsPage{Items: ptrs(items), PageInfo: &p}, nil
}

// NewsItem is the resolver for the newsItem field.
func (r *queryResolver) NewsItem(ctx context.Context, id int) (*models.News, error) {
	return r.S.News.Get(id)
}

// Activities is the resolver for the activities field.
func (r *queryResolver) Activities(ctx context.Context, category *string, upcoming *bool) ([]*models.Activity, error) {
	cat := ""
	if category != nil {
		cat = *category
	}
	items, err := r.S.Activities.List(me(ctx).ID, cat, upcoming != nil && *upcoming)
	return ptrs(items), err
}

// Activity is the resolver for the activity field.
func (r *queryResolver) Activity(ctx context.Context, id int) (*models.Activity, error) {
	return r.S.Activities.Get(me(ctx).ID, id)
}

// MyActivities is the resolver for the myActivities field.
func (r *queryResolver) MyActivities(ctx context.Context) ([]*models.Activity, error) {
	items, err := r.S.Activities.Mine(me(ctx).ID)
	return ptrs(items), err
}

// AidPrograms is the resolver for the aidPrograms field.
func (r *queryResolver) AidPrograms(ctx context.Context) ([]*models.AidProgram, error) {
	items, err := r.S.Aid.ListPrograms(me(ctx).ID)
	return ptrs(items), err
}

// AidProgram is the resolver for the aidProgram field.
func (r *queryResolver) AidProgram(ctx context.Context, id int) (*models.AidProgram, error) {
	return r.S.Aid.GetProgram(me(ctx).ID, id)
}

// MyApplications is the resolver for the myApplications field.
func (r *queryResolver) MyApplications(ctx context.Context) ([]*models.AidApplication, error) {
	items, err := r.S.Aid.MyApplications(me(ctx).ID)
	return ptrs(items), err
}

// Application is the resolver for the application field.
func (r *queryResolver) Application(ctx context.Context, id int) (*models.AidApplication, error) {
	return r.S.Aid.GetApplication(me(ctx).ID, id)
}

// Notifications is the resolver for the notifications field.
func (r *queryResolver) Notifications(ctx context.Context, page *int, perPage *int) (*model.NotificationPage, error) {
	items, p, err := r.S.Notifications.List(me(ctx).ID, intOr(page, 1), intOr(perPage, 30))
	if err != nil {
		return nil, err
	}
	return &model.NotificationPage{Items: ptrs(items), PageInfo: &p}, nil
}

// UnreadNotificationCount is the resolver for the unreadNotificationCount field.
func (r *queryResolver) UnreadNotificationCount(ctx context.Context) (int, error) {
	n, err := r.S.Notifications.UnreadCount(me(ctx).ID)
	return int(n), err
}

// DeliveryChannels is the resolver for the deliveryChannels field.
func (r *queryResolver) DeliveryChannels(ctx context.Context) (*model.DeliveryChannels, error) {
	wa, em := r.S.Delivery.Channels()
	return &model.DeliveryChannels{Whatsapp: wa, Email: em}, nil
}

// AdminDashboard is the resolver for the adminDashboard field.
func (r *queryResolver) AdminDashboard(ctx context.Context, rangeArg *int) (*services.Dashboard, error) {
	return r.S.Dashboard.Get(intOr(rangeArg, 30), me(ctx).HasFullAccess())
}

// AdminActivities is the resolver for the adminActivities field.
func (r *queryResolver) AdminActivities(ctx context.Context, page *int, perPage *int) (*model.ActivityPage, error) {
	items, p, err := r.S.Activities.AdminList(intOr(page, 1), intOr(perPage, 15))
	if err != nil {
		return nil, err
	}
	return &model.ActivityPage{Items: ptrs(items), PageInfo: &p}, nil
}

// ActivityParticipants is the resolver for the activityParticipants field.
func (r *queryResolver) ActivityParticipants(ctx context.Context, activityID int) ([]*models.ActivityRegistration, error) {
	items, err := r.S.Activities.Participants(activityID)
	return ptrs(items), err
}

// AdminNews is the resolver for the adminNews field.
func (r *queryResolver) AdminNews(ctx context.Context, page *int, perPage *int) (*model.NewsPage, error) {
	items, p, err := r.S.News.AdminList(intOr(page, 1), intOr(perPage, 15))
	if err != nil {
		return nil, err
	}
	return &model.NewsPage{Items: ptrs(items), PageInfo: &p}, nil
}

// AdminNewsItem is the resolver for the adminNewsItem field.
func (r *queryResolver) AdminNewsItem(ctx context.Context, id int) (*models.News, error) {
	return r.S.News.AdminGet(id)
}

// Residents is the resolver for the residents field.
func (r *queryResolver) Residents(ctx context.Context, status *enums.VerificationStatus, query *string, page *int, perPage *int) (*model.ResidentPage, error) {
	f := services.ResidentFilter{}
	if status != nil {
		f.Status = string(*status)
	}
	if query != nil {
		f.Query = *query
	}
	items, p, err := r.S.Residents.List(f, intOr(page, 1), intOr(perPage, 15))
	if err != nil {
		return nil, err
	}
	return &model.ResidentPage{Items: ptrs(items), PageInfo: &p}, nil
}

// Resident is the resolver for the resident field.
func (r *queryResolver) Resident(ctx context.Context, id int) (*models.User, error) {
	return r.S.Residents.Get(id)
}

// AdminPrograms is the resolver for the adminPrograms field.
func (r *queryResolver) AdminPrograms(ctx context.Context, page *int, perPage *int) (*model.AidProgramPage, error) {
	items, p, err := r.S.Aid.AdminListPrograms(intOr(page, 1), intOr(perPage, 15))
	if err != nil {
		return nil, err
	}
	return &model.AidProgramPage{Items: ptrs(items), PageInfo: &p}, nil
}

// AdminProgram is the resolver for the adminProgram field.
func (r *queryResolver) AdminProgram(ctx context.Context, id int) (*models.AidProgram, error) {
	return r.S.Aid.AdminGetProgram(id)
}

// AdminApplications is the resolver for the adminApplications field.
func (r *queryResolver) AdminApplications(ctx context.Context, status *enums.ApplicationStatus, programID *int, query *string, page *int, perPage *int) (*model.ApplicationPage, error) {
	f := services.ApplicationFilter{ProgramID: intOr(programID, 0)}
	if status != nil {
		f.Status = string(*status)
	}
	if query != nil {
		f.Query = *query
	}
	items, p, err := r.S.Aid.AdminListApplications(f, intOr(page, 1), intOr(perPage, 15))
	if err != nil {
		return nil, err
	}
	return &model.ApplicationPage{Items: ptrs(items), PageInfo: &p}, nil
}

// AdminApplication is the resolver for the adminApplication field.
func (r *queryResolver) AdminApplication(ctx context.Context, id int) (*models.AidApplication, error) {
	return r.S.Aid.AdminGetApplication(id)
}

// AdminUsers is the resolver for the adminUsers field.
func (r *queryResolver) AdminUsers(ctx context.Context) ([]*models.User, error) {
	items, err := r.S.Admins.List()
	return ptrs(items), err
}

// Users is the resolver for the users field.
func (r *queryResolver) Users(ctx context.Context, role *enums.UserRole, status *string, query *string, page *int, perPage *int) (*model.UserPage, error) {
	items, p, err := r.S.Admins.Search(services.UserFilter{Role: role, Status: deref(status), Query: deref(query)}, intOr(page, 1), intOr(perPage, 15))
	if err != nil {
		return nil, err
	}
	return &model.UserPage{Items: ptrs(items), PageInfo: &p}, nil
}

// SystemInfo is the resolver for the systemInfo field.
func (r *queryResolver) SystemInfo(ctx context.Context) (*services.SystemInfo, error) {
	return r.S.System.Info()
}

// ActivityLogs is the resolver for the activityLogs field.
func (r *queryResolver) ActivityLogs(ctx context.Context, page *int, perPage *int) (*model.ActivityLogPage, error) {
	items, p, err := r.S.Logs.List(intOr(page, 1), intOr(perPage, 25))
	if err != nil {
		return nil, err
	}
	return &model.ActivityLogPage{Items: ptrs(items), PageInfo: &p}, nil
}

// Deliveries is the resolver for the deliveries field.
func (r *queryResolver) Deliveries(ctx context.Context, status *string, channel *string, page *int, perPage *int) (*model.DeliveryPage, error) {
	items, p, err := r.S.Delivery.List(services.DeliveryFilter{Status: deref(status), Channel: deref(channel)}, intOr(page, 1), intOr(perPage, 20))
	if err != nil {
		return nil, err
	}
	pending, failed := r.S.Delivery.Stats()
	return &model.DeliveryPage{Items: ptrs(items), PageInfo: &p, Pending: pending, Failed: failed}, nil
}

// Mutation returns generated.MutationResolver implementation.
func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }

// PageInfo returns generated.PageInfoResolver implementation.
func (r *Resolver) PageInfo() generated.PageInfoResolver { return &pageInfoResolver{r} }

// Query returns generated.QueryResolver implementation.
func (r *Resolver) Query() generated.QueryResolver { return &queryResolver{r} }

type (
	mutationResolver struct{ *Resolver }
	pageInfoResolver struct{ *Resolver }
	queryResolver    struct{ *Resolver }
)
