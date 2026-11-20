<?php

namespace App\Http\Controllers\Admin;

use App\Enums\ActivityStatus;
use App\Enums\ApplicationStatus;
use App\Enums\VerificationStatus;
use App\Http\Controllers\Controller;
use App\Models\Activity;
use App\Models\AidApplication;
use App\Models\AidProgram;
use App\Models\News;
use App\Models\User;

/** FR-27: beranda ringkas. */
class DashboardController extends Controller
{
    public function __invoke()
    {
        return view('admin.dashboard', [
            'pendingResidents' => User::residents()->where('verification_status', VerificationStatus::Pending->value)->count(),
            'verifiedResidents' => User::verifiedResidents()->count(),
            'waitingApplications' => AidApplication::whereIn('status', [ApplicationStatus::Sent->value, ApplicationStatus::Verifying->value])->count(),
            'openPrograms' => AidProgram::where('is_active', true)->whereDate('period_start', '<=', today())->whereDate('period_end', '>=', today())->count(),
            'upcomingActivities' => Activity::where('status', ActivityStatus::Published->value)->where('starts_at', '>=', now())->count(),
            'newsCount' => News::count(),
            'recentApplications' => AidApplication::with(['user', 'program'])->latest('submitted_at')->limit(8)->get(),
            'pendingList' => User::residents()->where('verification_status', VerificationStatus::Pending->value)->latest()->limit(5)->get(),
        ]);
    }
}
