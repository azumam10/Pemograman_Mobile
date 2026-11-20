<?php

namespace Tests;

use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Models\Activity;
use App\Models\AidProgram;
use App\Models\User;
use Illuminate\Foundation\Testing\TestCase as BaseTestCase;

abstract class TestCase extends BaseTestCase
{
    /** Pengaman: jangan pernah menjalankan tes terhadap database MySQL development. */
    public function createApplication()
    {
        // Variabel dari docker-compose (DB_CONNECTION=mysql, dst.) lebih kuat daripada phpunit.xml,
        // jadi nilai tes dipaksa di sini sebelum aplikasi dibuat.
        foreach (['DB_CONNECTION' => 'sqlite', 'DB_DATABASE' => ':memory:', 'DB_URL' => '', 'DB_USE_REPLICA' => 'false',
            'CACHE_STORE' => 'array', 'SESSION_DRIVER' => 'array', 'QUEUE_CONNECTION' => 'sync'] as $key => $value) {
            putenv("$key=$value");
            $_ENV[$key] = $_SERVER[$key] = $value;
        }

        $app = parent::createApplication();

        if ($app['config']->get('database.default') !== 'sqlite') {
            throw new \RuntimeException('Tes harus memakai sqlite, bukan '.$app['config']->get('database.default').'. Periksa phpunit.xml.');
        }

        return $app;
    }

    private static int $seq = 0;

    protected function resident(array $attrs = []): User
    {
        $n = ++self::$seq;

        return User::create($attrs + [
            'name' => "Warga $n",
            'nik' => '36030100'.str_pad((string) $n, 8, '0', STR_PAD_LEFT),
            'kk' => '36030100'.str_pad((string) $n, 8, '1', STR_PAD_LEFT),
            'phone' => '8120000'.str_pad((string) $n, 4, '0', STR_PAD_LEFT),
            'password' => 'password1',
            'role' => UserRole::Resident,
            'verification_status' => VerificationStatus::Verified,
        ]);
    }

    protected function staff(UserRole $role = UserRole::Admin): User
    {
        return User::create([
            'name' => 'Admin', 'email' => 'a'.(++self::$seq).'@desaku.test', 'password' => 'admin1234',
            'role' => $role, 'verification_status' => VerificationStatus::Verified,
        ]);
    }

    protected function activity(array $attrs = []): Activity
    {
        return Activity::create($attrs + [
            'title' => 'Kegiatan', 'description' => 'Uji', 'starts_at' => now()->addDays(5),
            'location' => 'Balai', 'organizer' => 'Desa', 'category' => 'Kesehatan', 'quota' => 10,
        ]);
    }

    protected function program(array $attrs = []): AidProgram
    {
        return AidProgram::create($attrs + [
            'name' => 'BLT', 'description' => 'Uji', 'icon' => 'payments',
            'requirements' => ['Warga terverifikasi'],
            'form_fields' => [
                ['key' => 'pekerjaan', 'label' => 'Pekerjaan', 'kind' => 'text'],
                ['key' => 'tanggungan', 'label' => 'Tanggungan', 'kind' => 'number'],
                ['key' => 'kondisi', 'label' => 'Kondisi', 'kind' => 'choice', 'options' => ['Hamil', 'Menyusui']],
            ],
            'required_documents' => ['Foto KTP', 'Foto KK'],
            'period_start' => today()->subDays(2), 'period_end' => today()->addDays(10), 'is_active' => true,
        ]);
    }
}
