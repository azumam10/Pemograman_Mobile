<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('users', function (Blueprint $table) {
            $table->id();
            $table->string('name');
            $table->string('email')->nullable()->unique();         // hanya admin
            $table->string('phone', 20)->nullable()->unique();     // tanpa awalan 0/62
            $table->text('nik')->nullable();                       // terenkripsi (NFR-03)
            $table->char('nik_hash', 64)->nullable()->unique();    // HMAC: untuk cari & unik (FR-02)
            $table->text('kk')->nullable();                        // terenkripsi
            $table->string('password');
            $table->string('role', 20)->default('resident')->index();
            $table->string('verification_status', 20)->default('pending')->index();
            $table->text('reject_reason')->nullable();
            $table->string('photo_path')->nullable();
            $table->timestamp('verified_at')->nullable();
            $table->unsignedBigInteger('verified_by')->nullable();
            $table->rememberToken();
            $table->timestamps();
        });

        Schema::create('sessions', function (Blueprint $table) {
            $table->string('id')->primary();
            $table->foreignId('user_id')->nullable()->index();
            $table->string('ip_address', 45)->nullable();
            $table->text('user_agent')->nullable();
            $table->longText('payload');
            $table->integer('last_activity')->index();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('users');
        Schema::dropIfExists('sessions');
    }
};
