<?php

namespace App\Http\Controllers\Admin;

use App\Enums\NotifType;
use App\Enums\VerificationStatus;
use App\Http\Controllers\Controller;
use App\Models\ActivityLog;
use App\Models\User;
use App\Services\NotificationService;
use Illuminate\Http\Request;

class ResidentController extends Controller
{
    public function index(Request $request)
    {
        $q = trim((string) $request->query('q'));
        $status = $request->query('status');

        $residents = User::residents()
            ->when($status, fn ($query) => $query->where('verification_status', $status))
            ->when($q !== '', function ($query) use ($q) {
                $digits = preg_replace('/\D/', '', $q);
                $query->where(function ($w) use ($q, $digits) {
                    $w->where('name', 'like', "%{$q}%");
                    if ($digits !== '') {
                        $w->orWhere('phone', 'like', '%'.User::normalizePhone($digits).'%');
                        if (strlen($digits) === 16) {
                            $w->orWhere('nik_hash', User::hashNik($digits));
                        }
                    }
                });
            })
            ->latest()->paginate(15)->withQueryString();

        return view('admin.residents.index', compact('residents', 'q', 'status'));
    }

    public function show(User $resident)
    {
        abort_unless($resident->isResident(), 404);

        return view('admin.residents.show', ['resident' => $resident->load('applications.program')]);
    }

    /** FR-04: setujui akun warga. */
    public function approve(Request $request, User $resident, NotificationService $notifications)
    {
        abort_unless($resident->isResident(), 404);

        $resident->update([
            'verification_status' => VerificationStatus::Verified,
            'reject_reason' => null,
            'verified_at' => now(),
            'verified_by' => $request->user()->id,
        ]);
        ActivityLog::record($request->user(), 'resident_verified', "Menyetujui akun warga {$resident->name}", $resident);
        $notifications->notify($resident, NotifType::Account, 'Akun Anda telah diverifikasi',
            'Selamat datang di DesaKu. Anda kini dapat mendaftar kegiatan dan mengajukan bantuan.');

        return back()->with('success', 'Akun warga disetujui.');
    }

    public function reject(Request $request, User $resident, NotificationService $notifications)
    {
        abort_unless($resident->isResident(), 404);
        $data = $request->validate(['reason' => ['required', 'string', 'max:500']]);

        $resident->update([
            'verification_status' => VerificationStatus::Rejected,
            'reject_reason' => $data['reason'],
            'verified_at' => null,
            'verified_by' => $request->user()->id,
        ]);
        ActivityLog::record($request->user(), 'resident_rejected', "Menolak akun warga {$resident->name}: {$data['reason']}", $resident);
        $notifications->notify($resident, NotifType::Account, 'Verifikasi akun ditolak', $data['reason']);

        return back()->with('success', 'Akun warga ditolak dan warga diberi tahu.');
    }
}
