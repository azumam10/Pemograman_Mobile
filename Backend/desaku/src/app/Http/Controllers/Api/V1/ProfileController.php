<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\UserResource;
use App\Models\User;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;

class ProfileController extends Controller
{
    public function show(Request $request): UserResource
    {
        return new UserResource($request->user());
    }

    /** FR-06: hanya nomor HP yang boleh diubah (nama, NIK, KK tidak). */
    public function update(Request $request): UserResource
    {
        $request->merge(['phone' => User::normalizePhone((string) $request->input('phone'))]);
        $data = $request->validate([
            'phone' => ['required', 'regex:/^\d{9,13}$/', Rule::unique('users', 'phone')->ignore($request->user()->id)],
        ], ['phone.unique' => 'Nomor HP sudah terdaftar pada akun lain.']);

        $request->user()->update($data);

        return new UserResource($request->user()->fresh());
    }

    public function photo(Request $request): UserResource
    {
        $request->validate(['photo' => ['required', 'image', 'mimes:jpg,jpeg,png', 'max:5120']]);

        $user = $request->user();
        if ($user->photo_path) {
            Storage::disk('public')->delete($user->photo_path);
        }
        $user->update(['photo_path' => $request->file('photo')->store('photos', 'public')]);

        return new UserResource($user->fresh());
    }

    /** Token FCM perangkat untuk push notification (FR-13). */
    public function deviceToken(Request $request): JsonResponse
    {
        $data = $request->validate([
            'token' => ['required', 'string', 'max:512'],
            'platform' => ['nullable', 'in:android,ios'],
        ]);

        $request->user()->deviceTokens()->updateOrCreate(
            ['token' => $data['token']],
            ['platform' => $data['platform'] ?? 'android'],
        );

        return response()->json(['message' => 'Token perangkat disimpan.']);
    }

    public function removeDeviceToken(Request $request): JsonResponse
    {
        $data = $request->validate(['token' => ['required', 'string']]);
        $request->user()->deviceTokens()->where('token', $data['token'])->delete();

        return response()->json(['message' => 'Token perangkat dihapus.']);
    }
}
