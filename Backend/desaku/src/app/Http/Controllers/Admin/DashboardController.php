<?php

namespace App\Http\Controllers\Admin;

use App\Enums\UserRole;
use App\Http\Controllers\Controller;
use App\Support\DashboardStats;
use Illuminate\Http\Request;

/** FR-27: beranda ringkas dengan statistik. */
class DashboardController extends Controller
{
    public const RANGES = [7, 30, 90];

    public function __invoke(Request $request)
    {
        $days = (int) $request->query('range');
        $days = in_array($days, self::RANGES, true) ? $days : 30;

        $full = $request->user()->role === UserRole::Admin;
        $stats = new DashboardStats($days);

        return view('admin.dashboard', [
            'days' => $days,
            'ranges' => self::RANGES,
            'full' => $full,
        ] + ($full ? $stats->full() : $stats->content()));
    }
}
