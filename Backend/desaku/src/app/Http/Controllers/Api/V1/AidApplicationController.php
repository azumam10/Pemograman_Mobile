<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\AidApplicationResource;
use App\Models\AidApplication;
use App\Models\AidProgram;
use App\Models\ApplicationDocument;
use App\Services\AidApplicationService;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Support\Facades\Storage;

class AidApplicationController extends Controller
{
    public function index(Request $request): AnonymousResourceCollection
    {
        $applications = $request->user()->applications()
            ->with(['program', 'documents', 'histories'])
            ->latest('submitted_at')->get();

        return AidApplicationResource::collection($applications);
    }

    public function show(Request $request, AidApplication $application): AidApplicationResource
    {
        $this->authorizeOwner($request, $application);

        return new AidApplicationResource($application->load(['program', 'documents', 'histories']));
    }

    /**
     * multipart/form-data:
     *   data[<key>]=isian sesuai form_fields program
     *   documents[0], documents[1], ... = berkas sesuai urutan required_documents
     */
    public function store(Request $request, AidProgram $aidProgram, AidApplicationService $service): JsonResponse
    {
        abort_unless($aidProgram->is_active, 404);

        $validated = $request->validate(
            $service->dataRules($aidProgram) + $service->documentRules($aidProgram)
        );

        $application = $service->submit(
            $request->user(), $aidProgram, $validated['data'], $request->file('documents', []),
        );

        return response()->json([
            'message' => 'Pengajuan terkirim.',
            'application' => new AidApplicationResource($application->load(['program', 'documents', 'histories'])),
        ], 201);
    }

    /** FR-22: dokumen boleh sebagian saja, yang tidak dikirim tetap memakai berkas lama. */
    public function resubmit(Request $request, AidApplication $application, AidApplicationService $service): JsonResponse
    {
        $this->authorizeOwner($request, $application);
        $program = $application->program;

        $validated = $request->validate(
            $service->dataRules($program) + $service->documentRules($program, required: false)
        );

        $service->resubmit($application, $validated['data'], $request->file('documents', []));

        return response()->json([
            'message' => 'Perbaikan terkirim.',
            'application' => new AidApplicationResource($application->fresh(['program', 'documents', 'histories'])),
        ]);
    }

    /** NFR-03: dokumen hanya bisa dibuka pemiliknya (dan admin lewat panel). */
    public function document(Request $request, AidApplication $application, ApplicationDocument $document)
    {
        $this->authorizeOwner($request, $application);
        abort_unless($document->aid_application_id === $application->id, 404);

        return Storage::disk('local')->download($document->path, $document->original_name);
    }

    private function authorizeOwner(Request $request, AidApplication $application): void
    {
        abort_unless($application->user_id === $request->user()->id, 404);
    }
}
