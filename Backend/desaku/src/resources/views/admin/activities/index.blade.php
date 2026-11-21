@extends('admin.layout')
@section('title', 'Kegiatan')
@section('content')
<div class="page-head">
  <div><h1 class="page-title">Kegiatan</h1><p class="page-sub">Kegiatan desa yang tampil di aplikasi warga.</p></div>
  <div class="page-actions"><a class="btn" href="{{ route('admin.activities.create') }}"><x-admin.icon name="plus" class="icon icon-sm" /> Kegiatan baru</a></div>
</div>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Kegiatan</th><th>Waktu</th><th>Peserta</th><th>Status</th><th></th></tr></thead>
    <tbody>
    @forelse($activities as $a)
      @php $pct = $a->quota > 0 ? min(100, round($a->registered_count / $a->quota * 100)) : 0; @endphp
      <tr>
        <td><a href="{{ route('admin.activities.show', $a) }}"><b>{{ $a->title }}</b></a><span class="sub">{{ $a->category }} · {{ $a->location }}</span></td>
        <td class="nowrap">{{ $a->starts_at->translatedFormat('j M Y') }}<span class="sub">{{ $a->starts_at->format('H:i') }}{{ $a->starts_at->isPast() ? ' · sudah lewat' : '' }}</span></td>
        <td><b>{{ $a->registered_count }}</b> <span class="mut">/ {{ $a->quota }}</span><div class="mini-meter {{ $pct >= 100 ? 'full' : '' }}"><span style="width: {{ $pct }}%"></span></div></td>
        <td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td>
        <td class="right"><a class="btn sm sec" href="{{ route('admin.activities.edit', $a) }}">Ubah</a></td>
      </tr>
    @empty
      <tr><td colspan="5" class="empty"><x-admin.icon name="calendar" /><div>Belum ada kegiatan.</div></td></tr>
    @endforelse
    </tbody>
  </table></div>
  {{ $activities->links() }}
</div>
@endsection
