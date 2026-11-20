<?php

namespace Tests\Feature;

use App\Enums\ApplicationStatus;
use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Models\ActivityLog;
use App\Models\AidApplication;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class AdminPanelTest extends TestCase
{
    use RefreshDatabase;

    private function application(): AidApplication
    {
        $user = $this->resident();

        return AidApplication::create([
            'user_id' => $user->id, 'aid_program_id' => $this->program()->id, 'data' => [],
            'status' => ApplicationStatus::Sent, 'submitted_at' => now(),
        ]);
    }

    public function test_guests_are_redirected_and_residents_cannot_enter(): void
    {
        $this->get('/admin')->assertRedirect(route('admin.login'));
        $this->actingAs($this->resident())->get('/admin')->assertForbidden();
    }

    public function test_content_admin_only_reaches_content_pages(): void
    {
        $this->actingAs($this->staff(UserRole::ContentAdmin));
        $this->get('/admin/activities')->assertOk();
        $this->get('/admin/news')->assertOk();
        foreach (['residents', 'applications', 'programs', 'admins', 'logs'] as $page) {
            $this->get("/admin/$page")->assertForbidden();
        }
    }

    public function test_status_change_requires_reason_notifies_resident_and_is_logged(): void
    {
        $admin = $this->staff();
        $app = $this->application();
        $this->actingAs($admin);

        $this->post("/admin/applications/{$app->id}/status", ['status' => 'needs_fix'])->assertSessionHas('error');
        $this->assertSame(ApplicationStatus::Sent, $app->fresh()->status);

        $this->post("/admin/applications/{$app->id}/status", ['status' => 'needs_fix', 'reason' => 'KK buram'])
            ->assertSessionHas('success');

        $app->refresh();
        $this->assertSame(ApplicationStatus::NeedsFix, $app->status);
        $this->assertSame('KK buram', $app->status_reason);
        $this->assertSame(1, $app->user->notifications()->count());
        $this->assertTrue(ActivityLog::where('action', 'application_status')->exists());
    }

    public function test_final_status_cannot_be_changed(): void
    {
        $this->actingAs($this->staff());
        $app = $this->application();

        $this->post("/admin/applications/{$app->id}/status", ['status' => 'approved'])->assertSessionHas('success');
        $this->post("/admin/applications/{$app->id}/status", ['status' => 'verifying'])->assertSessionHas('error');
        $this->assertSame(ApplicationStatus::Approved, $app->fresh()->status);
    }

    public function test_approve_and_reject_resident(): void
    {
        $this->actingAs($this->staff());
        $r = $this->resident(['verification_status' => VerificationStatus::Pending]);

        $this->post("/admin/residents/{$r->id}/reject", ['reason' => ''])->assertSessionHasErrors('reason');
        $this->post("/admin/residents/{$r->id}/reject", ['reason' => 'KK tidak sesuai']);
        $this->assertSame(VerificationStatus::Rejected, $r->fresh()->verification_status);

        $this->post("/admin/residents/{$r->id}/approve");
        $this->assertTrue($r->fresh()->isVerified());
        $this->assertSame(2, $r->notifications()->count());
    }

    public function test_new_activity_notifies_verified_residents_only(): void
    {
        $this->actingAs($this->staff());
        $verified = $this->resident();
        $pending = $this->resident(['verification_status' => VerificationStatus::Pending]);

        $this->post('/admin/activities', [
            'title' => 'Posyandu', 'description' => 'x', 'starts_at' => now()->addDays(3)->format('Y-m-d\TH:i'),
            'location' => 'Balai', 'organizer' => 'Desa', 'category' => 'Kesehatan', 'quota' => 20,
        ])->assertSessionHasNoErrors();

        $this->assertSame(1, $verified->notifications()->count());
        $this->assertSame(0, $pending->notifications()->count());
    }
}
