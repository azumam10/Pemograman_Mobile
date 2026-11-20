<?php

namespace Tests\Feature;

use App\Enums\VerificationStatus;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class ActivityApiTest extends TestCase
{
    use RefreshDatabase;

    public function test_unverified_resident_cannot_register(): void
    {
        Sanctum::actingAs($this->resident(['verification_status' => VerificationStatus::Pending]));
        $a = $this->activity();

        $this->postJson("/api/v1/activities/{$a->id}/register")
            ->assertForbidden()->assertJsonPath('message', 'Akun Anda belum diverifikasi admin desa.');
    }

    public function test_register_then_double_register_is_rejected(): void
    {
        Sanctum::actingAs($this->resident());
        $a = $this->activity();

        $this->postJson("/api/v1/activities/{$a->id}/register")->assertCreated()
            ->assertJsonPath('activity.registered', 1)->assertJsonPath('activity.is_registered', true);
        $this->postJson("/api/v1/activities/{$a->id}/register")->assertStatus(422);
    }

    public function test_full_quota_past_and_cancelled_activities_are_rejected(): void
    {
        $other = $this->resident();
        $full = $this->activity(['quota' => 1]);
        $this->activity(); // pengisi id
        Sanctum::actingAs($other);
        $this->postJson("/api/v1/activities/{$full->id}/register")->assertCreated();

        Sanctum::actingAs($this->resident());
        $this->postJson("/api/v1/activities/{$full->id}/register")->assertStatus(422)->assertJsonPath('message', 'Kuota kegiatan sudah penuh.');

        $past = $this->activity(['starts_at' => now()->subDay()]);
        $this->postJson("/api/v1/activities/{$past->id}/register")->assertStatus(422);

        $cancelled = $this->activity(['status' => 'cancelled']);
        $this->postJson("/api/v1/activities/{$cancelled->id}/register")->assertStatus(422);
    }

    public function test_cancel_only_until_24_hours_before_start(): void
    {
        Sanctum::actingAs($this->resident());
        $far = $this->activity(['starts_at' => now()->addDays(3)]);
        $this->postJson("/api/v1/activities/{$far->id}/register")->assertCreated();
        $this->deleteJson("/api/v1/activities/{$far->id}/register")->assertOk();

        $soon = $this->activity(['starts_at' => now()->addHours(10)]);
        $this->postJson("/api/v1/activities/{$soon->id}/register")->assertCreated();
        $this->deleteJson("/api/v1/activities/{$soon->id}/register")
            ->assertStatus(422)->assertJsonPath('message', 'Batas waktu pembatalan telah lewat.');
    }

    public function test_can_register_again_after_cancelling(): void
    {
        Sanctum::actingAs($this->resident());
        $a = $this->activity();
        $this->postJson("/api/v1/activities/{$a->id}/register")->assertCreated();
        $this->deleteJson("/api/v1/activities/{$a->id}/register")->assertOk();
        $this->postJson("/api/v1/activities/{$a->id}/register")->assertCreated();
        $this->assertDatabaseCount('activity_registrations', 1);
    }
}
