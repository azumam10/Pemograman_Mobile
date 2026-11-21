<?php

namespace App\Providers;

use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Http\Request;
use Illuminate\Pagination\Paginator;
use App\Enums\ApplicationStatus;
use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Models\AidApplication;
use App\Models\User;
use Illuminate\Support\Facades\RateLimiter;
use Illuminate\Support\Facades\View;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        //
    }

    public function boot(): void
    {
        Paginator::useBootstrapFive();

        // Lencana angka pada menu samping: pekerjaan yang menunggu admin penuh.
        View::composer('admin.layout', function ($view) {
            if (auth()->user()?->role === UserRole::Admin) {
                $view->with('navCounts', [
                    'residents' => User::residents()->where('verification_status', VerificationStatus::Pending->value)->count(),
                    'applications' => AidApplication::whereIn('status', [ApplicationStatus::Sent->value, ApplicationStatus::Verifying->value])->count(),
                ]);
            }
        });

        // Batasi percobaan login: 5x/menit per kombinasi IP + NIK/HP (cegah tebak kata sandi)
        RateLimiter::for('login', fn (Request $request) => Limit::perMinute(5)
            ->by($request->ip().'|'.strtolower((string) $request->input('identifier'))));
    }
}
