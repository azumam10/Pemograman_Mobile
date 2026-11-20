<?php

namespace App\Http\Controllers\Admin;

use App\Enums\ApplicationStatus;
use App\Http\Controllers\Controller;
use App\Models\AidApplication;
use App\Models\AidProgram;
use App\Models\ApplicationDocument;
use App\Models\User;
use App\Services\AidApplicationService;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;

class AidApplicationController extends Controller
{
    public function index(Request $request)
    {
        $status = $request->query('status');
        $programId = $request->query('program');
        $q = trim((string) $request->query('q'));

        $applications = AidApplication::with(['user', 'program'])
            ->when($status, fn ($query) => $query->where('status', $status))
            ->when($programId, fn ($query) => $query->where('aid_program_id', $programId))
            ->when($q !== '', fn ($query) => $query->whereHas('user', fn ($u) => $u->where('name', 'like', "%{$q}%")))
            ->latest('submitted_at')->paginate(15)->withQueryString();

        return view('admin.applications.index', [
            'applications' => $applications,
            'programs' => AidProgram::orderBy('name')->get(['id', 'name']),
            'status' => $status, 'programId' => $programId, 'q' => $q,
        ]);
    }

    public function show(AidApplication $application)
    {
        return view('admin.applications.show', [
            'application' => $application->load(['user', 'program', 'documents', 'histories.changer']),
        ]);
    }

    /** FR-24: ubah status disertai alasan; FR-25 notifikasi ke warga dikirim oleh service. */
    public function status(Request $request, AidApplication $application, AidApplicationService $service)
    {
        $data = $request->validate([
            'status' => ['required', Rule::enum(ApplicationStatus::class)],
            'reason' => ['nullable', 'string', 'max:1000'],
        ]);

        $service->changeStatus($application, ApplicationStatus::from($data['status']), $data['reason'] ?? null, $request->user());

        return back()->with('success', 'Status pengajuan diperbarui dan warga diberi tahu.');
    }

    /** Menampilkan berkas pengajuan (disk privat) hanya untuk admin yang login. */
    public function document(ApplicationDocument $document)
    {
        return response()->file(Storage::disk('local')->path($document->path), [
            'Content-Type' => $document->mime,
            'Content-Disposition' => 'inline; filename="'.addslashes($document->original_name).'"',
            'X-Content-Type-Options' => 'nosniff',
        ]);
    }
}
