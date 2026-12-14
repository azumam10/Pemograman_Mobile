package services

import (
	"fmt"
	"sort"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// LateDays: pengajuan yang menunggu lebih dari ini dianggap terlambat.
const LateDays = 3

var DashboardRanges = []int{7, 30, 90}

type Point struct {
	Label string
	Title string
	Value int
}

type Part struct {
	Label string
	Value int
	Color string
}

type ProgramRow struct {
	Label    string
	Segments []Part
	Total    int
}

type ActivityMeter struct {
	ID      int
	Name    string
	Sub     string
	Value   int
	Max     int
	Percent int
	Tone    string // calm | warn
	State   string
}

type KPI struct {
	Verified           int
	ResidentsTotal     int
	NewResidents       int
	NewResidentsDelta  int
	Pending            int
	Waiting            int
	WaitingLate        int
	Apps               int
	AppsDelta          int
	Upcoming           int
	UpcomingRegistered int
	ProgramsOpen       int
	ProgramsTotal      int
	News               int
	Announcements      int
}

// Dashboard FR-27: angka dan data grafik beranda admin. Semua kartu/grafik bertanda "N hari"
// memakai rentang yang sama sehingga angkanya selalu saling cocok.
type Dashboard struct {
	Days                int
	Full                bool
	KPI                 KPI
	NewResidentsSeries  []Point
	AppsSeries          []Point
	StatusParts         []Part
	ProgramRows         []ProgramRow
	VerificationParts   []Part
	Activities          []ActivityMeter
	PendingResidents    []models.User
	WaitingApplications []models.AidApplication
	LatestNews          []models.News
}

type DashboardService struct{ db *gorm.DB }

// NormRange hanya menerima 7, 30, atau 90 (selain itu 30).
func NormRange(d int) int {
	for _, r := range DashboardRanges {
		if r == d {
			return d
		}
	}
	return 30
}

func startOfDay(t time.Time) time.Time {
	t = t.In(support.Location)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, support.Location)
}

var idMonths = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
var idMonthsLong = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
var idDays = []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

func (s *DashboardService) daily(times []time.Time, from time.Time, days int) []Point {
	counts := map[string]int{}
	for _, t := range times {
		if !t.Before(from) {
			counts[t.In(support.Location).Format("2006-01-02")]++
		}
	}
	pts := make([]Point, days)
	for i := 0; i < days; i++ {
		d := from.AddDate(0, 0, i)
		pts[i] = Point{
			Label: fmt.Sprintf("%d %s", d.Day(), idMonths[d.Month()-1]),
			Title: fmt.Sprintf("%s, %d %s %d", idDays[d.Weekday()], d.Day(), idMonthsLong[d.Month()-1], d.Year()),
			Value: counts[d.Format("2006-01-02")],
		}
	}
	return pts
}

func sum(p []Point) int {
	t := 0
	for _, x := range p {
		t += x.Value
	}
	return t
}

func (s *DashboardService) count(model any, where string, args ...any) int {
	var n int64
	s.db.Model(model).Where(where, args...).Count(&n)
	return int(n)
}

// Get menyusun statistik. full=false (admin konten) hanya mengisi bagian kegiatan dan berita.
func (s *DashboardService) Get(days int, full bool) (*Dashboard, error) {
	days = NormRange(days)
	now := support.Now()
	from := startOfDay(now).AddDate(0, 0, -(days - 1))
	prevFrom := from.AddDate(0, 0, -days)
	d := &Dashboard{Days: days, Full: full}

	upcomingQ := func() *gorm.DB {
		return s.db.Model(&models.Activity{}).Where("status = ? AND starts_at >= ?", enums.ActivityPublished, now)
	}
	var upcoming int64
	upcomingQ().Count(&upcoming)
	d.KPI.Upcoming = int(upcoming)
	var upReg int64
	s.db.Model(&models.ActivityRegistration{}).
		Where("status = ? AND activity_id IN (?)", enums.RegistrationRegistered, upcomingQ().Select("id")).Count(&upReg)
	d.KPI.UpcomingRegistered = int(upReg)
	d.Activities = s.activityMeters(now)

	s.db.Preload("Author").Where("published_at <= ?", now).Order("published_at DESC").Limit(5).Find(&d.LatestNews)
	if !full {
		d.KPI.News = s.count(&models.News{}, "published_at >= ? AND published_at <= ?", from, now)
		d.KPI.Announcements = s.count(&models.News{}, "published_at >= ? AND published_at <= ? AND category = ?", from, now, enums.NewsPengumuman)
		return d, nil
	}

	// warga baru
	var resTimes []time.Time
	s.db.Model(&models.User{}).Where("role = ? AND created_at >= ?", enums.RoleResident, prevFrom).Pluck("created_at", &resTimes)
	d.NewResidentsSeries = s.daily(resTimes, from, days)
	prevRes := 0
	for _, t := range resTimes {
		if t.Before(from) {
			prevRes++
		}
	}
	d.KPI.NewResidents = sum(d.NewResidentsSeries)
	d.KPI.NewResidentsDelta = d.KPI.NewResidents - prevRes

	// pengajuan masuk
	var appTimes []time.Time
	s.db.Model(&models.AidApplication{}).Where("submitted_at >= ?", prevFrom).Pluck("submitted_at", &appTimes)
	d.AppsSeries = s.daily(appTimes, from, days)
	prevApps := 0
	for _, t := range appTimes {
		if t.Before(from) {
			prevApps++
		}
	}
	d.KPI.Apps = sum(d.AppsSeries)
	d.KPI.AppsDelta = d.KPI.Apps - prevApps

	waiting := []enums.ApplicationStatus{enums.AppSent, enums.AppVerifying}
	d.KPI.Verified = s.count(&models.User{}, "role = ? AND verification_status = ?", enums.RoleResident, enums.VerificationVerified)
	d.KPI.ResidentsTotal = s.count(&models.User{}, "role = ?", enums.RoleResident)
	d.KPI.Pending = s.count(&models.User{}, "role = ? AND verification_status = ?", enums.RoleResident, enums.VerificationPending)
	d.KPI.Waiting = s.count(&models.AidApplication{}, "status IN ?", waiting)
	d.KPI.WaitingLate = s.count(&models.AidApplication{}, "status IN ? AND submitted_at <= ?", waiting, now.AddDate(0, 0, -LateDays))
	today := support.Today()
	d.KPI.ProgramsOpen = s.count(&models.AidProgram{}, "is_active = ? AND period_start <= ? AND period_end >= ?", true, today, today)
	d.KPI.ProgramsTotal = s.count(&models.AidProgram{}, "1 = 1")

	d.StatusParts = s.statusParts(from)
	d.ProgramRows = s.programRows(from)
	d.VerificationParts = s.verificationParts()

	s.db.Where("role = ? AND verification_status = ?", enums.RoleResident, enums.VerificationPending).
		Order("created_at ASC").Limit(5).Find(&d.PendingResidents)
	s.db.Preload("User").Preload("Program").Where("status IN ?", waiting).
		Order("submitted_at ASC").Limit(5).Find(&d.WaitingApplications)
	return d, nil
}

type statusCount struct {
	AidProgramID int
	Status       enums.ApplicationStatus
	C            int
}

func (s *DashboardService) statusCounts(from time.Time) []statusCount {
	var rows []statusCount
	s.db.Model(&models.AidApplication{}).Select("aid_program_id, status, COUNT(*) AS c").
		Where("submitted_at >= ?", from).Group("aid_program_id, status").Scan(&rows)
	return rows
}

// statusParts: pengajuan masuk dalam rentang per status (urutan tetap, nol tetap dicantumkan).
func (s *DashboardService) statusParts(from time.Time) []Part {
	by := map[enums.ApplicationStatus]int{}
	for _, r := range s.statusCounts(from) {
		by[r.Status] += r.C
	}
	out := []Part{}
	for _, st := range enums.ApplicationChartOrder() {
		out = append(out, Part{Label: st.Label(), Value: by[st], Color: st.Color()})
	}
	return out
}

// programRows: pengajuan dalam rentang per program, ditumpuk per status (8 teratas).
func (s *DashboardService) programRows(from time.Time) []ProgramRow {
	by := map[int]map[enums.ApplicationStatus]int{}
	for _, r := range s.statusCounts(from) {
		if by[r.AidProgramID] == nil {
			by[r.AidProgramID] = map[enums.ApplicationStatus]int{}
		}
		by[r.AidProgramID][r.Status] += r.C
	}
	var programs []models.AidProgram
	s.db.Order("period_start ASC").Find(&programs)
	rows := []ProgramRow{}
	for _, p := range programs {
		row := ProgramRow{Label: p.Name}
		for _, st := range enums.ApplicationChartOrder() {
			v := by[p.ID][st]
			row.Segments = append(row.Segments, Part{Label: st.Label(), Value: v, Color: st.Color()})
			row.Total += v
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Total > rows[j].Total })
	if len(rows) > 8 {
		rows = rows[:8]
	}
	return rows
}

// verificationParts: seluruh warga per status verifikasi (stok, bukan arus: tidak mengikuti rentang).
func (s *DashboardService) verificationParts() []Part {
	type row struct {
		VerificationStatus enums.VerificationStatus
		C                  int
	}
	var rows []row
	s.db.Model(&models.User{}).Select("verification_status, COUNT(*) AS c").
		Where("role = ?", enums.RoleResident).Group("verification_status").Scan(&rows)
	by := map[enums.VerificationStatus]int{}
	for _, r := range rows {
		by[r.VerificationStatus] = r.C
	}
	out := []Part{}
	for _, st := range enums.VerificationChartOrder() {
		out = append(out, Part{Label: st.Label(), Value: by[st], Color: st.Color()})
	}
	return out
}

func (s *DashboardService) activityMeters(now time.Time) []ActivityMeter {
	var acts []models.Activity
	s.db.Where("status = ? AND starts_at >= ?", enums.ActivityPublished, now).Order("starts_at ASC").Limit(6).Find(&acts)
	_ = (&ActivityService{db: s.db}).withCounts(acts, 0)

	out := []ActivityMeter{}
	for _, a := range acts {
		ratio := 0.0
		if a.Quota > 0 {
			ratio = float64(a.Registered) / float64(a.Quota)
		}
		left := a.Quota - a.Registered
		if left < 0 {
			left = 0
		}
		pct := int(ratio*100 + 0.5)
		if pct > 100 {
			pct = 100
		}
		tone, state := "calm", fmt.Sprintf("Tersisa %d kursi", left)
		if ratio >= 1 {
			tone, state = "warn", "Penuh"
		} else if ratio >= 0.9 {
			tone, state = "warn", fmt.Sprintf("Hampir penuh, sisa %d", left)
		}
		st := a.StartsAt.In(support.Location)
		out = append(out, ActivityMeter{
			ID: a.ID, Name: a.Title, Value: a.Registered, Max: a.Quota, Percent: pct, Tone: tone, State: state,
			Sub: fmt.Sprintf("%s, %d %s · %s · %s", idDays[st.Weekday()][:3], st.Day(), idMonths[st.Month()-1], st.Format("15:04"), a.Location),
		})
	}
	return out
}
