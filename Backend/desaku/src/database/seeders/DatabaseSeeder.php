<?php

namespace Database\Seeders;

use App\Enums\ActivityStatus;
use App\Enums\ApplicationStatus;
use App\Enums\NewsCategory;
use App\Enums\NotifType;
use App\Enums\RegistrationStatus;
use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Models\Activity;
use App\Models\ActivityRegistration;
use App\Models\AidApplication;
use App\Models\AidProgram;
use App\Models\ApplicationStatusHistory;
use App\Models\News;
use App\Models\User;
use App\Notifications\AppNotification;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;

/**
 * Data contoh yang sama dengan data dummy di aplikasi Flutter.
 * Hanya untuk development: kata sandi admin sengaja sederhana.
 */
class DatabaseSeeder extends Seeder
{
    private function at(int $days, int $hour, int $minute = 0)
    {
        return now()->addDays($days)->setTime($hour, $minute);
    }

    public function run(): void
    {
        if (app()->isProduction()) {
            $this->command->error('Seeder demo tidak boleh dijalankan di production.');

            return;
        }

        $residentPass = Hash::make('demo1234');

        // ---------------------------------------------------------- admin
        $admin = User::create([
            'name' => 'Admin Desa Sukamaju', 'email' => 'admin@desaku.test', 'password' => 'admin1234',
            'role' => UserRole::Admin, 'verification_status' => VerificationStatus::Verified,
        ]);
        User::create([
            'name' => 'Admin Konten Sukamaju', 'email' => 'konten@desaku.test', 'password' => 'konten1234',
            'role' => UserRole::ContentAdmin, 'verification_status' => VerificationStatus::Verified,
        ]);

        // ---------------------------------------------------------- warga
        $resident = fn (array $a) => User::create($a + [
            'password' => $residentPass, 'role' => UserRole::Resident,
            'verification_status' => VerificationStatus::Verified, 'verified_at' => now(), 'verified_by' => $admin->id,
        ]);

        $demo = $resident(['name' => 'Azkiya Zahrul Umam', 'nik' => '3603010101900001', 'kk' => '3603010101900099', 'phone' => '81234567890']);
        $resident(['name' => 'Siti Aminah', 'nik' => '3603010202910002', 'kk' => '3603010202910088', 'phone' => '81211112222']);
        User::create([ // menunggu verifikasi: untuk mencoba alur admin
            'name' => 'Budi Santoso', 'nik' => '3603010303920003', 'kk' => '3603010303920077', 'phone' => '81298765432',
            'password' => $residentPass, 'role' => UserRole::Resident, 'verification_status' => VerificationStatus::Pending,
        ]);

        // Warga pengisi agar jumlah peserta kegiatan sama dengan data contoh Flutter
        $faker = fake('id_ID');
        $fillers = collect(range(1, 70))->map(fn ($i) => $resident([
            'name' => $faker->name(),
            'nik' => '36030199'.str_pad((string) $i, 8, '0', STR_PAD_LEFT),
            'kk' => '3603019900'.str_pad((string) $i, 6, '0', STR_PAD_LEFT),
            'phone' => '8139'.str_pad((string) $i, 7, '0', STR_PAD_LEFT),
        ]));

        // ------------------------------------------------------- kegiatan
        $defs = [
            ['Posyandu Balita Melati II', 'Penimbangan balita, pemberian vitamin A, imunisasi dasar, dan konsultasi gizi bersama bidan desa. Bawa buku KIA dan kartu menuju sehat (KMS).', $this->at(4, 8), 'Balai Dusun 2', 'Kader Posyandu & Puskesmas', 60, 'Kesehatan', 32],
            ['Kerja Bakti Saluran Irigasi', 'Pembersihan saluran irigasi menjelang musim tanam bersama Dinas Pertanian. Warga diminta membawa cangkul, sabit, dan sarung tangan.', $this->at(9, 7), 'Saluran Irigasi Blok Barat', 'Pemerintah Desa Sukamaju', 100, 'Gotong Royong', 41],
            ['Penyuluhan Pertanian Organik', 'Pelatihan pembuatan pupuk organik dari limbah rumah tangga untuk petani dan kelompok tani.', $this->at(14, 9), 'Aula Kantor Desa', 'Dinas Pertanian Kab. Tangerang', 40, 'Pertanian', 40],
            ['Senam Lansia Sehat', 'Senam ringan dan cek tekanan darah gratis bagi warga lanjut usia.', now()->addHours(10), 'Lapangan Desa', 'Karang Werda', 50, 'Kesehatan', 18],
            ['Musyawarah Desa Perencanaan Pembangunan', 'Pembahasan usulan pembangunan desa tahun anggaran mendatang. Kehadiran warga sangat diharapkan.', $this->at(-6, 19), 'Aula Kantor Desa', 'BPD Sukamaju', 80, 'Musyawarah', 66],
        ];
        $activities = [];
        foreach ($defs as [$title, $desc, $start, $loc, $org, $quota, $cat, $count]) {
            $a = Activity::create([
                'title' => $title, 'description' => $desc, 'starts_at' => $start, 'location' => $loc,
                'organizer' => $org, 'quota' => $quota, 'category' => $cat,
                'status' => ActivityStatus::Published, 'created_by' => $admin->id,
            ]);
            $rows = $fillers->take($count)->map(fn ($u) => [
                'user_id' => $u->id, 'activity_id' => $a->id, 'status' => RegistrationStatus::Registered->value,
                'registered_at' => now()->subDays(2), 'created_at' => now(), 'updated_at' => now(),
            ])->all();
            ActivityRegistration::insert($rows);
            $activities[] = $a;
        }

        // ------------------------------------------------ program bantuan
        $p1 = AidProgram::create([
            'name' => 'Bantuan Ibu Hamil & Menyusui',
            'description' => 'Bantuan gizi dan pendampingan kesehatan bagi ibu hamil dan ibu menyusui dari keluarga kurang mampu.',
            'icon' => 'pregnant_woman',
            'requirements' => ['Warga Desa Sukamaju yang telah terverifikasi', 'Sedang hamil atau menyusui bayi usia di bawah 2 tahun', 'Terdaftar di Posyandu atau Puskesmas setempat', 'Berasal dari keluarga kurang mampu'],
            'form_fields' => [
                ['key' => 'kondisi', 'label' => 'Kondisi Saat Ini', 'kind' => 'choice', 'options' => ['Hamil', 'Menyusui']],
                ['key' => 'usia', 'label' => 'Usia Kehamilan / Usia Bayi', 'kind' => 'text', 'hint' => 'Contoh: 20 minggu atau 8 bulan'],
                ['key' => 'anak', 'label' => 'Jumlah Anak', 'kind' => 'number', 'hint' => 'Contoh: 2'],
                ['key' => 'faskes', 'label' => 'Posyandu / Puskesmas Tempat Terdaftar', 'kind' => 'text', 'hint' => 'Contoh: Posyandu Melati II'],
            ],
            'required_documents' => ['Foto KTP', 'Foto Kartu Keluarga', 'Buku KIA / Surat Keterangan Bidan'],
            'period_start' => $this->at(-20, 0), 'period_end' => $this->at(25, 0), 'is_active' => true,
        ]);
        $p2 = AidProgram::create([
            'name' => 'BLT Dana Desa',
            'description' => 'Bantuan Langsung Tunai bagi keluarga miskin yang kehilangan mata pencaharian atau berpenghasilan rendah.',
            'icon' => 'payments',
            'requirements' => ['Warga Desa Sukamaju yang telah terverifikasi', 'Keluarga miskin atau kehilangan mata pencaharian', 'Belum menerima bantuan sosial lain (PKH/BPNT)', 'Tidak berstatus ASN, TNI, atau Polri'],
            'form_fields' => [
                ['key' => 'pekerjaan', 'label' => 'Pekerjaan Kepala Keluarga', 'kind' => 'text', 'hint' => 'Contoh: Buruh tani'],
                ['key' => 'penghasilan', 'label' => 'Penghasilan per Bulan (Rp)', 'kind' => 'number', 'hint' => 'Contoh: 1200000'],
                ['key' => 'tanggungan', 'label' => 'Jumlah Tanggungan Keluarga', 'kind' => 'number', 'hint' => 'Contoh: 4'],
                ['key' => 'alasan', 'label' => 'Alasan Mengajukan', 'kind' => 'multiline', 'hint' => 'Jelaskan kondisi keluarga Anda'],
            ],
            'required_documents' => ['Foto KTP', 'Foto Kartu Keluarga', 'Foto Rumah Tampak Depan'],
            'period_start' => $this->at(-15, 0), 'period_end' => $this->at(5, 0), 'is_active' => true,
        ]);
        AidProgram::create([
            'name' => 'Bantuan Rehabilitasi Rumah',
            'description' => 'Bantuan perbaikan rumah tidak layak huni bagi warga kurang mampu.',
            'icon' => 'home_repair_service',
            'requirements' => ['Warga Desa Sukamaju yang telah terverifikasi', 'Memiliki rumah sendiri dengan kondisi tidak layak huni', 'Memiliki bukti kepemilikan tanah atau surat keterangan desa'],
            'form_fields' => [['key' => 'kerusakan', 'label' => 'Bagian Rumah yang Rusak', 'kind' => 'multiline', 'hint' => 'Atap, dinding, lantai, dll.']],
            'required_documents' => ['Foto KTP', 'Foto Kondisi Rumah'],
            'period_start' => $this->at(40, 0), 'period_end' => $this->at(70, 0), 'is_active' => true,
        ]);

        // --------------------- pengajuan contoh: BLT, status Perlu Perbaikan
        $app = AidApplication::create([
            'user_id' => $demo->id, 'aid_program_id' => $p2->id,
            'data' => ['pekerjaan' => 'Buruh tani', 'penghasilan' => '1200000', 'tanggungan' => '4', 'alasan' => 'Penghasilan menurun sejak musim kemarau.'],
            'status' => ApplicationStatus::NeedsFix,
            'status_reason' => 'Foto Kartu Keluarga buram dan sebagian data tidak terbaca. Mohon unggah ulang foto yang lebih jelas.',
            'submitted_at' => $this->at(-6, 9),
        ]);
        $png = base64_decode('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==');
        foreach (['Foto KTP' => 'ktp.png', 'Foto Kartu Keluarga' => 'kk.png', 'Foto Rumah Tampak Depan' => 'rumah.png'] as $label => $file) {
            $path = "documents/{$app->id}/{$file}";
            Storage::disk('local')->put($path, $png);
            $app->documents()->create(['label' => $label, 'original_name' => $file, 'path' => $path, 'mime' => 'image/png', 'size' => strlen($png)]);
        }
        foreach ([
            [ApplicationStatus::Sent, $this->at(-6, 9), null, null],
            [ApplicationStatus::Verifying, $this->at(-5, 10), null, $admin->id],
            [ApplicationStatus::NeedsFix, $this->at(-3, 14), $app->status_reason, $admin->id],
        ] as [$status, $time, $reason, $by]) {
            ApplicationStatusHistory::create([
                'aid_application_id' => $app->id, 'status' => $status, 'reason' => $reason,
                'changed_by' => $by, 'created_at' => $time,
            ]);
        }

        // ----------------------------------------------------- berita
        $newsDefs = [
            ['Pendaftaran BLT Dana Desa Dibuka Hingga Akhir Pekan', NewsCategory::Pengumuman, $this->at(-2, 8),
                "Pemerintah Desa Sukamaju membuka pendaftaran penerima BLT Dana Desa melalui aplikasi DesaKu.\n\nWarga yang telah terverifikasi dapat mengajukan permohonan dengan melampirkan foto KTP, Kartu Keluarga, dan foto rumah.\n\nPerlu diingat: pengajuan bersifat permohonan. Penetapan penerima bantuan ditentukan oleh pemerintah desa sesuai ketentuan yang berlaku."],
            ['Warga Kerja Bakti Bersihkan Saluran Irigasi bersama Dinas Pertanian', NewsCategory::Berita, $this->at(-4, 10),
                "Ratusan warga Desa Sukamaju bergotong royong membersihkan saluran irigasi untuk menyambut musim tanam.\n\nKegiatan ini didampingi Dinas Pertanian Kabupaten Tangerang dan akan dilanjutkan pada blok barat pekan depan."],
            ['Jadwal Imunisasi Balita Bulan Ini', NewsCategory::Berita, $this->at(-7, 9),
                "Imunisasi dasar lengkap untuk balita dilaksanakan di seluruh Posyandu desa.\n\nOrang tua diminta membawa buku KIA. Pendaftaran dapat dilakukan melalui menu Kegiatan."],
            ['Pembayaran PBB Dapat Dilakukan di Kantor Desa', NewsCategory::Pengumuman, $this->at(-10, 8),
                'Warga dapat membayar PBB di Kantor Desa pada jam layanan Senin–Jumat pukul 08.00–15.00 WIB.'],
        ];
        $news = [];
        foreach ($newsDefs as [$title, $cat, $date, $body]) {
            $news[] = News::create(['title' => $title, 'category' => $cat, 'published_at' => $date, 'body' => $body, 'author_id' => $admin->id]);
        }

        // -------------------------------------- notifikasi akun demo (n1..n3)
        foreach ([
            [NotifType::Aid, 'Perbaikan diperlukan pada pengajuan BLT', 'Foto Kartu Keluarga buram. Mohon unggah ulang dokumen Anda.', (string) $app->id, $this->at(-3, 14)],
            [NotifType::Activity, 'Kegiatan baru: Posyandu Balita Melati II', 'Pendaftaran dibuka. Segera daftar sebelum kuota penuh.', (string) $activities[0]->id, $this->at(-1, 8)],
            [NotifType::News, 'Pengumuman: Pendaftaran BLT Dana Desa', 'Pendaftaran dibuka hingga akhir pekan.', (string) $news[0]->id, $this->at(-2, 8)],
        ] as [$type, $title, $body, $target, $time]) {
            $demo->notifications()->create([
                'id' => (string) Str::uuid(), 'type' => AppNotification::class,
                'data' => ['type' => $type->value, 'title' => $title, 'body' => $body, 'target_id' => $target],
                'created_at' => $time, 'updated_at' => $time,
            ]);
        }

        $this->command->info('Akun demo: warga NIK 3603010101900001 / demo1234 | admin admin@desaku.test / admin1234 | admin konten konten@desaku.test / konten1234');
    }
}
