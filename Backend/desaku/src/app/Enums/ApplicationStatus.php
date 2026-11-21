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

    /** Warna status, sama dengan aplikasi mobile (lib/core/app_theme.dart). */
    public function color(): string
    {
        return match ($this) {
            self::Sent => '#2F6FB5',      // info
            self::Verifying => '#B27A00', // warning
            self::NeedsFix => '#D2691E',  // orange
            self::Approved => '#1E8E5A',  // success
            self::Rejected => '#C62B3B',  // danger
        };
    }

    /**
     * Urutan tetap pada grafik (batang bertumpuk dan batang tersegmen).
     * Dipilih dari 120 kemungkinan memakai validate_palette.py: lolos semua gerbang keras
     * (lantai penglihatan normal dan kontras); selisih terburuk untuk buta warna 6,4 sehingga
     * grafik wajib punya penanda tambahan (celah 2px, legenda berangka, tooltip, tampilan tabel).
     *
     * @return array<int, self>
     */
    public static function chartOrder(): array
    {
        return [self::Approved, self::NeedsFix, self::Sent, self::Verifying, self::Rejected];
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
