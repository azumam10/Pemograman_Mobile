<?php

namespace App\Http\Resources;

use App\Models\Activity;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/** @mixin Activity */
class ActivityResource extends JsonResource
{
    public function toArray(Request $request): array
    {
        $registered = $this->registeredCount();

        return [
            'id' => $this->id,
            'title' => $this->title,
            'description' => $this->description,
            'starts_at' => $this->starts_at->toIso8601String(),
            'location' => $this->location,
            'organizer' => $this->organizer,
            'category' => $this->category,
            'quota' => $this->quota,
            'registered' => $registered,
            'remaining' => max(0, $this->quota - $registered),
            'is_full' => $registered >= $this->quota,
            'is_past' => $this->isPast(),
            'is_cancelled' => $this->isCancelled(),
            'cancel_deadline' => $this->cancelDeadline()->toIso8601String(),
            'can_cancel' => $this->canCancel(),
            'is_registered' => (bool) ($this->is_registered ?? false),
        ];
    }
}
