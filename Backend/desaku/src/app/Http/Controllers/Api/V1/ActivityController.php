<?php

namespace App\Http\Controllers\Api\V1;

use App\Enums\ActivityStatus;
use App\Enums\RegistrationStatus;
use App\Http\Controllers\Controller;
use App\Http\Resources\ActivityResource;
use App\Models\Activity;
use App\Services\ActivityService;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class ActivityController extends Controller
{
    /** Daftar kegiatan yang tidak dibatalkan, terurut dari yang terdekat. */
    public function index(Request $request): AnonymousResourceCollection
    {
        $activities = $this->query($request)
            ->where('status', ActivityStatus::Published->value)
            ->when($request->category, fn ($q, $c) => $q->where('category', $c))
            ->when($request->boolean('upcoming'), fn ($q) => $q->where('starts_at', '>=', now()))
            ->orderBy('starts_at')
            ->get();

        return ActivityResource::collection($activities);
    }

    public function show(Request $request, Activity $activity): ActivityResource
    {
        return new ActivityResource($this->query($request)->findOrFail($activity->id));
    }

    /** Kegiatan yang saya ikuti (termasuk yang dibatalkan penyelenggara). */
    public function mine(Request $request): AnonymousResourceCollection
    {
        $activities = $this->query($request)
            ->whereHas('registrations', fn ($q) => $q->where('user_id', $request->user()->id)
                ->where('status', RegistrationStatus::Registered->value))
            ->orderBy('starts_at')->get();

        return ActivityResource::collection($activities);
    }

    public function register(Request $request, Activity $activity, ActivityService $service): JsonResponse
    {
        $service->register($request->user(), $activity);

        return response()->json([
            'message' => 'Pendaftaran berhasil.',
            'activity' => new ActivityResource($this->query($request)->findOrFail($activity->id)),
        ], 201);
    }

    public function cancel(Request $request, Activity $activity, ActivityService $service): JsonResponse
    {
        $service->cancel($request->user(), $activity);

        return response()->json([
            'message' => 'Pendaftaran dibatalkan.',
            'activity' => new ActivityResource($this->query($request)->findOrFail($activity->id)),
        ]);
    }

    private function query(Request $request)
    {
        $userId = $request->user()->id;

        return Activity::withRegisteredCount()->withExists([
            'registrations as is_registered' => fn ($q) => $q->where('user_id', $userId)
                ->where('status', RegistrationStatus::Registered->value),
        ]);
    }
}
