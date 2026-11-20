@extends('admin.layout')
@section('title', 'Pengajuan #'.$application->id)
@section('content')
<p><a href="{{ route('admin.applications.index') }}">← Daftar pengajuan</a></p>
<h1>{{ $application->program->name }} <span class="badge b-{{ $application->status->value }}">{{ $application->status->label() }}</span></h1>
<div class="card"><h2>Pemohon</h2><dl class="kv">
<dt>Nama</dt><dd><a href="{{ route('admin.residents.show', $application->user) }}">{{ $application->user->name }}</a></dd>
<dt>NIK</dt><dd>{{ $application->user->nik }}</dd><dt>Nomor KK</dt><dd>{{ $application->user->kk }}</dd>
<dt>Diajukan</dt><dd>{{ $application->submitted_at->format('d M Y H:i') }}</dd></dl></div>

<div class="card"><h2>Data isian</h2><dl class="kv">
@foreach($application->program->form_fields as $f)<dt>{{ $f['label'] }}</dt><dd>{{ $application->data[$f['key']] ?? '-' }}</dd>@endforeach</dl></div>

<div class="card"><h2>Dokumen pendukung</h2><table><tr><th>Dokumen</th><th>Berkas</th><th>Ukuran</th></tr>
@forelse($application->documents as $d)<tr><td>{{ $d->label }}</td><td><a target="_blank" href="{{ route('admin.documents.show', $d) }}">{{ $d->original_name }}</a></td><td>{{ number_format($d->size / 1024, 0) }} KB</td></tr>
@empty <tr><td colspan="3" class="mut">Tidak ada dokumen.</td></tr> @endforelse</table></div>

<div class="card"><h2>Ubah status</h2>
@if($application->status->isFinal())
  <p class="mut">Pengajuan sudah {{ $application->status->label() }} dan tidak dapat diubah.</p>
@else
<form method="post" action="{{ route('admin.applications.status', $application) }}">@csrf
  <label>Status baru</label><select name="status">@foreach(\App\Enums\ApplicationStatus::adminChoices() as $s)<option value="{{ $s->value }}">{{ $s->label() }}</option>@endforeach</select>
  <label>Alasan / catatan <span class="mut">(wajib untuk Perlu Perbaikan dan Ditolak, dibaca warga)</span></label>
  <textarea name="reason" maxlength="1000">{{ old('reason') }}</textarea>
  <p><button class="btn">Simpan &amp; beri tahu warga</button></p>
</form>
@endif</div>

<div class="card"><h2>Riwayat status</h2><ul class="tl">
@foreach($application->histories as $h)<li><b>{{ $h->status->label() }}</b> <span class="mut">· {{ $h->created_at->format('d M Y H:i') }}@if($h->changer) · oleh {{ $h->changer->name }}@endif</span>@if($h->reason)<div>{{ $h->reason }}</div>@endif</li>@endforeach</ul></div>
@endsection
