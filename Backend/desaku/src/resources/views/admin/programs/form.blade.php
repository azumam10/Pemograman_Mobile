@extends('admin.layout')
@section('title', $program->exists ? 'Ubah Program' : 'Program Baru')
@section('content')
<a class="back" href="{{ route('admin.programs.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Daftar program</a>
<div class="page-head"><div><h1 class="page-title">{{ $program->exists ? 'Ubah' : 'Buat' }} Program Bantuan</h1></div></div>
<div class="card form-narrow">
<form method="post" action="{{ $program->exists ? route('admin.programs.update', $program) : route('admin.programs.store') }}">@csrf
@if($program->exists)@method('PUT')@endif
<label>Nama program</label><input name="name" value="{{ old('name', $program->name) }}" required maxlength="150">
<label>Deskripsi</label><textarea name="description" required>{{ old('description', $program->description) }}</textarea>
<div class="row">
  <div><label>Periode mulai</label><input type="date" name="period_start" value="{{ old('period_start', $program->period_start?->toDateString()) }}" required></div>
  <div><label>Periode selesai</label><input type="date" name="period_end" value="{{ old('period_end', $program->period_end?->toDateString()) }}" required></div>
</div>
<label>Ikon aplikasi (nama ikon Material)</label><input name="icon" value="{{ old('icon', $program->icon) }}" required maxlength="60">
<div class="row">
  <div><label>Persyaratan (satu per baris)</label><textarea name="requirements" required>{{ old('requirements', implode("\n", $program->requirements ?? [])) }}</textarea></div>
  <div><label>Dokumen wajib (satu per baris)</label><textarea name="required_documents" required>{{ old('required_documents', implode("\n", $program->required_documents ?? [])) }}</textarea></div>
</div>
<label>Isian formulir (JSON)</label>
<textarea class="code" name="form_fields" required>{{ old('form_fields', $fieldsJson) }}</textarea>
<p class="mut">Tiap isian: <code>key</code> (huruf kecil/angka/_ , unik), <code>label</code>, <code>kind</code> (text, number, multiline, choice), opsional <code>hint</code>; untuk <code>choice</code> wajib <code>options</code>.</p>
<label style="display:flex;gap:8px;align-items:center"><input type="checkbox" name="is_active" value="1" style="width:auto" @checked(old('is_active', $program->is_active))> Program aktif (tampil di aplikasi)</label>
<div class="form-actions"><button class="btn">Simpan</button><a class="btn sec" href="{{ route('admin.programs.index') }}">Batal</a></div>
</form></div>
@endsection
