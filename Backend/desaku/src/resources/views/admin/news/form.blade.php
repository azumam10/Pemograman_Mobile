@extends('admin.layout')
@section('title', $item->exists ? 'Ubah Berita' : 'Tulis Berita')
@section('content')
<a class="back" href="{{ route('admin.news.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Daftar berita</a>
<div class="page-head"><div><h1 class="page-title">{{ $item->exists ? 'Ubah' : 'Tulis' }} Berita / Pengumuman</h1>
  @unless($item->exists)<p class="page-sub">Pengumuman otomatis dikirim sebagai notifikasi ke seluruh warga terverifikasi.</p>@endunless</div></div>
<form class="card form-narrow" method="post" enctype="multipart/form-data" action="{{ $item->exists ? route('admin.news.update', $item) : route('admin.news.store') }}">@csrf
  @if($item->exists)@method('PUT')@endif
  <label style="margin-top:0" for="title">Judul</label><input id="title" name="title" value="{{ old('title', $item->title) }}" required maxlength="200">
  <div class="row">
    <div><label for="category">Kategori</label><select id="category" name="category">@foreach(\App\Enums\NewsCategory::cases() as $c)<option value="{{ $c->value }}" @selected(old('category', $item->category?->value) === $c->value)>{{ $c->label() }}</option>@endforeach</select></div>
    <div><label for="published_at">Waktu terbit</label><input id="published_at" type="datetime-local" name="published_at" value="{{ old('published_at', ($item->published_at ?? now())->format('Y-m-d\TH:i')) }}" required></div>
  </div>
  <label for="body">Isi <span class="mut">(pisahkan paragraf dengan baris kosong)</span></label><textarea id="body" name="body" style="min-height:240px" required>{{ old('body', $item->body) }}</textarea>
  <label for="image">Gambar <span class="mut">(opsional, JPG/PNG maks 5 MB, tampil di aplikasi warga)</span></label>
  <input id="image" type="file" name="image" accept="image/png,image/jpeg">
  @if($item->imageUrl())<img class="preview" src="{{ $item->imageUrl() }}" alt="Gambar saat ini"><p class="hint">Gambar saat ini. Pilih berkas baru untuk menggantinya.</p>@endif
  <div class="form-actions"><button class="btn">Simpan</button><a class="btn sec" href="{{ route('admin.news.index') }}">Batal</a></div>
</form>
@endsection
