@extends('admin.layout')
@section('title', $activity->title)
@section('content')
<a class="back" href="{{ route('admin.activities.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Daftar kegiatan</a>
<div class="page-head">
  <div class="title-row"><h1 class="page-title">{{ $activity->title }}</h1><span class="badge b-{{ $activity->status->value }}">{{ $activity->status->label() }}</span></div>
  <div class="page-actions">
    <a class="btn sec" href="{{ route('admin.activities.edit', $activity) }}"><x-admin.icon name="edit" class="icon icon-sm" /> Ubah</a>
    @unless($activity->isCancelled())
      <form class="inline" method="post" action="{{ route('admin.activities.cancel', $activity) }}" onsubmit="return confirm('Batalkan kegiatan ini? Semua peserta akan diberi tahu.')">@csrf<button class="btn danger">Batalkan kegiatan</button></form>
    @endunless
    @if($registrations->isEmpty() && $activity->registered_count === 0)
      <form class="inline" method="post" action="{{ route('admin.activities.destroy', $activity) }}" onsubmit="return confirm('Hapus kegiatan?')">@csrf @method('DELETE')<button class="btn sec"><x-admin.icon name="trash" class="icon icon-sm" /> Hapus</button></form>
    @endif
  </div>
</div>
<div class="split">
  <section class="card flush">
    <div class="card-head"><div class="card-title">Daftar peserta</div><span class="mut">{{ $registrations->count() }} orang</span></div>
    <div class="table-wrap"><table>
      <thead><tr><th>#</th><th>Nama</th><th>HP</th><th>Mendaftar</th></tr></thead>
      <tbody>
      @forelse($registrations as $i => $r)
        <tr><td class="subtle">{{ $i + 1 }}</td><td><b>{{ $r->user->name }}</b></td><td>0{{ $r->user->phone }}</td><td class="nowrap">{{ $r->registered_at->translatedFormat('j M Y, H:i') }}</td></tr>
      @empty
        <tr><td colspan="4" class="empty"><x-admin.icon name="users" /><div>Belum ada peserta.</div></td></tr>
      @endforelse
      </tbody>
    </table></div>
  </section>
  <section class="card">
    <div class="card-head"><div class="card-title">Rincian kegiatan</div></div>
    <dl class="kv" style="grid-template-columns:120px 1fr">
      <dt>Waktu</dt><dd>{{ $activity->starts_at->translatedFormat('l, j F Y · H:i') }}</dd>
      <dt>Lokasi</dt><dd>{{ $activity->location }}</dd>
      <dt>Penyelenggara</dt><dd>{{ $activity->organizer }}</dd>
      <dt>Kategori</dt><dd>{{ $activity->category }}</dd>
      <dt>Peserta</dt><dd><b>{{ $activity->registered_count }}</b> dari kuota {{ $activity->quota }}</dd>
      <dt>Deskripsi</dt><dd>{!! nl2br(e($activity->description)) !!}</dd>
    </dl>
  </section>
</div>
@endsection
