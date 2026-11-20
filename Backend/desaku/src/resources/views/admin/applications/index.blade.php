@extends('admin.layout')
@section('title', 'Pengajuan')
@section('content')
<h1>Pengajuan Bantuan</h1>
<form class="bar" method="get">
  <input name="q" value="{{ $q }}" placeholder="Cari nama warga">
  <select name="status"><option value="">Semua status</option>@foreach(\App\Enums\ApplicationStatus::cases() as $s)<option value="{{ $s->value }}" @selected($status === $s->value)>{{ $s->label() }}</option>@endforeach</select>
  <select name="program"><option value="">Semua program</option>@foreach($programs as $p)<option value="{{ $p->id }}" @selected((string) $programId === (string) $p->id)>{{ $p->name }}</option>@endforeach</select>
  <button class="btn">Saring</button>
</form>
<div class="card"><table><tr><th>Warga</th><th>Program</th><th>Status</th><th>Diajukan</th><th></th></tr>
@forelse($applications as $a)
<tr><td>{{ $a->user->name }}</td><td>{{ $a->program->name }}</td><td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td>
<td>{{ $a->submitted_at->format('d M Y H:i') }}</td><td><a href="{{ route('admin.applications.show', $a) }}">Periksa</a></td></tr>
@empty <tr><td colspan="5" class="mut">Tidak ada pengajuan.</td></tr> @endforelse</table>{{ $applications->links() }}</div>
@endsection
