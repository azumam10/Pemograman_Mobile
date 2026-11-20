@extends('admin.layout')
@section('title', 'Program Bantuan')
@section('content')
<div class="bar"><h1 style="margin:0">Program Bantuan</h1><span style="flex:1"></span><a class="btn" href="{{ route('admin.programs.create') }}">+ Program baru</a></div>
<div class="card"><table><tr><th>Program</th><th>Periode</th><th>Pengajuan</th><th>Status</th><th></th></tr>
@forelse($programs as $p)
<tr><td>{{ $p->name }}</td><td>{{ $p->period_start->format('d M Y') }} – {{ $p->period_end->format('d M Y') }}</td><td>{{ $p->applications_count }}</td>
<td>@if(! $p->is_active)<span class="badge">Nonaktif</span>@elseif($p->isOpen())<span class="badge b-approved">Dibuka</span>@elseif($p->notStarted())<span class="badge b-sent">Belum mulai</span>@else<span class="badge b-rejected">Ditutup</span>@endif</td>
<td><a href="{{ route('admin.programs.edit', $p) }}">Ubah</a>
@if($p->applications_count === 0)<form class="inline" method="post" action="{{ route('admin.programs.destroy', $p) }}" onsubmit="return confirm('Hapus program?')">@csrf @method('DELETE')<button class="btn sm sec">Hapus</button></form>@endif</td></tr>
@empty <tr><td colspan="5" class="mut">Belum ada program.</td></tr> @endforelse</table>{{ $programs->links() }}</div>
@endsection
