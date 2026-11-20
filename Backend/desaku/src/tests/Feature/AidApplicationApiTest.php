<?php

namespace Tests\Feature;

use App\Enums\ApplicationStatus;
use App\Models\AidApplication;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class AidApplicationApiTest extends TestCase
{
    use RefreshDatabase;

    private function body(): array
    {
        return [
            'data' => ['pekerjaan' => 'Buruh tani', 'tanggungan' => 4, 'kondisi' => 'Hamil'],
            'documents' => [UploadedFile::fake()->image('ktp.png'), UploadedFile::fake()->create('kk.pdf', 100, 'application/pdf')],
        ];
    }

    protected function setUp(): void
    {
        parent::setUp();
        Storage::fake('local');
    }

    public function test_submit_stores_application_documents_and_history(): void
    {
        Sanctum::actingAs($user = $this->resident());
        $p = $this->program();

        $this->postJson("/api/v1/aid-programs/{$p->id}/applications", $this->body())
            ->assertCreated()->assertJsonPath('application.status', 'sent')
            ->assertJsonCount(2, 'application.documents')->assertJsonCount(1, 'application.history');

        $app = AidApplication::first();
        $this->assertSame($user->id, $app->user_id);
        Storage::disk('local')->assertExists($app->documents->first()->path);
        $this->assertSame(1, $user->notifications()->count());
    }

    public function test_validation_for_dynamic_fields_and_required_documents(): void
    {
        Sanctum::actingAs($this->resident());
        $p = $this->program();

        $this->postJson("/api/v1/aid-programs/{$p->id}/applications", [
            'data' => ['pekerjaan' => 'x', 'tanggungan' => 'bukan angka', 'kondisi' => 'Lainnya'],
        ])->assertStatus(422)->assertJsonValidationErrors(['data.tanggungan', 'data.kondisi', 'documents.0', 'documents.1']);
    }

    public function test_double_application_and_closed_period_are_rejected(): void
    {
        Sanctum::actingAs($this->resident());
        $p = $this->program();
        $this->postJson("/api/v1/aid-programs/{$p->id}/applications", $this->body())->assertCreated();
        $this->postJson("/api/v1/aid-programs/{$p->id}/applications", $this->body())->assertStatus(422);

        $closed = $this->program(['period_end' => today()->subDay()]);
        $this->postJson("/api/v1/aid-programs/{$closed->id}/applications", $this->body())->assertStatus(422);
    }

    public function test_resubmit_allowed_only_when_needs_fix(): void
    {
        Sanctum::actingAs($user = $this->resident());
        $p = $this->program();
        $this->postJson("/api/v1/aid-programs/{$p->id}/applications", $this->body())->assertCreated();
        $app = AidApplication::first();

        $this->postJson("/api/v1/applications/{$app->id}/resubmit", ['data' => $this->body()['data']])->assertStatus(422);

        $app->update(['status' => ApplicationStatus::NeedsFix]);
        $this->postJson("/api/v1/applications/{$app->id}/resubmit", ['data' => $this->body()['data']])
            ->assertOk()->assertJsonPath('application.status', 'sent');
        $this->assertSame(['sent', 'sent'], $app->histories()->pluck('status')->map->value->all());
    }

    public function test_other_residents_cannot_see_or_download(): void
    {
        $owner = $this->resident();
        Sanctum::actingAs($owner);
        $p = $this->program();
        $this->postJson("/api/v1/aid-programs/{$p->id}/applications", $this->body())->assertCreated();
        $app = AidApplication::first();
        $doc = $app->documents->first();

        $this->getJson("/api/v1/applications/{$app->id}")->assertOk()->assertJsonPath('data.answers.pekerjaan', 'Buruh tani');
        $this->get("/api/v1/applications/{$app->id}/documents/{$doc->id}")->assertOk();

        Sanctum::actingAs($this->resident());
        $this->getJson("/api/v1/applications/{$app->id}")->assertNotFound();
        $this->getJson("/api/v1/applications/{$app->id}/documents/{$doc->id}")->assertNotFound();
    }
}
