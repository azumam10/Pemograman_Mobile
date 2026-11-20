@extends('admin.layout')
@section('title', $resident->name)
@section('content')
<p><a href="{{ route('admin.residents.index') }}">← Daftar warga</a></p>
<h1>{{ $resident->name }} <span class="badge b-{{ $resident->verification_status->value }}">{{ $resident->verification_status->label() }}</span></h1>
<div class="card"><h2>Data pendaftar</h2>
<dl class="kv">
  <dt>NIK</dt><dd>{{ $resident->nik }}</dd>
  <dt>Nomor KK</dt><dd>{{ $resident->kk }}</dd>
  <dt>Nomor HP</dt><dd>0{{ $resident->phone }}</dd>
  <dt>Mendaftar</dt><dd>{{ $resident->created_at->format('d M Y H:i') }}</dd>
  @if($resident->reject_reason)<dt>Alasan penolakan</dt><dd>{{ $resident->reject_reason }}</dd>@endif
</dl>
<p class="mut">Cocokkan NIK dan nomor KK dengan data kependudukan desa sebelum menyetujui.</p></div>

<div class="card"><h2>Keputusan verifikasi</h2>
<div class="row">
  <form method="post" action="{{ route('admin.residents.approve', $resident) }}">@csrf
    <button class="btn" @disabled($resident->verification_status === \App\Enums\VerificationStatus::Verified)>Setujui akun</button></form>
  <form method="post" action="{{ route('admin.residents.reject', $resident) }}">@csrf
    <label style="margin-top:0">Alasan penolakan (wajib)</label>
    <input name="reason" required maxlength="500" placeholder="Contoh: Nomor KK tidak sesuai data desa">
    <p><button class="btn danger">Tolak akun</button></p></form>
</div></div>

<div class="card"><h2>Pengajuan bantuan</h2><table><tr><th>Program</th><th>Status</th><th></th></tr>
@forelse($resident->applications as $a)
<tr><td>{{ $a->program->name }}</td><td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td><td><a href="{{ route('admin.applications.show', $a) }}">Buka</a></td></tr>
@empty <tr><td colspan="3" class="mut">Belum ada.</td></tr> @endforelse</table></div>
@endsection
