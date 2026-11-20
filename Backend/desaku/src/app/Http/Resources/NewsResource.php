<?php

namespace App\Http\Resources;

use App\Models\News;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/** @mixin News */
class NewsResource extends JsonResource
{
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'title' => $this->title,
            'body' => $this->body,
            'excerpt' => strtok($this->body, "\n"),
            'category' => $this->category->value,
            'category_label' => $this->category->label(),
            'image_url' => $this->imageUrl(),
            'published_at' => $this->published_at->toIso8601String(),
            'author' => $this->author?->name ?? 'Admin Desa',
        ];
    }
}
