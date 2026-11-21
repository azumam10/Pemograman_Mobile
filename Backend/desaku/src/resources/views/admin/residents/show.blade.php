@extends('admin.layout')
@section('title', $resident->name)
@section('content')
<a class="back" href="{{ route('admin.residents.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Daftar warga</a>
<div class="page-head">
  <div class="title-row"><h1 class="page-title">{{ $resident->name }}</h1><span class="badge b-{{ $resident->verification_status->value }}">{{ $resident->verification_status->label() }}</span></div>
</div>
<div class="split">
  <div class="stack">
    <section class="card">
      <div class="card-head"><div class="card-title">Data pendaftar</div></div>
      <dl class="kv">
        <dt>NIK</dt><dd>{{ $resident->nik }}</dd>
        <dt>Nomor KK</dt><dd>{{ $resident->kk }}</dd>
        <dt>Nomor HP</dt><dd>0{{ $resident->phone }}</dd>
        <dt>Mendaftar</dt><dd>{{ $resident->created_at->translatedFormat('j F Y, H:i') }}</dd>
        @if($resident->reject_reason)<dt>Alasan penolakan</dt><dd>{{ $resident->reject_reason }}</dd>@endif
      </dl>
      <div class="flash" style="margin:18px 0 0;background:var(--info-bg);border-color:#CFE0F3;color:#235A96"><x-admin.icon name="info" /><div>Cocokkan NIK dan nomor KK dengan data kependudukan desa sebelum menyetujui.</div></div>
    </section>
    <section class="card flush">
      <div class="card-head"><div class="card-title">Pengajuan bantuan</div></div>
      <div class="table-wrap"><table>
        <thead><tr><th>Program</th><th>Status</th><th></th></tr></thead>
        <tbody>
        @forelse($resident->applications as $a)
          <tr><td>{{ $a->program->name }}</td><td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td><td class="right"><a class="btn sm sec" href="{{ route('admin.applications.show', $a) }}">Buka</a></td></tr>
        @empty
          <tr><td colspan="3" class="empty">Belum ada pengajuan.</td></tr>
        @endforelse
        </tbody>
      </table></div>
    </section>
  </div>
  <section class="card">
    <div class="card-head"><div class="card-title">Keputusan verifikasi</div></div>
    <div class="decision">
      <form method="post" action="{{ route('admin.residents.approve', $resident) }}">@csrf
        <button class="btn ok" @disabled($resident->verification_status === \App\Enums\VerificationStatus::Verified)><x-admin.icon name="check" class="icon icon-sm" /> Setujui akun</button>
      </form>
      <form method="post" action="{{ route('admin.residents.reject', $resident) }}" style="border-top:1px solid var(--border-soft);padding-top:14px">@csrf
        <label style="margin-top:0" for="reason">Alasan penolakan <span class="mut">(wajib, dibaca warga)</span></label>
        <input id="reason" name="reason" required maxlength="500" placeholder="Contoh: Nomor KK tidak sesuai data desa">
        <button class="btn danger" style="margin-top:12px"><x-admin.icon name="x" class="icon icon-sm" /> Tolak akun</button>
      </form>
    </div>
  </section>
</div>
@endsection
