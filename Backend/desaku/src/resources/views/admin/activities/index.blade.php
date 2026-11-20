@extends('admin.layout')
@section('title', 'Kegiatan')
@section('content')
<div class="bar"><h1 style="margin:0">Kegiatan</h1><span style="flex:1"></span><a class="btn" href="{{ route('admin.activities.create') }}">+ Kegiatan baru</a></div>
<div class="card"><table>
<tr><th>Kegiatan</th><th>Waktu</th><th>Lokasi</th><th>Peserta</th><th>Status</th><th></th></tr>
@forelse($activities as $a)
<tr><td><a href="{{ route('admin.activities.show', $a) }}">{{ $a->title }}</a><div class="mut">{{ $a->category }}</div></td>
<td>{{ $a->starts_at->format('d M Y H:i') }}</td><td>{{ $a->location }}</td>
<td>{{ $a->registered_count }} / {{ $a->quota }}</td>
<td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td>
<td><a href="{{ route('admin.activities.edit', $a) }}">Ubah</a></td></tr>
@empty <tr><td colspan="6" class="mut">Belum ada kegiatan.</td></tr> @endforelse
</table>{{ $activities->links() }}</div>
@endsection
