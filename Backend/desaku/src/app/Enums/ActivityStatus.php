<?php

namespace App\Enums;

enum ActivityStatus: string
{
    case Published = 'published';
    case Cancelled = 'cancelled';

    public function label(): string
    {
        return $this === self::Published ? 'Aktif' : 'Dibatalkan';
    }
}
