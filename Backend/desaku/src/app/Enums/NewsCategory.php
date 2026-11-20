<?php

namespace App\Enums;

enum NewsCategory: string
{
    case Berita = 'berita';
    case Pengumuman = 'pengumuman';

    public function label(): string
    {
        return ucfirst($this->value);
    }
}
