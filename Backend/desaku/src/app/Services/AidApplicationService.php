<?php

namespace App\Services;

use App\Enums\ApplicationStatus;
use App\Enums\NotifType;
use App\Exceptions\BusinessRuleException;
use App\Models\ActivityLog;
use App\Models\AidApplication;
use App\Models\AidProgram;
use App\Models\ApplicationStatusHistory;
use App\Models\User;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;

class AidApplicationService
{
    public function __construct(private NotificationService $notifications) {}

    /** Aturan validasi isian dinamis sesuai definisi form program. */
    public function dataRules(AidProgram $program): array
    {
        $rules = ['data' => ['required', 'array']];
        foreach ($program->form_fields as $field) {
            $key = 'data.'.$field['key'];
            $rules[$key] = match ($field['kind'] ?? 'text') {
                'number' => ['required', 'numeric'],
                'choice' => ['required', Rule::in($field['options'] ?? [])],
                'multiline' => ['required', 'string', 'max:2000'],
                default => ['required', 'string', 'max:255'],
            };
        }

        return $rules;
    }

    /** Dokumen dikirim berurutan sesuai required_documents: documents[0], documents[1], ... */
    public function documentRules(AidProgram $program, bool $required = true): array
    {
        $rules = ['documents' => ['array']];
        foreach ($program->required_documents as $i => $label) {
            $rules["documents.$i"] = [$required ? 'required' : 'nullable', 'file', 'mimes:jpg,jpeg,png,pdf', 'max:10240'];
        }

        return $rules;
    }

    /** Hanya isian yang didefinisikan program yang disimpan. */
    private function cleanData(AidProgram $program, array $data): array
    {
        $clean = [];
        foreach ($program->form_fields as $field) {
            $clean[$field['key']] = (string) ($data[$field['key']] ?? '');
        }

        return $clean;
    }

    /** FR-18..FR-20. */
    public function submit(User $user, AidProgram $program, array $data, array $files): AidApplication
    {
        if (! $program->isOpen()) {
            throw new BusinessRuleException('Periode pendaftaran program ini sudah ditutup.');
        }
        if (AidApplication::where('user_id', $user->id)->where('aid_program_id', $program->id)->exists()) {
            throw new BusinessRuleException('Anda sudah mengajukan program ini pada periode yang sama. Pengajuan ganda tidak diperbolehkan.');
        }

        $application = DB::transaction(function () use ($user, $program, $data, $files) {
            $application = AidApplication::create([
                'user_id' => $user->id,
                'aid_program_id' => $program->id,
                'data' => $this->cleanData($program, $data),
                'status' => ApplicationStatus::Sent,
                'submitted_at' => now(),
            ]);
            $this->storeDocuments($application, $program, $files);
            $this->addHistory($application, ApplicationStatus::Sent);

            return $application;
        });

        $this->notifications->notify($user, NotifType::Aid, 'Pengajuan terkirim',
            "Pengajuan \"{$program->name}\" berstatus Dikirim.", (string) $application->id);

        return $application;
    }

    /** FR-22: perbaikan hanya untuk status Perlu Perbaikan. */
    public function resubmit(AidApplication $application, array $data, array $files): AidApplication
    {
        if ($application->status !== ApplicationStatus::NeedsFix) {
            throw new BusinessRuleException('Pengajuan ini tidak dapat diperbaiki.');
        }
        $program = $application->program;

        DB::transaction(function () use ($application, $program, $data, $files) {
            $application->update([
                'data' => $this->cleanData($program, $data),
                'status' => ApplicationStatus::Sent,
                'status_reason' => null,
            ]);
            $this->storeDocuments($application, $program, $files);
            $this->addHistory($application, ApplicationStatus::Sent, 'Warga mengirim ulang perbaikan.');
        });

        $this->notifications->notify($application->user, NotifType::Aid, 'Perbaikan terkirim',
            "Pengajuan \"{$program->name}\" dikirim ulang.", (string) $application->id);

        return $application;
    }

    /** FR-24, FR-25, FR-30. */
    public function changeStatus(AidApplication $application, ApplicationStatus $status, ?string $reason, User $admin): void
    {
        if ($application->status->isFinal()) {
            throw new BusinessRuleException('Pengajuan yang sudah Disetujui atau Ditolak tidak dapat diubah lagi.');
        }
        if (! in_array($status, ApplicationStatus::adminChoices(), true)) {
            throw new BusinessRuleException('Status tidak valid.');
        }
        if ($status->requiresReason() && blank($reason)) {
            throw new BusinessRuleException('Alasan wajib diisi untuk status '.$status->label().'.');
        }

        $reason = blank($reason) ? null : trim($reason);
        $program = $application->program;

        DB::transaction(function () use ($application, $status, $reason, $admin) {
            $application->update(['status' => $status, 'status_reason' => $reason]);
            $this->addHistory($application, $status, $reason, $admin);
            ActivityLog::record($admin, 'application_status',
                "Mengubah status pengajuan #{$application->id} menjadi {$status->label()}", $application);
        });

        $this->notifications->notify($application->user, NotifType::Aid, 'Status pengajuan berubah',
            "\"{$program->name}\" kini berstatus {$status->label()}.", (string) $application->id);
    }

    private function addHistory(AidApplication $application, ApplicationStatus $status, ?string $reason = null, ?User $by = null): void
    {
        ApplicationStatusHistory::create([
            'aid_application_id' => $application->id,
            'status' => $status,
            'reason' => $reason,
            'changed_by' => $by?->id,
            'created_at' => now(),
        ]);
    }

    /** Berkas disimpan di disk privat (NFR-03), tidak bisa dibuka lewat URL publik. */
    private function storeDocuments(AidApplication $application, AidProgram $program, array $files): void
    {
        foreach ($program->required_documents as $i => $label) {
            $file = $files[$i] ?? null;
            if (! $file instanceof UploadedFile) {
                continue;
            }

            // ganti dokumen lama dengan label yang sama (saat perbaikan)
            foreach ($application->documents()->where('label', $label)->get() as $old) {
                Storage::disk('local')->delete($old->path);
                $old->delete();
            }

            $application->documents()->create([
                'label' => $label,
                'original_name' => $file->getClientOriginalName(),
                'path' => $file->store("documents/{$application->id}", 'local'),
                'mime' => $file->getClientMimeType(),
                'size' => $file->getSize(),
            ]);
        }
    }
}
