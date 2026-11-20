@extends('admin.layout')
@section('title', 'Warga')
@section('content')
<h1>Warga</h1>
<form class="bar" method="get">
  <input name="q" value="{{ $q }}" placeholder="Cari nama / HP / NIK lengkap">
  <select name="status"><option value="">Semua status</option>
    @foreach(\App\Enums\VerificationStatus::cases() as $s)<option value="{{ $s->value }}" @selected($status === $s->value)>{{ $s->label() }}</option>@endforeach
  </select>
  <button class="btn">Cari</button>
</form>
<div class="card"><table>
<tr><th>Nama</th><th>HP</th><th>NIK</th><th>Status</th><th>Daftar</th><th></th></tr>
@forelse($residents as $r)
<tr><td>{{ $r->name }}</td><td>0{{ $r->phone }}</td><td>{{ \App\Models\User::mask($r->nik) }}</td>
<td><span class="badge b-{{ $r->verification_status->value }}">{{ $r->verification_status->label() }}</span></td>
<td>{{ $r->created_at->format('d M Y') }}</td><td><a href="{{ route('admin.residents.show', $r) }}">Detail</a></td></tr>
@empty <tr><td colspan="6" class="mut">Tidak ada data.</td></tr> @endforelse
</table>{{ $residents->links() }}</div>
@endsection
