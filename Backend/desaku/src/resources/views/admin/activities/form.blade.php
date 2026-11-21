@extends('admin.layout')
@section('title', $activity->exists ? 'Ubah Kegiatan' : 'Kegiatan Baru')
@section('content')
<a class="back" href="{{ $activity->exists ? route('admin.activities.show', $activity) : route('admin.activities.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Kembali</a>
<div class="page-head"><div><h1 class="page-title">{{ $activity->exists ? 'Ubah Kegiatan' : 'Kegiatan Baru' }}</h1>
  @unless($activity->exists)<p class="page-sub">Setelah disimpan, seluruh warga terverifikasi menerima notifikasi kegiatan baru.</p>@endunless</div></div>
<form class="card form-narrow" method="post" action="{{ $activity->exists ? route('admin.activities.update', $activity) : route('admin.activities.store') }}">@csrf
  @if($activity->exists)@method('PUT')@endif
  <label style="margin-top:0" for="title">Judul</label><input id="title" name="title" value="{{ old('title', $activity->title) }}" required maxlength="150">
  <label for="description">Deskripsi</label><textarea id="description" name="description" required>{{ old('description', $activity->description) }}</textarea>
  <div class="row">
    <div><label for="starts_at">Waktu mulai</label><input id="starts_at" type="datetime-local" name="starts_at" value="{{ old('starts_at', $activity->starts_at?->format('Y-m-d\TH:i')) }}" required></div>
    <div><label for="quota">Kuota peserta</label><input id="quota" type="number" name="quota" min="1" value="{{ old('quota', $activity->quota) }}" required></div>
    <div><label for="location">Lokasi</label><input id="location" name="location" value="{{ old('location', $activity->location) }}" required maxlength="150"></div>
    <div><label for="organizer">Penyelenggara</label><input id="organizer" name="organizer" value="{{ old('organizer', $activity->organizer) }}" required maxlength="150"></div>
  </div>
  <label for="category">Kategori</label><input id="category" name="category" list="cats" value="{{ old('category', $activity->category) }}" required maxlength="60">
  <datalist id="cats"><option>Kesehatan</option><option>Gotong Royong</option><option>Pertanian</option><option>Musyawarah</option><option>Pendidikan</option><option>Olahraga</option></datalist>
  <div class="form-actions"><button class="btn">Simpan</button><a class="btn sec" href="{{ route('admin.activities.index') }}">Batal</a></div>
</form>
@endsection
