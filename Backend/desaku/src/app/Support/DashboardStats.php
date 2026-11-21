<?php

namespace App\Support;

use App\Enums\ApplicationStatus;
use App\Enums\NewsCategory;
use App\Enums\VerificationStatus;
use App\Models\Activity;
use App\Models\AidApplication;
use App\Models\AidProgram;
use App\Models\News;
use App\Models\User;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\DB;

/**
 * Angka dan data grafik untuk beranda admin. Semua kartu/grafik bertanda "N hari"
 * memakai rentang yang sama ($days) sehingga angkanya selalu saling cocok.
 */
class DashboardStats
{
    /** Pengajuan yang menunggu lebih dari ini dianggap terlambat. */
    public const LATE_DAYS = 3;

    private Carbon $from;
    private Carbon $prevFrom;

    public function __construct(public readonly int $days)
    {
        $this->from = today()->subDays($days - 1);
        $this->prevFrom = $this->from->copy()->subDays($days);
    }

    /** @return array<int, array{label: string, title: string, value: int}> nol diisi untuk hari tanpa data */
    private function daily($query, string $column): array
    {
        // $column selalu konstanta dari kode ini, bukan input pengguna.
        $counts = $query->where($column, '>=', $this->from)
            ->selectRaw("DATE($column) as d, COUNT(*) as c")->groupBy('d')->pluck('c', 'd');

        $points = [];
        for ($i = 0; $i < $this->days; $i++) {
            $day = $this->from->copy()->addDays($i);
            $points[] = [
                'label' => $day->translatedFormat('j M'),
                'title' => $day->translatedFormat('l, j F Y'),
                'value' => (int) ($counts[$day->toDateString()] ?? 0),
            ];
        }

        return $points;
    }

    private function between($query, string $column): int
    {
        return $query->where($column, '>=', $this->prevFrom)->where($column, '<', $this->from)->count();
    }

    /** @return array<string, mixed> */
    public function full(): array
    {
        $residents = fn () => User::residents();
        $newResidents = $this->daily($residents(), 'created_at');
        $apps = $this->daily(AidApplication::query(), 'submitted_at');
        $waiting = AidApplication::whereIn('status', [ApplicationStatus::Sent->value, ApplicationStatus::Verifying->value]);
        $pending = User::residents()->where('verification_status', VerificationStatus::Pending->value);
        $upcoming = Activity::where('status', 'published')->where('starts_at', '>=', now());

        $newTotal = array_sum(array_column($newResidents, 'value'));
        $appTotal = array_sum(array_column($apps, 'value'));

        return [
            'kpi' => [
                'verified' => User::verifiedResidents()->count(),
                'residentsTotal' => User::residents()->count(),
                'newResidents' => $newTotal,
                'newResidentsDelta' => $newTotal - $this->between($residents(), 'created_at'),
                'pending' => (clone $pending)->count(),
                'waiting' => (clone $waiting)->count(),
                'waitingLate' => (clone $waiting)->where('submitted_at', '<=', now()->subDays(self::LATE_DAYS))->count(),
                'apps' => $appTotal,
                'appsDelta' => $appTotal - $this->between(AidApplication::query(), 'submitted_at'),
                'upcoming' => (clone $upcoming)->count(),
                'upcomingRegistered' => (int) \App\Models\ActivityRegistration::where('status', 'registered')
                    ->whereIn('activity_id', (clone $upcoming)->select('id'))->count(),
                'programsOpen' => AidProgram::where('is_active', true)->whereDate('period_start', '<=', today())->whereDate('period_end', '>=', today())->count(),
                'programsTotal' => AidProgram::count(),
            ],
            'newResidentsSeries' => $newResidents,
            'appsSeries' => $apps,
            'statusParts' => $this->applicationStatusParts(),
            'programRows' => $this->programRows(),
            'verificationParts' => $this->verificationParts(),
            'activities' => $this->activityMeters(),
            'pendingList' => (clone $pending)->oldest()->limit(5)->get(),
            'waitingList' => (clone $waiting)->with(['user', 'program'])->oldest('submitted_at')->limit(5)->get(),
        ];
    }

    /** @return array<string, mixed> */
    public function content(): array
    {
        $upcoming = Activity::where('status', 'published')->where('starts_at', '>=', now());
        $news = News::where('published_at', '>=', $this->from)->where('published_at', '<=', now());

        return [
            'kpi' => [
                'upcoming' => (clone $upcoming)->count(),
                'upcomingRegistered' => (int) \App\Models\ActivityRegistration::where('status', 'registered')
                    ->whereIn('activity_id', (clone $upcoming)->select('id'))->count(),
                'news' => (clone $news)->count(),
                'announcements' => (clone $news)->where('category', NewsCategory::Pengumuman->value)->count(),
            ],
            'activities' => $this->activityMeters(),
            'latestNews' => News::with('author')->where('published_at', '<=', now())->orderByDesc('published_at')->limit(5)->get(),
        ];
    }

    /** Pengajuan masuk dalam rentang, per status (urutan tetap, nol tetap dicantumkan). */
    private function applicationStatusParts(): array
    {
        // Query mentah: pada model, kolom status di-cast ke enum sehingga kunci hasil pluck bukan teks.
        $counts = DB::table('aid_applications')->where('submitted_at', '>=', $this->from)
            ->selectRaw('status, COUNT(*) as c')->groupBy('status')->pluck('c', 'status');

        return array_map(fn (ApplicationStatus $s) => [
            'label' => $s->label(), 'value' => (int) ($counts[$s->value] ?? 0), 'color' => $s->color(),
        ], ApplicationStatus::chartOrder());
    }

    /** Pengajuan dalam rentang per program, ditumpuk per status. */
    private function programRows(): array
    {
        $rows = DB::table('aid_applications')->where('submitted_at', '>=', $this->from)
            ->selectRaw('aid_program_id, status, COUNT(*) as c')->groupBy('aid_program_id', 'status')->get()
            ->groupBy('aid_program_id');

        return AidProgram::orderBy('period_start')->get()->map(function (AidProgram $p) use ($rows) {
            $byStatus = ($rows[$p->id] ?? collect())->pluck('c', 'status');
            $segments = array_map(fn (ApplicationStatus $s) => [
                'label' => $s->label(), 'value' => (int) ($byStatus[$s->value] ?? 0), 'color' => $s->color(),
            ], ApplicationStatus::chartOrder());

            return ['label' => $p->name, 'segments' => $segments, 'total' => array_sum(array_column($segments, 'value'))];
        })->sortByDesc('total')->values()->take(8)->all();
    }

    /** Seluruh warga per status verifikasi (stok, bukan arus: tidak mengikuti rentang). */
    private function verificationParts(): array
    {
        $counts = User::residents()->selectRaw('verification_status as s, COUNT(*) as c')->groupBy('s')->pluck('c', 's');

        return array_map(fn (VerificationStatus $s) => [
            'label' => $s->label(), 'value' => (int) ($counts[$s->value] ?? 0), 'color' => $s->color(),
        ], VerificationStatus::chartOrder());
    }

    /** @return array<int, array<string, mixed>> */
    private function activityMeters(): array
    {
        return Activity::withRegisteredCount()->where('status', 'published')->where('starts_at', '>=', now())
            ->orderBy('starts_at')->limit(6)->get()->map(function (Activity $a) {
                $registered = (int) $a->registered_count;
                $ratio = $a->quota > 0 ? $registered / $a->quota : 0;
                $left = max(0, $a->quota - $registered);

                return [
                    'id' => $a->id,
                    'name' => $a->title,
                    'sub' => $a->starts_at->translatedFormat('D, j M · H:i').' · '.$a->location,
                    'value' => $registered,
                    'max' => $a->quota,
                    'percent' => (int) min(100, round($ratio * 100)),
                    'tone' => $ratio >= 0.9 ? 'warn' : 'calm',
                    'state' => $ratio >= 1 ? 'Penuh' : ($ratio >= 0.9 ? 'Hampir penuh, sisa '.$left : 'Tersisa '.$left.' kursi'),
                ];
            })->all();
    }
}
