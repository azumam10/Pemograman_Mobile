@extends('admin.layout')
@section('title', 'Program Bantuan')
@section('content')
<div class="page-head">
  <div><h1 class="page-title">Program Bantuan</h1><p class="page-sub">Atur program, persyaratan, formulir, dan periode pendaftaran.</p></div>
  <div class="page-actions"><a class="btn" href="{{ route('admin.programs.create') }}"><x-admin.icon name="plus" class="icon icon-sm" /> Program baru</a></div>
</div>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Program</th><th>Periode</th><th class="num">Pengajuan</th><th>Status</th><th></th></tr></thead>
    <tbody>
    @forelse($programs as $p)
      <tr>
        <td><b>{{ $p->name }}</b></td>
        <td class="nowrap">{{ $p->period_start->translatedFormat('j M Y') }} – {{ $p->period_end->translatedFormat('j M Y') }}</td>
        <td class="num">{{ $p->applications_count }}</td>
        <td>@if(! $p->is_active)<span class="badge">Nonaktif</span>@elseif($p->isOpen())<span class="badge b-approved">Dibuka</span>@elseif($p->notStarted())<span class="badge b-sent">Belum mulai</span>@else<span class="badge b-rejected">Ditutup</span>@endif</td>
        <td class="right nowrap"><a class="btn sm sec" href="{{ route('admin.programs.edit', $p) }}">Ubah</a>
          @if($p->applications_count === 0)<form class="inline" method="post" action="{{ route('admin.programs.destroy', $p) }}" onsubmit="return confirm('Hapus program?')">@csrf @method('DELETE')<button class="btn sm sec" aria-label="Hapus"><x-admin.icon name="trash" class="icon icon-sm" /></button></form>@endif</td>
      </tr>
    @empty
      <tr><td colspan="5" class="empty"><x-admin.icon name="heart" /><div>Belum ada program.</div></td></tr>
    @endforelse
    </tbody>
  </table></div>
  {{ $programs->links() }}
</div>
@endsection
