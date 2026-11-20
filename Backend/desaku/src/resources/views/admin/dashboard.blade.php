@extends('admin.layout')
@section('title', 'Beranda')
@section('content')
@php($full = auth()->user()->role === \App\Enums\UserRole::Admin)
<h1>Beranda</h1>
<div class="grid">
  @if($full)
    <div class="stat"><b>{{ $pendingResidents }}</b><span>Warga menunggu verifikasi</span></div>
    <div class="stat"><b>{{ $waitingApplications }}</b><span>Pengajuan perlu diproses</span></div>
    <div class="stat"><b>{{ $verifiedResidents }}</b><span>Warga terverifikasi</span></div>
    <div class="stat"><b>{{ $openPrograms }}</b><span>Program bantuan dibuka</span></div>
  @endif
  <div class="stat"><b>{{ $upcomingActivities }}</b><span>Kegiatan mendatang</span></div>
  <div class="stat"><b>{{ $newsCount }}</b><span>Berita &amp; pengumuman</span></div>
</div>
@if($full)
<div class="card"><h2>Warga menunggu verifikasi</h2>
  <table><tr><th>Nama</th><th>HP</th><th>Daftar</th><th></th></tr>
  @forelse($pendingList as $r)
    <tr><td>{{ $r->name }}</td><td>0{{ $r->phone }}</td><td>{{ $r->created_at->diffForHumans() }}</td><td><a href="{{ route('admin.residents.show', $r) }}">Periksa</a></td></tr>
  @empty <tr><td colspan="4" class="mut">Tidak ada.</td></tr> @endforelse
  </table></div>
<div class="card"><h2>Pengajuan terbaru</h2>
  <table><tr><th>Warga</th><th>Program</th><th>Status</th><th>Diajukan</th><th></th></tr>
  @forelse($recentApplications as $a)
    <tr><td>{{ $a->user->name }}</td><td>{{ $a->program->name }}</td>
    <td><span class="badge b-{{ $a->status->value }}">{{ $a->status->label() }}</span></td>
    <td>{{ $a->submitted_at->format('d M Y H:i') }}</td><td><a href="{{ route('admin.applications.show', $a) }}">Buka</a></td></tr>
  @empty <tr><td colspan="5" class="mut">Belum ada pengajuan.</td></tr> @endforelse
  </table></div>
@endif
@endsection
