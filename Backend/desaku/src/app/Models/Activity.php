<?php

namespace App\Models;

use App\Enums\ActivityStatus;
use App\Enums\RegistrationStatus;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Activity extends Model
{
    protected $fillable = [
        'title', 'description', 'starts_at', 'location', 'organizer',
        'category', 'quota', 'status', 'created_by',
    ];

    protected function casts(): array
    {
        return ['starts_at' => 'datetime', 'status' => ActivityStatus::class];
    }

    public function registrations(): HasMany
    {
        return $this->hasMany(ActivityRegistration::class);
    }

    public function scopeWithRegisteredCount($query)
    {
        return $query->withCount([
            'registrations as registered_count' => fn ($q) => $q->where('status', RegistrationStatus::Registered->value),
        ]);
    }

    public function registeredCount(): int
    {
        return $this->registered_count
            ?? $this->registrations()->where('status', RegistrationStatus::Registered->value)->count();
    }

    public function isPast(): bool
    {
        return $this->starts_at->isPast();
    }

    public function isCancelled(): bool
    {
        return $this->status === ActivityStatus::Cancelled;
    }

    /** Pembatalan hanya sampai 24 jam sebelum kegiatan dimulai. */
    public function cancelDeadline()
    {
        return $this->starts_at->copy()->subHours(24);
    }

    public function canCancel(): bool
    {
        return now()->lt($this->cancelDeadline());
    }
}
