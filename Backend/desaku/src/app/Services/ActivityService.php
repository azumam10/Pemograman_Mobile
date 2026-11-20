<?php

namespace App\Services;

use App\Enums\ActivityStatus;
use App\Enums\NotifType;
use App\Enums\RegistrationStatus;
use App\Exceptions\BusinessRuleException;
use App\Models\Activity;
use App\Models\ActivityRegistration;
use App\Models\User;
use Illuminate\Support\Facades\DB;

class ActivityService
{
    public function __construct(private NotificationService $notifications) {}

    /** FR-09, FR-10: kuota dicek di dalam transaksi dengan kunci baris agar tidak kelebihan. */
    public function register(User $user, Activity $activity): void
    {
        DB::transaction(function () use ($user, $activity) {
            $activity = Activity::whereKey($activity->id)->lockForUpdate()->firstOrFail();

            if ($activity->isCancelled()) {
                throw new BusinessRuleException('Kegiatan ini telah dibatalkan oleh penyelenggara.');
            }
            if ($activity->isPast()) {
                throw new BusinessRuleException('Kegiatan ini sudah lewat, pendaftaran ditutup.');
            }

            $existing = ActivityRegistration::where('user_id', $user->id)->where('activity_id', $activity->id)->first();
            if ($existing?->status === RegistrationStatus::Registered) {
                throw new BusinessRuleException('Anda sudah terdaftar pada kegiatan ini.');
            }

            $registered = ActivityRegistration::where('activity_id', $activity->id)
                ->where('status', RegistrationStatus::Registered->value)->count();
            if ($registered >= $activity->quota) {
                throw new BusinessRuleException('Kuota kegiatan sudah penuh.');
            }

            ActivityRegistration::updateOrCreate(
                ['user_id' => $user->id, 'activity_id' => $activity->id],
                ['status' => RegistrationStatus::Registered, 'registered_at' => now(), 'cancelled_at' => null],
            );
        });

        $this->notifications->notify($user, NotifType::Activity,
            'Pendaftaran kegiatan berhasil', "Anda terdaftar pada \"{$activity->title}\".", (string) $activity->id);
    }

    public function cancel(User $user, Activity $activity): void
    {
        $registration = ActivityRegistration::where('user_id', $user->id)
            ->where('activity_id', $activity->id)
            ->where('status', RegistrationStatus::Registered->value)->first();

        if (! $registration) {
            throw new BusinessRuleException('Anda belum terdaftar pada kegiatan ini.');
        }
        if (! $activity->canCancel()) {
            throw new BusinessRuleException('Batas waktu pembatalan telah lewat.');
        }

        $registration->update(['status' => RegistrationStatus::Cancelled, 'cancelled_at' => now()]);

        $this->notifications->notify($user, NotifType::Activity,
            'Pendaftaran dibatalkan', "Pendaftaran Anda pada \"{$activity->title}\" telah dibatalkan.", (string) $activity->id);
    }

    /** Admin membatalkan kegiatan: seluruh peserta diberi tahu. */
    public function cancelByAdmin(Activity $activity): void
    {
        $activity->update(['status' => ActivityStatus::Cancelled]);

        $activity->registrations()->where('status', RegistrationStatus::Registered->value)
            ->with('user')->get()->each(fn ($r) => $this->notifications->notify(
                $r->user, NotifType::Activity, 'Kegiatan dibatalkan',
                "Kegiatan \"{$activity->title}\" dibatalkan oleh penyelenggara.", (string) $activity->id,
            ));
    }
}
