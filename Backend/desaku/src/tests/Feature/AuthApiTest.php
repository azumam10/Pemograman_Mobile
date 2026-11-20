<?php

namespace Tests\Feature;

use App\Enums\UserRole;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class AuthApiTest extends TestCase
{
    use RefreshDatabase;

    private array $payload = [
        'name' => 'Warga Baru', 'nik' => '3603019900000042', 'kk' => '3603019900000043',
        'phone' => '081277778888', 'password' => 'password1',
    ];

    public function test_register_creates_pending_resident_with_encrypted_nik(): void
    {
        $this->postJson('/api/v1/auth/register', $this->payload)
            ->assertCreated()
            ->assertJsonPath('user.verification_status', 'pending')
            ->assertJsonPath('user.nik_masked', '3603 •••• •••• 0042');

        $this->assertDatabaseMissing('users', ['nik' => '3603019900000042']); // tersimpan terenkripsi
        $this->assertNotNull(User::findByNik('3603019900000042'));
        $this->assertSame('77778888', substr(User::first()->phone, -8));
    }

    public function test_duplicate_nik_and_phone_are_rejected(): void
    {
        $this->postJson('/api/v1/auth/register', $this->payload)->assertCreated();

        $this->postJson('/api/v1/auth/register', ['phone' => '081200000001'] + $this->payload)
            ->assertStatus(422)->assertJsonValidationErrors('nik');

        $this->postJson('/api/v1/auth/register', ['nik' => '3603019900000099'] + $this->payload)
            ->assertStatus(422)->assertJsonValidationErrors('phone');
    }

    public function test_login_by_nik_or_phone_and_reject_wrong_password(): void
    {
        $user = $this->resident(['nik' => '3603010101900001', 'phone' => '81234567890']);

        $this->postJson('/api/v1/auth/login', ['identifier' => '3603010101900001', 'password' => 'password1'])
            ->assertOk()->assertJsonStructure(['token', 'user']);
        $this->postJson('/api/v1/auth/login', ['identifier' => '+6281234567890', 'password' => 'password1'])->assertOk();
        $this->postJson('/api/v1/auth/login', ['identifier' => '081234567890', 'password' => 'salah'])->assertStatus(401);
        $this->assertSame(UserRole::Resident, $user->role);
    }

    public function test_admin_cannot_use_mobile_login(): void
    {
        $admin = $this->staff();
        $this->postJson('/api/v1/auth/login', ['identifier' => $admin->email, 'password' => 'admin1234'])->assertStatus(401);
    }

    public function test_endpoints_require_token(): void
    {
        $this->getJson('/api/v1/me')->assertUnauthorized();
        $this->getJson('/api/v1/activities')->assertUnauthorized();
    }
}
