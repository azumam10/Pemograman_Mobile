<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Models\ActivityLog;

/** FR-30 */
class ActivityLogController extends Controller
{
    public function __invoke()
    {
        return view('admin.logs.index', ['logs' => ActivityLog::with('admin')->orderByDesc('id')->paginate(25)]);
    }
}
