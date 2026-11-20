<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

/** Hanya warga terverifikasi yang boleh memakai layanan (BR-01). */
class EnsureResidentVerified
{
    public function handle(Request $request, Closure $next)
    {
        if (! $request->user()?->isVerified()) {
            return response()->json(['message' => 'Akun Anda belum diverifikasi admin desa.'], 403);
        }

        return $next($request);
    }
}
