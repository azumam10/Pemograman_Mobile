<?php

namespace App\Notifications;

use App\Enums\NotifType;
use Illuminate\Notifications\Notification;

/** Riwayat notifikasi di dalam aplikasi (FR-14), disimpan di tabel notifications. */
class AppNotification extends Notification
{
    public function __construct(
        public NotifType $type,
        public string $title,
        public string $body,
        public ?string $targetId = null,
    ) {}

    public function via(object $notifiable): array
    {
        return ['database'];
    }

    public function toArray(object $notifiable): array
    {
        return [
            'type' => $this->type->value,
            'title' => $this->title,
            'body' => $this->body,
            'target_id' => $this->targetId,
        ];
    }
}
