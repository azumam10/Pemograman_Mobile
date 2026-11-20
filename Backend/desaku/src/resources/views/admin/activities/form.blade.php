@extends('admin.layout')
@section('title', $activity->exists ? 'Ubah Kegiatan' : 'Kegiatan Baru')
@section('content')
<h1>{{ $activity->exists ? 'Ubah Kegiatan' : 'Kegiatan Baru' }}</h1>
<div class="card">
<form method="post" action="{{ $activity->exists ? route('admin.activities.update', $activity) : route('admin.activities.store') }}">@csrf
@if($activity->exists)@method('PUT')@endif
<label>Judul</label><input name="title" value="{{ old('title', $activity->title) }}" required maxlength="150">
<label>Deskripsi</label><textarea name="description" required>{{ old('description', $activity->description) }}</textarea>
<div class="row">
  <div><label>Waktu mulai</label><input type="datetime-local" name="starts_at" value="{{ old('starts_at', $activity->starts_at?->format('Y-m-d\TH:i')) }}" required></div>
  <div><label>Kuota</label><input type="number" name="quota" min="1" value="{{ old('quota', $activity->quota) }}" required></div>
  <div><label>Lokasi</label><input name="location" value="{{ old('location', $activity->location) }}" required maxlength="150"></div>
  <div><label>Penyelenggara</label><input name="organizer" value="{{ old('organizer', $activity->organizer) }}" required maxlength="150"></div>
</div>
<label>Kategori</label><input name="category" list="cats" value="{{ old('category', $activity->category) }}" required maxlength="60">
<datalist id="cats"><option>Kesehatan</option><option>Gotong Royong</option><option>Pertanian</option><option>Musyawarah</option><option>Pendidikan</option><option>Olahraga</option></datalist>
@unless($activity->exists)<p class="mut">Setelah disimpan, seluruh warga terverifikasi menerima notifikasi kegiatan baru.</p>@endunless
<p><button class="btn">Simpan</button> <a class="btn sec" href="{{ route('admin.activities.index') }}">Batal</a></p>
</form></div>
@endsection
