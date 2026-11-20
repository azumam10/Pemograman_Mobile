<?php

namespace App\Http\Resources;

use App\Models\AidApplication;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/** @mixin AidApplication */
class AidApplicationResource extends JsonResource
{
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'program' => new AidProgramResource($this->whenLoaded('program')),
            'program_id' => $this->aid_program_id,
            'answers' => $this->data, // bukan 'data': kunci itu dipakai pembungkus respons
            'status' => $this->status->value,
            'status_label' => $this->status->label(),
            'reason' => $this->status_reason,
            'submitted_at' => $this->submitted_at->toIso8601String(),
            'documents' => $this->whenLoaded('documents', fn () => $this->documents->map(fn ($d) => [
                'id' => $d->id,
                'label' => $d->label,
                'file_name' => $d->original_name,
                'size_bytes' => $d->size,
                'download_url' => url("api/v1/applications/{$this->id}/documents/{$d->id}"),
            ])),
            'history' => $this->whenLoaded('histories', fn () => $this->histories->map(fn ($h) => [
                'status' => $h->status->value,
                'status_label' => $h->status->label(),
                'reason' => $h->reason,
                'time' => $h->created_at->toIso8601String(),
            ])),
        ];
    }
}
