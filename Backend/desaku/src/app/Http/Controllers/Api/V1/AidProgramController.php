<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\AidProgramResource;
use App\Models\AidProgram;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class AidProgramController extends Controller
{
    public function index(Request $request): AnonymousResourceCollection
    {
        $programs = $this->withMine($request)->where('is_active', true)->orderBy('period_start')->get();

        return AidProgramResource::collection($programs);
    }

    public function show(Request $request, AidProgram $aidProgram): AidProgramResource
    {
        abort_unless($aidProgram->is_active, 404);

        return new AidProgramResource($this->withMine($request)->findOrFail($aidProgram->id));
    }

    /** Sertakan id pengajuan milik saya (jika ada) agar layar tahu harus ke form atau ke detail. */
    private function withMine(Request $request)
    {
        $userId = $request->user()->id;

        return AidProgram::addSelect(['my_application_id' => \App\Models\AidApplication::select('id')
            ->whereColumn('aid_program_id', 'aid_programs.id')->where('user_id', $userId)->limit(1)])
            ->withCasts(['my_application_id' => 'integer']);
    }
}
