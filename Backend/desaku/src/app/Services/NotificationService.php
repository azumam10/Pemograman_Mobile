<?php

namespace App\Services;

use App\Enums\NotifType;
use App\Jobs\SendPushNotification;
use App\Models\User;
use App\Services\FcmService;
use App\Notifications\AppNotification;

class NotificationService
{
    /** Simpan ke riwayat notifikasi (langsung), lalu antre push ke perangkat. */
    public function notify(User $user, NotifType $type, string $title, string $body, ?string $targetId = null): void
    {
        $user->notify(new AppNotification($type, $title, $body, $targetId));

        // Antrean push hanya dipakai jika FCM sudah dikonfigurasi
        if (app(FcmService::class)->enabled()) {
            SendPushNotification::dispatch($user->id, $title, $body, [
                'type' => $type->value,
                'target_id' => $targetId,
            ])->afterCommit();
        }
    }

    /** Kirim ke seluruh warga terverifikasi (kegiatan baru, pengumuman). */
    public function broadcast(NotifType $type, string $title, string $body, ?string $targetId = null): void
    {
        User::verifiedResidents()->chunkById(200, function ($users) use ($type, $title, $body, $targetId) {
            foreach ($users as $user) {
                $this->notify($user, $type, $title, $body, $targetId);
            }
        });
    }
}
