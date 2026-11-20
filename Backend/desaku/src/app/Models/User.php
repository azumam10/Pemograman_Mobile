<?php

namespace App\Models;

use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Laravel\Sanctum\HasApiTokens;

class User extends Authenticatable
{
    use HasApiTokens, HasFactory, Notifiable;

    protected $fillable = [
        'name', 'email', 'phone', 'nik', 'kk', 'password', 'role',
        'verification_status', 'reject_reason', 'photo_path', 'verified_at', 'verified_by',
    ];

    protected $hidden = ['password', 'remember_token', 'nik', 'kk', 'nik_hash'];

    protected function casts(): array
    {
        return [
            'nik' => 'encrypted',
            'kk' => 'encrypted',
            'password' => 'hashed',
            'role' => UserRole::class,
            'verification_status' => VerificationStatus::class,
            'verified_at' => 'datetime',
        ];
    }

    protected static function booted(): void
    {
        static::saving(function (User $user) {
            if ($user->isDirty('nik')) {
                $user->nik_hash = $user->nik ? self::hashNik($user->nik) : null;
            }
            if ($user->isDirty('phone') && $user->phone) {
                $user->phone = self::normalizePhone($user->phone);
            }
        });
    }

    /** HMAC NIK: NIK dienkripsi di database, tetapi tetap bisa dicari dan dijamin unik. */
    public static function hashNik(string $nik): string
    {
        return hash_hmac('sha256', $nik, (string) config('app.key'));
    }

    public static function findByNik(string $nik): ?self
    {
        return static::where('nik_hash', self::hashNik($nik))->first();
    }

    /** 0812…, +62812…, 62812… semuanya menjadi 812… */
    public static function normalizePhone(string $phone): string
    {
        return preg_replace('/^(62|0)/', '', preg_replace('/\D/', '', $phone));
    }

    public static function mask(?string $value): ?string
    {
        if ($value === null) {
            return null;
        }

        return strlen($value) === 16
            ? substr($value, 0, 4).' •••• •••• '.substr($value, 12)
            : $value;
    }

    public function isResident(): bool
    {
        return $this->role === UserRole::Resident;
    }

    public function isVerified(): bool
    {
        return $this->isResident() && $this->verification_status === VerificationStatus::Verified;
    }

    public function isStaff(): bool
    {
        return in_array($this->role, [UserRole::Admin, UserRole::ContentAdmin], true);
    }

    public function scopeResidents($query)
    {
        return $query->where('role', UserRole::Resident->value);
    }

    public function scopeVerifiedResidents($query)
    {
        return $query->residents()->where('verification_status', VerificationStatus::Verified->value);
    }

    public function photoUrl(): ?string
    {
        return $this->photo_path ? url('storage/'.$this->photo_path) : null;
    }

    public function applications(): HasMany
    {
        return $this->hasMany(AidApplication::class);
    }

    public function activityRegistrations(): HasMany
    {
        return $this->hasMany(ActivityRegistration::class);
    }

    public function deviceTokens(): HasMany
    {
        return $this->hasMany(DeviceToken::class);
    }
}
