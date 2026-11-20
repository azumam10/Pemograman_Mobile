<?php

namespace App\Http\Resources;

use App\Models\AidProgram;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/** @mixin AidProgram */
class AidProgramResource extends JsonResource
{
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'description' => $this->description,
            'icon' => $this->icon,
            'requirements' => $this->requirements,
            'form_fields' => $this->form_fields,
            // urutan ini = nomor kolom documents[0], documents[1], ... saat mengunggah
            'required_documents' => $this->required_documents,
            'period_start' => $this->period_start->toDateString(),
            'period_end' => $this->period_end->toDateString(),
            'is_open' => $this->isOpen(),
            'not_started' => $this->notStarted(),
            'my_application_id' => $this->my_application_id ?? null,
        ];
    }
}
