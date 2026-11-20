<?php

namespace App\Models;

use App\Enums\NewsCategory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class News extends Model
{
    protected $table = 'news';

    protected $fillable = ['title', 'body', 'category', 'image_path', 'published_at', 'author_id'];

    protected function casts(): array
    {
        return ['category' => NewsCategory::class, 'published_at' => 'datetime'];
    }

    public function author(): BelongsTo
    {
        return $this->belongsTo(User::class, 'author_id');
    }

    public function imageUrl(): ?string
    {
        return $this->image_path ? url('storage/'.$this->image_path) : null;
    }
}
