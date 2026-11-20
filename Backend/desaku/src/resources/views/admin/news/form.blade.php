@extends('admin.layout')
@section('title', $item->exists ? 'Ubah Berita' : 'Tulis Berita')
@section('content')
<h1>{{ $item->exists ? 'Ubah' : 'Tulis' }} Berita / Pengumuman</h1>
<div class="card">
<form method="post" enctype="multipart/form-data" action="{{ $item->exists ? route('admin.news.update', $item) : route('admin.news.store') }}">@csrf
@if($item->exists)@method('PUT')@endif
<label>Judul</label><input name="title" value="{{ old('title', $item->title) }}" required maxlength="200">
<div class="row">
  <div><label>Kategori</label><select name="category">@foreach(\App\Enums\NewsCategory::cases() as $c)<option value="{{ $c->value }}" @selected(old('category', $item->category?->value) === $c->value)>{{ $c->label() }}</option>@endforeach</select></div>
  <div><label>Waktu terbit</label><input type="datetime-local" name="published_at" value="{{ old('published_at', ($item->published_at ?? now())->format('Y-m-d\TH:i')) }}" required></div>
</div>
<label>Isi (pisahkan paragraf dengan baris kosong)</label><textarea name="body" style="min-height:220px" required>{{ old('body', $item->body) }}</textarea>
<label>Gambar (opsional, JPG/PNG maks 5 MB)</label><input type="file" name="image" accept="image/png,image/jpeg">
@if($item->image_path)<p class="mut">Gambar saat ini: {{ basename($item->image_path) }}</p>@endif
@unless($item->exists)<p class="mut">Pengumuman otomatis dikirim sebagai notifikasi ke seluruh warga terverifikasi.</p>@endunless
<p><button class="btn">Simpan</button> <a class="btn sec" href="{{ route('admin.news.index') }}">Batal</a></p>
</form></div>
@endsection
