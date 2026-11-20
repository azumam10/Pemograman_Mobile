<?php

namespace App\Enums;

/** FR-21: status pengajuan bantuan. */
enum ApplicationStatus: string
{
    case Sent = 'sent';
    case Verifying = 'verifying';
    case NeedsFix = 'needs_fix';
    case Approved = 'approved';
    case Rejected = 'rejected';

    public function label(): string
    {
        return match ($this) {
            self::Sent => 'Dikirim',
            self::Verifying => 'Sedang Diverifikasi',
            self::NeedsFix => 'Perlu Perbaikan',
            self::Approved => 'Disetujui',
            self::Rejected => 'Ditolak',
        };
    }

    /** FR-24: alasan wajib untuk Perlu Perbaikan dan Ditolak. */
    public function requiresReason(): bool
    {
        return in_array($this, [self::NeedsFix, self::Rejected], true);
    }

    public function isFinal(): bool
    {
        return in_array($this, [self::Approved, self::Rejected], true);
    }

    /** Status yang boleh dipilih admin. */
    public static function adminChoices(): array
    {
        return [self::Verifying, self::NeedsFix, self::Approved, self::Rejected];
    }
}
