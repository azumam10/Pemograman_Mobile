<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('aid_programs', function (Blueprint $table) {
            $table->id();
            $table->string('name');
            $table->text('description');
            $table->string('icon', 60)->default('volunteer_activism');
            $table->json('requirements');          // daftar syarat
            $table->json('form_fields');           // definisi formulir dinamis
            $table->json('required_documents');    // daftar dokumen wajib
            $table->date('period_start');
            $table->date('period_end');
            $table->boolean('is_active')->default(true);
            $table->timestamps();
        });

        Schema::create('aid_applications', function (Blueprint $table) {
            $table->id();
            $table->foreignId('user_id')->constrained()->cascadeOnDelete();
            $table->foreignId('aid_program_id')->constrained()->cascadeOnDelete();
            $table->json('data');
            $table->string('status', 20)->default('sent')->index();
            $table->text('status_reason')->nullable();
            $table->timestamp('submitted_at');
            $table->timestamps();
            $table->unique(['user_id', 'aid_program_id']); // AB: tidak ada pengajuan ganda
        });

        Schema::create('application_status_histories', function (Blueprint $table) {
            $table->id();
            $table->foreignId('aid_application_id')->constrained()->cascadeOnDelete();
            $table->string('status', 20);
            $table->text('reason')->nullable();
            $table->foreignId('changed_by')->nullable()->constrained('users')->nullOnDelete();
            $table->timestamp('created_at')->useCurrent();
        });

        Schema::create('application_documents', function (Blueprint $table) {
            $table->id();
            $table->foreignId('aid_application_id')->constrained()->cascadeOnDelete();
            $table->string('label');
            $table->string('original_name');
            $table->string('path');           // disk privat, tidak bisa diakses publik
            $table->string('mime', 100);
            $table->unsignedInteger('size');
            $table->timestamps();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('application_documents');
        Schema::dropIfExists('application_status_histories');
        Schema::dropIfExists('aid_applications');
        Schema::dropIfExists('aid_programs');
    }
};
