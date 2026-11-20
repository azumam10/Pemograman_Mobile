<?php

namespace App\Http\Controllers\Admin;

use App\Exceptions\BusinessRuleException;
use App\Http\Controllers\Controller;
use App\Models\ActivityLog;
use App\Models\AidProgram;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Validator;

class AidProgramController extends Controller
{
    private const EXAMPLE_FIELDS = [
        ['key' => 'pekerjaan', 'label' => 'Pekerjaan Kepala Keluarga', 'kind' => 'text', 'hint' => 'Contoh: Buruh tani'],
        ['key' => 'tanggungan', 'label' => 'Jumlah Tanggungan', 'kind' => 'number', 'hint' => 'Contoh: 4'],
        ['key' => 'kondisi', 'label' => 'Kondisi', 'kind' => 'choice', 'options' => ['Hamil', 'Menyusui']],
        ['key' => 'alasan', 'label' => 'Alasan Mengajukan', 'kind' => 'multiline'],
    ];

    public function index()
    {
        $programs = AidProgram::withCount('applications')->orderByDesc('period_start')->paginate(15);

        return view('admin.programs.index', compact('programs'));
    }

    public function create()
    {
        return view('admin.programs.form', [
            'program' => new AidProgram(['period_start' => today(), 'period_end' => today()->addDays(30), 'is_active' => true, 'icon' => 'volunteer_activism']),
            'fieldsJson' => json_encode(self::EXAMPLE_FIELDS, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES),
        ]);
    }

    public function store(Request $request)
    {
        $program = AidProgram::create($this->validated($request));
        ActivityLog::record($request->user(), 'program_created', "Membuat program bantuan {$program->name}", $program);

        return redirect()->route('admin.programs.index')->with('success', 'Program bantuan dibuat.');
    }

    public function edit(AidProgram $program)
    {
        return view('admin.programs.form', [
            'program' => $program,
            'fieldsJson' => json_encode($program->form_fields, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES),
        ]);
    }

    public function update(Request $request, AidProgram $program)
    {
        $program->update($this->validated($request));
        ActivityLog::record($request->user(), 'program_updated', "Mengubah program bantuan {$program->name}", $program);

        return redirect()->route('admin.programs.index')->with('success', 'Program diperbarui.');
    }

    public function destroy(Request $request, AidProgram $program)
    {
        if ($program->applications()->exists()) {
            throw new BusinessRuleException('Program sudah memiliki pengajuan. Nonaktifkan saja, jangan dihapus.');
        }
        ActivityLog::record($request->user(), 'program_deleted', "Menghapus program bantuan {$program->name}");
        $program->delete();

        return redirect()->route('admin.programs.index')->with('success', 'Program dihapus.');
    }

    private function validated(Request $request): array
    {
        $data = $request->validate([
            'name' => ['required', 'string', 'max:150'],
            'description' => ['required', 'string', 'max:3000'],
            'icon' => ['required', 'string', 'max:60'],
            'requirements' => ['required', 'string'],
            'required_documents' => ['required', 'string'],
            'form_fields' => ['required', 'string'],
            'period_start' => ['required', 'date'],
            'period_end' => ['required', 'date', 'after_or_equal:period_start'],
        ]);

        $lines = fn (string $text) => array_values(array_filter(array_map('trim', preg_split('/\R/', $text))));
        $fields = json_decode($data['form_fields'], true);

        $validator = Validator::make(['fields' => $fields], [
            'fields' => ['required', 'array', 'min:1'],
            'fields.*.key' => ['required', 'string', 'regex:/^[a-z][a-z0-9_]*$/'],
            'fields.*.label' => ['required', 'string', 'max:150'],
            'fields.*.kind' => ['required', 'in:text,number,multiline,choice'],
            'fields.*.options' => ['nullable', 'array'],
        ], [], ['fields' => 'Isian formulir', 'fields.*.key' => 'key', 'fields.*.label' => 'label', 'fields.*.kind' => 'kind']);
        $validator->after(function ($v) use ($fields) {
            $keys = array_column((array) $fields, 'key');
            if (count($keys) !== count(array_unique($keys))) {
                $v->errors()->add('form_fields', 'Nilai "key" pada isian formulir harus unik.');
            }
            foreach ((array) $fields as $f) {
                if (($f['kind'] ?? '') === 'choice' && empty($f['options'])) {
                    $v->errors()->add('form_fields', "Isian \"{$f['key']}\" bertipe choice wajib memiliki options.");
                }
            }
        });
        if ($fields === null || $validator->fails()) {
            $errors = $fields === null ? ['form_fields' => ['Isian formulir bukan JSON yang valid.']] : $validator->errors()->toArray();
            throw \Illuminate\Validation\ValidationException::withMessages(
                ['form_fields' => collect($errors)->flatten()->take(3)->all()]
            );
        }

        return [
            'name' => $data['name'],
            'description' => $data['description'],
            'icon' => $data['icon'],
            'requirements' => $lines($data['requirements']),
            'required_documents' => $lines($data['required_documents']),
            'form_fields' => array_values($fields),
            'period_start' => $data['period_start'],
            'period_end' => $data['period_end'],
            'is_active' => $request->boolean('is_active'),
        ];
    }
}
