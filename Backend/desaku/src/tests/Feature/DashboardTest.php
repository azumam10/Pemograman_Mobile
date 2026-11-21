<?php

namespace Tests\Feature;

use App\Enums\ApplicationStatus;
use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Models\AidApplication;
use App\Models\User;
use App\Support\DashboardStats;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Tests\TestCase;

class DashboardTest extends TestCase
{
    use RefreshDatabase;

    private function application(ApplicationStatus $status, int $daysAgo = 0, ?\App\Models\AidProgram $program = null): AidApplication
    {
        return AidApplication::create([
            'user_id' => $this->resident()->id, 'aid_program_id' => ($program ?? $this->program())->id, 'data' => [],
            'status' => $status, 'submitted_at' => now()->subDays($daysAgo),
        ]);
    }

    public function test_kpis_count_waiting_and_late_applications(): void
    {
        $this->application(ApplicationStatus::Sent, 0);
        $this->application(ApplicationStatus::Verifying, 5);   // terlambat (> 3 hari)
        $this->application(ApplicationStatus::Approved, 5);    // selesai, tidak dihitung menunggu
        $this->resident(['verification_status' => VerificationStatus::Pending]);

        $kpi = (new DashboardStats(30))->full()['kpi'];

        $this->assertSame(2, $kpi['waiting']);
        $this->assertSame(1, $kpi['waitingLate']);
        $this->assertSame(1, $kpi['pending']);
        $this->assertSame(3, $kpi['apps']);
    }

    public function test_status_chart_groups_by_status_with_fixed_order_and_colors(): void
    {
        // Regresi: kolom status di-cast ke enum, pengelompokan harus tetap memakai teks mentah.
        $program = $this->program();
        $this->application(ApplicationStatus::Approved, 1, $program);
        $this->application(ApplicationStatus::Approved, 2, $program);
        $this->application(ApplicationStatus::Rejected, 1, $program);

        $stats = (new DashboardStats(30))->full();
        $parts = collect($stats['statusParts']);

        $this->assertSame(['Disetujui', 'Perlu Perbaikan', 'Dikirim', 'Sedang Diverifikasi', 'Ditolak'], $parts->pluck('label')->all());
        $this->assertSame([2, 0, 0, 0, 1], $parts->pluck('value')->all());
        $this->assertSame('#1E8E5A', $parts->first()['color']);

        $row = $stats['programRows'][0];
        $this->assertSame(3, $row['total']);
        $this->assertSame(2, $row['segments'][0]['value']); // Disetujui
    }

    public function test_daily_series_is_zero_filled_for_the_whole_range(): void
    {
        $this->resident();
        $series = (new DashboardStats(7))->full()['newResidentsSeries'];

        $this->assertCount(7, $series);
        $this->assertSame(1, $series[6]['value']);         // hari ini
        $this->assertSame(0, $series[0]['value']);         // hari tanpa data tetap ada
    }

    public function test_delta_compares_with_the_previous_period(): void
    {
        $old = $this->resident();
        DB::table('users')->where('id', $old->id)->update(['created_at' => now()->subDays(40)]); // periode sebelumnya (30-60 hari lalu)
        $this->resident();
        $this->resident();                                                                         // 2 baru, 1 sebelumnya

        $kpi = (new DashboardStats(30))->full()['kpi'];

        $this->assertSame(2, $kpi['newResidents']);
        $this->assertSame(1, $kpi['newResidentsDelta']);
    }

    public function test_activity_meters_flag_nearly_full_and_full(): void
    {
        $nearly = $this->activity(['quota' => 10, 'starts_at' => now()->addDays(2)]);
        $full = $this->activity(['quota' => 2, 'starts_at' => now()->addDays(3)]);
        foreach (range(1, 9) as $i) {
            \App\Models\ActivityRegistration::create(['user_id' => $this->resident()->id, 'activity_id' => $nearly->id, 'status' => 'registered', 'registered_at' => now()]);
        }
        foreach (range(1, 2) as $i) {
            \App\Models\ActivityRegistration::create(['user_id' => $this->resident()->id, 'activity_id' => $full->id, 'status' => 'registered', 'registered_at' => now()]);
        }

        $meters = collect((new DashboardStats(30))->full()['activities'])->keyBy('id');

        $this->assertSame('warn', $meters[$nearly->id]['tone']);
        $this->assertStringContainsString('Hampir penuh', $meters[$nearly->id]['state']);
        $this->assertSame('Penuh', $meters[$full->id]['state']);
        $this->assertSame(100, $meters[$full->id]['percent']);
    }

    public function test_admin_dashboard_renders_charts_and_all_sections(): void
    {
        $this->application(ApplicationStatus::Sent, 4);
        $this->activity();
        $this->actingAs($this->staff());

        $this->get('/admin')->assertOk()
            ->assertSee('data-chart="line"', false)
            ->assertSee('Pengajuan per program')
            ->assertSee('Status verifikasi warga')
            ->assertSee('Lihat sebagai tabel')
            ->assertSee('Isi kuota kegiatan mendatang');
    }

    public function test_range_filter_scopes_charts_and_rejects_unknown_values(): void
    {
        $this->actingAs($this->staff());

        $this->get('/admin?range=7')->assertOk()->assertSee('selama 7 hari terakhir');
        $this->get('/admin?range=90')->assertOk()->assertSee('selama 90 hari terakhir');
        $this->get('/admin?range=5')->assertOk()->assertSee('selama 30 hari terakhir');       // nilai tak dikenal -> bawaan
        $this->get('/admin?range=abc')->assertOk()->assertSee('selama 30 hari terakhir');
    }

    public function test_content_admin_sees_only_content_widgets(): void
    {
        $this->activity();
        $this->actingAs($this->staff(UserRole::ContentAdmin));

        $this->get('/admin')->assertOk()
            ->assertSee('Isi kuota kegiatan mendatang')
            ->assertDontSee('data-chart="line"', false)
            ->assertDontSee('Pengajuan per program')
            ->assertDontSee(route('admin.residents.index'), false)
            ->assertDontSee(route('admin.applications.index'), false);
    }

    public function test_program_names_are_escaped_in_chart_markup(): void
    {
        $evil = '<script>alert(1)</script>';
        $this->application(ApplicationStatus::Sent, 1, $this->program(['name' => $evil]));
        $this->actingAs($this->staff());

        $html = $this->get('/admin')->assertOk()->getContent();

        $this->assertStringNotContainsString($evil, $html);
        $this->assertStringContainsString('&lt;script&gt;alert(1)&lt;/script&gt;', $html);
    }

    public function test_sidebar_badges_show_pending_work_for_full_admin_only(): void
    {
        $this->resident(['verification_status' => VerificationStatus::Pending]);
        $this->resident(['verification_status' => VerificationStatus::Pending]);

        $this->actingAs($this->staff());
        $this->get('/admin')->assertOk()->assertSee('class="nav-badge"', false);

        $this->actingAs($this->staff(UserRole::ContentAdmin));
        $this->get('/admin')->assertOk()->assertDontSee('class="nav-badge"', false);
    }

    public function test_every_admin_page_still_renders_with_the_new_layout(): void
    {
        $this->actingAs($this->staff());
        $app = $this->application(ApplicationStatus::Sent, 1);
        $act = $this->activity();
        $resident = $app->user;

        foreach (['/admin', '/admin/residents', "/admin/residents/{$resident->id}", '/admin/applications', "/admin/applications/{$app->id}",
            '/admin/activities', '/admin/activities/create', "/admin/activities/{$act->id}", "/admin/activities/{$act->id}/edit",
            '/admin/news', '/admin/news/create', '/admin/programs', '/admin/programs/create', '/admin/admins', '/admin/admins/create', '/admin/logs'] as $path) {
            $this->get($path)->assertOk();
        }
    }

    public function test_login_page_renders_for_guests(): void
    {
        $this->get('/admin/login')->assertOk()->assertSee('Masuk Panel Admin');
    }
}
