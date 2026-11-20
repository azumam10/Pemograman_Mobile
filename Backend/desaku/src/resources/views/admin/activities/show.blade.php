@extends('admin.layout')
@section('title', $activity->title)
@section('content')
<p><a href="{{ route('admin.activities.index') }}">← Daftar kegiatan</a></p>
<h1>{{ $activity->title }} <span class="badge b-{{ $activity->status->value }}">{{ $activity->status->label() }}</span></h1>
<div class="card"><dl class="kv">
<dt>Waktu</dt><dd>{{ $activity->starts_at->format('d M Y H:i') }}</dd><dt>Lokasi</dt><dd>{{ $activity->location }}</dd>
<dt>Penyelenggara</dt><dd>{{ $activity->organizer }}</dd><dt>Kategori</dt><dd>{{ $activity->category }}</dd>
<dt>Peserta</dt><dd>{{ $activity->registered_count }} dari kuota {{ $activity->quota }}</dd>
<dt>Deskripsi</dt><dd>{!! nl2br(e($activity->description)) !!}</dd></dl>
<p><a class="btn sec" href="{{ route('admin.activities.edit', $activity) }}">Ubah</a>
@unless($activity->isCancelled())
<form class="inline" method="post" action="{{ route('admin.activities.cancel', $activity) }}" onsubmit="return confirm('Batalkan kegiatan ini? Semua peserta akan diberi tahu.')">@csrf<button class="btn danger">Batalkan kegiatan</button></form>
@endunless
@if($registrations->isEmpty() && $activity->registered_count === 0)
<form class="inline" method="post" action="{{ route('admin.activities.destroy', $activity) }}" onsubmit="return confirm('Hapus kegiatan?')">@csrf @method('DELETE')<button class="btn sec">Hapus</button></form>@endif</p></div>
<div class="card"><h2>Daftar peserta ({{ $registrations->count() }})</h2><table><tr><th>#</th><th>Nama</th><th>HP</th><th>Mendaftar</th></tr>
@forelse($registrations as $i => $r)<tr><td>{{ $i + 1 }}</td><td>{{ $r->user->name }}</td><td>0{{ $r->user->phone }}</td><td>{{ $r->registered_at->format('d M Y H:i') }}</td></tr>
@empty <tr><td colspan="4" class="mut">Belum ada peserta.</td></tr> @endforelse</table></div>
@endsection
