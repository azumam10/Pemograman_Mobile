@extends('admin.layout')
@section('title', 'Pengajuan #'.$application->id)
@section('content')
<a class="back" href="{{ route('admin.applications.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Daftar pengajuan</a>
<div class="page-head">
  <div>
    <div class="title-row"><h1 class="page-title">{{ $application->program->name }}</h1><span class="badge b-{{ $application->status->value }}">{{ $application->status->label() }}</span></div>
    <p class="page-sub">Diajukan {{ $application->submitted_at->translatedFormat('j F Y, H:i') }} oleh <a href="{{ route('admin.residents.show', $application->user) }}">{{ $application->user->name }}</a></p>
  </div>
</div>
<div class="split">
  <div class="stack">
    <section class="card">
      <div class="card-head"><div class="card-title">Pemohon</div></div>
      <dl class="kv"><dt>Nama</dt><dd>{{ $application->user->name }}</dd><dt>NIK</dt><dd>{{ $application->user->nik }}</dd><dt>Nomor KK</dt><dd>{{ $application->user->kk }}</dd><dt>Nomor HP</dt><dd>0{{ $application->user->phone }}</dd></dl>
    </section>
    <section class="card">
      <div class="card-head"><div class="card-title">Data isian</div></div>
      <dl class="kv">@foreach($application->program->form_fields as $f)<dt>{{ $f['label'] }}</dt><dd>{{ $application->data[$f['key']] ?? '-' }}</dd>@endforeach</dl>
    </section>
    <section class="card">
      <div class="card-head"><div class="card-title">Dokumen pendukung</div><span class="mut">{{ $application->documents->count() }} berkas</span></div>
      @forelse($application->documents as $d)
        <div class="doc-row"><x-admin.icon name="file" /><div class="grow"><b>{{ $d->label }}</b><span>{{ $d->original_name }} · {{ number_format($d->size / 1024, 0) }} KB</span></div><a class="btn sm sec" target="_blank" rel="noopener" href="{{ route('admin.documents.show', $d) }}"><x-admin.icon name="eye" class="icon icon-sm" /> Buka</a></div>
      @empty
        <div class="empty"><x-admin.icon name="file" /><div>Tidak ada dokumen terlampir.</div></div>
      @endforelse
    </section>
  </div>
  <div class="stack">
    <section class="card">
      <div class="card-head"><div class="card-title">Ubah status</div></div>
      @if($application->status->isFinal())
        <div class="flash" style="margin:0;background:var(--bg);border-color:var(--border);color:var(--muted)"><x-admin.icon name="info" /><div>Pengajuan sudah <b>{{ $application->status->label() }}</b> dan tidak dapat diubah lagi.</div></div>
      @else
        <form method="post" action="{{ route('admin.applications.status', $application) }}">@csrf
          <label style="margin-top:0" for="status">Status baru</label>
          <select id="status" name="status">@foreach(\App\Enums\ApplicationStatus::adminChoices() as $s)<option value="{{ $s->value }}">{{ $s->label() }}</option>@endforeach</select>
          <label for="reason">Alasan / catatan</label>
          <textarea id="reason" name="reason" maxlength="1000" placeholder="Wajib untuk Perlu Perbaikan dan Ditolak. Dibaca oleh warga.">{{ old('reason') }}</textarea>
          <button class="btn btn-block" style="margin-top:16px">Simpan &amp; beri tahu warga</button>
        </form>
      @endif
    </section>
    <section class="card">
      <div class="card-head"><div class="card-title">Riwayat status</div></div>
      <ul class="tl">
        @foreach($application->histories->reverse() as $h)
          <li><span class="badge b-{{ $h->status->value }}">{{ $h->status->label() }}</span>
            <div class="mut" style="font-size:12.5px;margin-top:4px">{{ $h->created_at->translatedFormat('j M Y, H:i') }}@if($h->changer) · oleh {{ $h->changer->name }}@endif</div>
            @if($h->reason)<div class="reason">{{ $h->reason }}</div>@endif</li>
        @endforeach
      </ul>
    </section>
  </div>
</div>
@endsection
