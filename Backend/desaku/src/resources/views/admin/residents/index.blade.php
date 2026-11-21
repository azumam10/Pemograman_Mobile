@extends('admin.layout')
@section('title', 'Warga')
@section('content')
<div class="page-head">
  <div><h1 class="page-title">Warga</h1><p class="page-sub">Daftar akun warga dan status verifikasinya.</p></div>
</div>
<form class="toolbar" method="get">
  <div class="search"><x-admin.icon name="search" class="icon icon-sm" /><input type="search" name="q" value="{{ $q }}" placeholder="Cari nama, nomor HP, atau NIK lengkap" aria-label="Cari warga"></div>
  <select name="status" aria-label="Status verifikasi" onchange="this.form.submit()">
    <option value="">Semua status</option>
    @foreach(\App\Enums\VerificationStatus::cases() as $s)<option value="{{ $s->value }}" @selected($status === $s->value)>{{ $s->label() }}</option>@endforeach
  </select>
  <button class="btn">Cari</button>
  @if($q || $status)<a class="btn sec" href="{{ route('admin.residents.index') }}">Atur ulang</a>@endif
</form>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Warga</th><th>NIK</th><th>Status</th><th>Mendaftar</th><th></th></tr></thead>
    <tbody>
    @forelse($residents as $r)
      <tr>
        <td><div class="who"><span class="avatar sm">{{ mb_strtoupper(mb_substr($r->name, 0, 1)) }}</span><div><b>{{ $r->name }}</b><span class="sub">0{{ $r->phone }}</span></div></div></td>
        <td class="nowrap">{{ \App\Models\User::mask($r->nik) }}</td>
        <td><span class="badge b-{{ $r->verification_status->value }}">{{ $r->verification_status->label() }}</span></td>
        <td class="nowrap">{{ $r->created_at->translatedFormat('j M Y') }}</td>
        <td class="right"><a class="btn sm sec" href="{{ route('admin.residents.show', $r) }}">{{ $r->verification_status === \App\Enums\VerificationStatus::Pending ? 'Periksa' : 'Detail' }}</a></td>
      </tr>
    @empty
      <tr><td colspan="5" class="empty"><x-admin.icon name="users" /><div>Tidak ada warga yang cocok.</div></td></tr>
    @endforelse
    </tbody>
  </table></div>
  {{ $residents->links() }}
</div>
@endsection
