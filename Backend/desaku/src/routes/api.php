<?php

use App\Http\Controllers\Api\V1;
use Illuminate\Support\Facades\Route;

Route::prefix('v1')->group(function () {
    // ---- Publik
    Route::post('auth/register', [V1\AuthController::class, 'register'])->middleware('throttle:10,1');
    Route::post('auth/login', [V1\AuthController::class, 'login'])->middleware('throttle:login');
    Route::post('auth/forgot-password', [V1\AuthController::class, 'forgotPassword'])->middleware('throttle:5,1');
    Route::post('auth/reset-password', [V1\AuthController::class, 'resetPassword'])->middleware('throttle:5,1');

    // ---- Wajib login
    Route::middleware('auth:sanctum')->group(function () {
        Route::post('auth/logout', [V1\AuthController::class, 'logout']);

        Route::get('me', [V1\ProfileController::class, 'show']);
        Route::patch('me', [V1\ProfileController::class, 'update']);
        Route::post('me/photo', [V1\ProfileController::class, 'photo']);
        Route::post('me/device-token', [V1\ProfileController::class, 'deviceToken']);
        Route::delete('me/device-token', [V1\ProfileController::class, 'removeDeviceToken']);

        Route::get('news', [V1\NewsController::class, 'index']);
        Route::get('news/{news}', [V1\NewsController::class, 'show']);

        Route::get('activities', [V1\ActivityController::class, 'index']);
        Route::get('activities/{activity}', [V1\ActivityController::class, 'show']);
        Route::get('me/activities', [V1\ActivityController::class, 'mine']);

        Route::get('aid-programs', [V1\AidProgramController::class, 'index']);
        Route::get('aid-programs/{aidProgram}', [V1\AidProgramController::class, 'show']);
        Route::get('me/applications', [V1\AidApplicationController::class, 'index']);
        Route::get('applications/{application}', [V1\AidApplicationController::class, 'show']);
        Route::get('applications/{application}/documents/{document}', [V1\AidApplicationController::class, 'document']);

        Route::get('notifications', [V1\NotificationController::class, 'index']);
        Route::get('notifications/unread-count', [V1\NotificationController::class, 'unreadCount']);
        Route::post('notifications/read-all', [V1\NotificationController::class, 'readAll']);
        Route::post('notifications/{id}/read', [V1\NotificationController::class, 'read']);

        // ---- Hanya warga terverifikasi (BR-01)
        Route::middleware('verified.resident')->group(function () {
            Route::post('activities/{activity}/register', [V1\ActivityController::class, 'register']);
            Route::delete('activities/{activity}/register', [V1\ActivityController::class, 'cancel']);

            Route::post('aid-programs/{aidProgram}/applications', [V1\AidApplicationController::class, 'store']);
            Route::post('applications/{application}/resubmit', [V1\AidApplicationController::class, 'resubmit']);
        });
    });
});
