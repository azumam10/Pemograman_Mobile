<?php

namespace App\Enums;

enum UserRole: string
{
    case Resident = 'resident';
    case Admin = 'admin';               // admin penuh
    case ContentAdmin = 'content_admin'; // admin konten (kegiatan & berita)

    public function label(): string
    {
        return match ($this) {
            self::Resident => 'Warga',
            self::Admin => 'Admin Penuh',
            self::ContentAdmin => 'Admin Konten',
        };
    }
}
