<?php

namespace App\Http\Controllers\Api\V1;

use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Exceptions\BusinessRuleException;
use App\Http\Controllers\Controller;
use App\Http\Resources\UserResource;
use App\Models\User;
use App\Services\OtpService;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;
use Illuminate\Validation\Rule;

class AuthController extends Controller
{
    /** FR-01, FR-02, FR-03: akun baru berstatus "menunggu verifikasi". */
    public function register(Request $request): JsonResponse
    {
        $request->merge(['phone' => User::normalizePhone((string) $request->input('phone'))]);

        $data = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'nik' => ['required', 'digits:16', function ($attribute, $value, $fail) {
                if (User::findByNik($value)) {
                    $fail('NIK sudah terdaftar pada akun lain. Hubungi kantor desa bila ini kesalahan.');
                }
            }],
            'kk' => ['required', 'digits:16'],
            'phone' => ['required', 'regex:/^\d{9,13}$/', Rule::unique('users', 'phone')],
            'password' => ['required', 'string', 'min:8', 'max:100'],
        ], ['phone.unique' => 'Nomor HP sudah terdaftar pada akun lain.']);

        $user = User::create($data + [
            'role' => UserRole::Resident,
            'verification_status' => VerificationStatus::Pending,
        ]);

        return $this->tokenResponse($user, 201);
    }

    /** FR-05: masuk memakai NIK atau nomor HP. */
    public function login(Request $request): JsonResponse
    {
        $data = $request->validate([
            'identifier' => ['required', 'string', 'max:30'],
            'password' => ['required', 'string'],
        ]);

        $id = preg_replace('/\D/', '', $data['identifier']);
        $user = strlen($id) === 16 ? User::findByNik($id) : User::where('phone', User::normalizePhone($id))->first();

        if (! $user || ! $user->isResident() || ! Hash::check($data['password'], $user->password)) {
            throw new BusinessRuleException('NIK / nomor HP atau kata sandi salah.', 401);
        }

        return $this->tokenResponse($user);
    }

    public function logout(Request $request): JsonResponse
    {
        $request->user()->currentAccessToken()->delete();

        return response()->json(['message' => 'Berhasil keluar.']);
    }

    public function forgotPassword(Request $request, OtpService $otp): JsonResponse
    {
        $request->merge(['phone' => User::normalizePhone((string) $request->input('phone'))]);
        $request->validate(['phone' => ['required', 'regex:/^\d{9,13}$/']]);

        $phone = $request->input('phone');
        // Respons sama baik nomor terdaftar maupun tidak, agar nomor warga tidak bisa ditebak.
        $code = null;
        if (User::residents()->where('phone', $phone)->exists()) {
            $code = $otp->send($phone, 'reset_password');
        }

        return response()->json([
            'message' => 'Jika nomor terdaftar, kode OTP telah dikirim.',
            'debug_code' => config('app.debug') ? $code : null,
        ]);
    }

    public function resetPassword(Request $request, OtpService $otp): JsonResponse
    {
        $request->merge(['phone' => User::normalizePhone((string) $request->input('phone'))]);
        $data = $request->validate([
            'phone' => ['required', 'regex:/^\d{9,13}$/'],
            'code' => ['required', 'digits:6'],
            'password' => ['required', 'string', 'min:8', 'max:100'],
        ]);

        $otp->verify($data['phone'], 'reset_password', $data['code']);

        $user = User::residents()->where('phone', $data['phone'])->first();
        if (! $user) {
            throw new BusinessRuleException('Kode OTP tidak valid atau sudah kedaluwarsa.');
        }

        $user->update(['password' => $data['password']]);
        $user->tokens()->delete(); // semua perangkat harus masuk ulang

        return response()->json(['message' => 'Kata sandi berhasil diubah. Silakan masuk kembali.']);
    }

    private function tokenResponse(User $user, int $status = 200): JsonResponse
    {
        return response()->json([
            'token' => $user->createToken('mobile')->plainTextToken,
            'user' => new UserResource($user),
        ], $status);
    }
}
