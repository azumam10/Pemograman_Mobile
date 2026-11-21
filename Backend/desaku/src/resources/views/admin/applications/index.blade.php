@extends('admin.layout')
@section('title', 'Pengajuan')
@section('content')
<div class="page-head">
  <div><h1 class="page-title">Pengajuan Bantuan</h1><p class="page-sub">Periksa dokumen, ubah status, dan beri tahu warga.</p></div>
</div>
<form class="toolbar" method="get">
  <div class="search"><x-admin.icon name="search" class="icon icon-sm" /><input type="search" name="q" value="{{ $q }}" placeholder="Cari nama warga" aria-label="Cari nama warga"></div>
  <select name="status" aria-label="Status" onchange="this.form.submit()"><option value="">Semua status</option>@foreach(\App\Enums\ApplicationStatus::cases() as $s)<option value="{{ $s->value }}" @selected($status === $s->value)>{{ $s->label() }}</option>@endforeach</select>
  <select name="program" aria-label="Program" onchange="this.form.submit()"><option value="">Semua program</option>@foreach($programs as $p)<option value="{{ $p->id }}" @selected((string) $programId === (string) $p->id)>{{ $p->name }}</option>@endforeach</select>
  <button class="btn">Saring</button>
  @if($q || $status || $programId)<a class="btn sec" href="{{ route('admin.applications.index') }}">Atur ulang</a>@endif
</form>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Pemohon</th><th>Program</th><th>Status</th><th>Diajukan</th><th></th></tr></thead>
    <tbody>
    @forelse($applications as $a)
      <tr>
        <td><div class="who"><span class="avatar sm">{{ mb_strtoupper(mb_substr($a->user->name, 0, 1)) }}</span><b>{{ $a->user->name }}</b></div></td>
        <td>{{ $a->program->name }}</td>
        <td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td>
        <td class="nowrap">{{ $a->submitted_at->translatedFormat('j M Y') }}<span class="sub">{{ $a->submitted_at->diffForHumans() }}</span></td>
        <td class="right"><a class="btn sm sec" href="{{ route('admin.applications.show', $a) }}">{{ $a->status->isFinal() ? 'Lihat' : 'Periksa' }}</a></td>
      </tr>
    @empty
      <tr><td colspan="5" class="empty"><x-admin.icon name="inbox" /><div>Tidak ada pengajuan yang cocok.</div></td></tr>
    @endforelse
    </tbody>
  </table></div>
  {{ $applications->links() }}
</div>
@endsection
