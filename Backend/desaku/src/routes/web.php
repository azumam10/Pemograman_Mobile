<?php

use App\Http\Controllers\Admin;
use Illuminate\Support\Facades\Route;

Route::redirect('/', '/admin');

Route::prefix('admin')->name('admin.')->group(function () {
    Route::middleware('guest')->group(function () {
        Route::get('login', [Admin\AuthController::class, 'showLogin'])->name('login');
        Route::post('login', [Admin\AuthController::class, 'login'])->middleware('throttle:10,1');
    });

    Route::middleware(['auth', 'admin.role:admin,content_admin'])->group(function () {
        Route::post('logout', [Admin\AuthController::class, 'logout'])->name('logout');
        Route::get('/', Admin\DashboardController::class)->name('dashboard');

        // ---- Admin penuh dan admin konten: kegiatan & berita
        Route::resource('activities', Admin\ActivityController::class)->except([]);
        Route::post('activities/{activity}/cancel', [Admin\ActivityController::class, 'cancel'])->name('activities.cancel');
        Route::resource('news', Admin\NewsController::class)->except(['show']);

        // ---- Hanya admin penuh
        Route::middleware('admin.role:admin')->group(function () {
            Route::get('residents', [Admin\ResidentController::class, 'index'])->name('residents.index');
            Route::get('residents/{resident}', [Admin\ResidentController::class, 'show'])->name('residents.show');
            Route::post('residents/{resident}/approve', [Admin\ResidentController::class, 'approve'])->name('residents.approve');
            Route::post('residents/{resident}/reject', [Admin\ResidentController::class, 'reject'])->name('residents.reject');

            Route::resource('programs', Admin\AidProgramController::class)->except(['show']);

            Route::get('applications', [Admin\AidApplicationController::class, 'index'])->name('applications.index');
            Route::get('applications/{application}', [Admin\AidApplicationController::class, 'show'])->name('applications.show');
            Route::post('applications/{application}/status', [Admin\AidApplicationController::class, 'status'])->name('applications.status');
            Route::get('documents/{document}', [Admin\AidApplicationController::class, 'document'])->name('documents.show');

            Route::resource('admins', Admin\AdminUserController::class)->only(['index', 'create', 'store', 'destroy']);
            Route::get('logs', Admin\ActivityLogController::class)->name('logs.index');
        });
    });
});
