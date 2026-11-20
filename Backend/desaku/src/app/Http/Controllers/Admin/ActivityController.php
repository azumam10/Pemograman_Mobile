<?php

namespace App\Http\Controllers\Admin;

use App\Enums\NotifType;
use App\Enums\RegistrationStatus;
use App\Exceptions\BusinessRuleException;
use App\Http\Controllers\Controller;
use App\Models\Activity;
use App\Models\ActivityLog;
use App\Services\ActivityService;
use App\Services\NotificationService;
use Illuminate\Http\Request;

class ActivityController extends Controller
{
    public function index()
    {
        $activities = Activity::withRegisteredCount()->orderByDesc('starts_at')->paginate(15);

        return view('admin.activities.index', compact('activities'));
    }

    public function create()
    {
        return view('admin.activities.form', [
            'activity' => new Activity(['quota' => 50, 'starts_at' => now()->addDays(7)->setTime(8, 0)]),
        ]);
    }

    public function store(Request $request, NotificationService $notifications)
    {
        $data = $this->validated($request, 'after:now');
        $activity = Activity::create($data + ['created_by' => $request->user()->id]);

        ActivityLog::record($request->user(), 'activity_created', "Membuat kegiatan {$activity->title}", $activity);
        // FR-13: warga menerima notifikasi kegiatan baru
        $notifications->broadcast(NotifType::Activity, "Kegiatan baru: {$activity->title}",
            'Pendaftaran dibuka. Segera daftar sebelum kuota penuh.', (string) $activity->id);

        return redirect()->route('admin.activities.show', $activity)->with('success', 'Kegiatan dipublikasikan dan warga diberi tahu.');
    }

    public function show(Activity $activity)
    {
        $activity = Activity::withRegisteredCount()->findOrFail($activity->id);
        $registrations = $activity->registrations()->with('user')
            ->where('status', RegistrationStatus::Registered->value)->orderBy('registered_at')->get();

        return view('admin.activities.show', compact('activity', 'registrations'));
    }

    public function edit(Activity $activity)
    {
        return view('admin.activities.form', compact('activity'));
    }

    public function update(Request $request, Activity $activity)
    {
        $registered = $activity->registeredCount();
        $data = $this->validated($request, "min:1");
        if ($data['quota'] < $registered) {
            throw new BusinessRuleException("Kuota tidak boleh di bawah jumlah pendaftar saat ini ({$registered}).");
        }

        $activity->update($data);
        ActivityLog::record($request->user(), 'activity_updated', "Mengubah kegiatan {$activity->title}", $activity);

        return redirect()->route('admin.activities.show', $activity)->with('success', 'Kegiatan diperbarui.');
    }

    public function cancel(Request $request, Activity $activity, ActivityService $service)
    {
        if ($activity->isCancelled()) {
            throw new BusinessRuleException('Kegiatan sudah dibatalkan.');
        }
        $service->cancelByAdmin($activity);
        ActivityLog::record($request->user(), 'activity_cancelled', "Membatalkan kegiatan {$activity->title}", $activity);

        return back()->with('success', 'Kegiatan dibatalkan dan peserta diberi tahu.');
    }

    public function destroy(Request $request, Activity $activity)
    {
        if ($activity->registrations()->exists()) {
            throw new BusinessRuleException('Kegiatan sudah memiliki pendaftar. Batalkan kegiatan, jangan dihapus.');
        }
        ActivityLog::record($request->user(), 'activity_deleted', "Menghapus kegiatan {$activity->title}");
        $activity->delete();

        return redirect()->route('admin.activities.index')->with('success', 'Kegiatan dihapus.');
    }

    private function validated(Request $request, string $startRule): array
    {
        $rules = [
            'title' => ['required', 'string', 'max:150'],
            'description' => ['required', 'string', 'max:5000'],
            'starts_at' => ['required', 'date'],
            'location' => ['required', 'string', 'max:150'],
            'organizer' => ['required', 'string', 'max:150'],
            'category' => ['required', 'string', 'max:60'],
            'quota' => ['required', 'integer', 'min:1', 'max:100000'],
        ];
        if ($startRule === 'after:now') {
            $rules['starts_at'][] = 'after:now';
        }

        return $request->validate($rules);
    }
}
