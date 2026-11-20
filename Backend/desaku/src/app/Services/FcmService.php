<?php

namespace App\Services;

use App\Models\DeviceToken;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Log;

/**
 * Push notification via Firebase Cloud Messaging HTTP v1.
 * Nonaktif sampai FCM_PROJECT_ID dan FCM_CREDENTIALS (file service account JSON) diisi.
 * BELUM DIUJI dengan project Firebase sungguhan.
 */
class FcmService
{
    public function enabled(): bool
    {
        $path = config('services.fcm.credentials');

        return config('services.fcm.project_id') && $path && is_file($path);
    }

    public function send(array $tokens, string $title, string $body, array $data = []): void
    {
        if (! $this->enabled()) {
            Log::info('FCM nonaktif, push dilewati', ['title' => $title]);

            return;
        }

        try {
            $accessToken = $this->accessToken();
            $url = 'https://fcm.googleapis.com/v1/projects/'.config('services.fcm.project_id').'/messages:send';

            foreach ($tokens as $token) {
                $response = Http::withToken($accessToken)->timeout(10)->post($url, ['message' => [
                    'token' => $token,
                    'notification' => ['title' => $title, 'body' => $body],
                    'data' => array_map('strval', array_filter($data, fn ($v) => $v !== null)),
                ]]);

                // Token perangkat sudah tidak berlaku -> hapus
                if ($response->status() === 404) {
                    DeviceToken::where('token', $token)->delete();
                }
            }
        } catch (\Throwable $e) {
            Log::warning('FCM gagal: '.$e->getMessage());
        }
    }

    private function accessToken(): string
    {
        return Cache::remember('fcm_access_token', 3000, function () {
            $cred = json_decode(file_get_contents(config('services.fcm.credentials')), true);
            $b64 = fn (string $s) => rtrim(strtr(base64_encode($s), '+/', '-_'), '=');
            $now = time();
            $unsigned = $b64(json_encode(['alg' => 'RS256', 'typ' => 'JWT'])).'.'.$b64(json_encode([
                'iss' => $cred['client_email'],
                'scope' => 'https://www.googleapis.com/auth/firebase.messaging',
                'aud' => 'https://oauth2.googleapis.com/token',
                'iat' => $now,
                'exp' => $now + 3600,
            ]));
            openssl_sign($unsigned, $signature, $cred['private_key'], OPENSSL_ALGO_SHA256);

            return Http::asForm()->post('https://oauth2.googleapis.com/token', [
                'grant_type' => 'urn:ietf:params:oauth:grant-type:jwt-bearer',
                'assertion' => $unsigned.'.'.$b64($signature),
            ])->throw()->json('access_token');
        });
    }
}
