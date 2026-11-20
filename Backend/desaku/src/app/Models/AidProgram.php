<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class AidProgram extends Model
{
    protected $fillable = [
        'name', 'description', 'icon', 'requirements', 'form_fields',
        'required_documents', 'period_start', 'period_end', 'is_active',
    ];

    protected function casts(): array
    {
        return [
            'requirements' => 'array',
            'form_fields' => 'array',
            'required_documents' => 'array',
            'period_start' => 'date',
            'period_end' => 'date',
            'is_active' => 'boolean',
        ];
    }

    public function applications(): HasMany
    {
        return $this->hasMany(AidApplication::class);
    }

    public function notStarted(): bool
    {
        return today()->lt($this->period_start);
    }

    public function isOpen(): bool
    {
        return $this->is_active
            && today()->gte($this->period_start)
            && today()->lte($this->period_end);
    }
}
