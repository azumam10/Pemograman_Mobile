<?php

namespace App\Http\Resources;

use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/** @mixin User */
class UserResource extends JsonResource
{
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'nik_masked' => User::mask($this->nik),
            'kk_masked' => User::mask($this->kk),
            'phone' => $this->phone,
            'verification_status' => $this->verification_status->value,
            'reject_reason' => $this->reject_reason,
            'photo_url' => $this->photoUrl(),
        ];
    }
}
