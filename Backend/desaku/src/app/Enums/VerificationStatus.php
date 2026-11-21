<?php

namespace App\Enums;

enum VerificationStatus: string
{
    case Pending = 'pending';
    case Verified = 'verified';
    case Rejected = 'rejected';

    /** Warna status, sama dengan aplikasi mobile. Urutan grafik: Terverifikasi, Menunggu, Ditolak. */
    public function color(): string
    {
        return match ($this) {
            self::Verified => '#1E8E5A',
            self::Pending => '#B27A00',
            self::Rejected => '#C62B3B',
        };
    }

    /** @return array<int, self> */
    public static function chartOrder(): array
    {
        return [self::Verified, self::Pending, self::Rejected];
    }

    public function label(): string
    {
        return match ($this) {
            self::Pending => 'Menunggu Verifikasi',
            self::Verified => 'Terverifikasi',
            self::Rejected => 'Ditolak',
        };
    }
}
