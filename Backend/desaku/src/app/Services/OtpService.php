<?php

namespace App\Services;

use App\Exceptions\BusinessRuleException;
use App\Models\VerificationCode;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Log;

/** OTP pemulihan kata sandi. Pengiriman SMS/WhatsApp belum tersedia: kode dicatat di log. */
class OtpService
{
    public const TTL_MINUTES = 5;
    public const MAX_ATTEMPTS = 5;

    /** @return string kode (hanya untuk dikembalikan saat APP_DEBUG) */
    public function send(string $phone, string $purpose): string
    {
        VerificationCode::where('phone', $phone)->where('purpose', $purpose)->whereNull('consumed_at')->delete();

        $code = (string) random_int(100000, 999999);
        VerificationCode::create([
            'phone' => $phone,
            'purpose' => $purpose,
            'code_hash' => Hash::make($code),
            'expires_at' => now()->addMinutes(self::TTL_MINUTES),
        ]);

        // TODO: kirim lewat gateway SMS/WhatsApp. Sementara dicatat di storage/logs/laravel.log
        Log::info("OTP {$purpose} untuk {$phone}: {$code}");

        return $code;
    }

    public function verify(string $phone, string $purpose, string $code): void
    {
        $record = VerificationCode::where('phone', $phone)->where('purpose', $purpose)
            ->whereNull('consumed_at')->latest('id')->first();

        if (! $record || $record->expires_at->isPast() || $record->attempts >= self::MAX_ATTEMPTS) {
            throw new BusinessRuleException('Kode OTP tidak valid atau sudah kedaluwarsa.');
        }

        if (! Hash::check($code, $record->code_hash)) {
            $record->increment('attempts');
            throw new BusinessRuleException('Kode OTP salah.');
        }

        $record->update(['consumed_at' => now()]);
    }
}
