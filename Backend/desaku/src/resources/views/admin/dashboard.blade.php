@extends('admin.layout')
@section('title', 'Beranda')
@section('content')
@php
  use App\Support\Charts;
  $u = auth()->user();
  $hour = now()->hour;
  $greet = $hour < 11 ? 'Selamat pagi' : ($hour < 15 ? 'Selamat siang' : ($hour < 18 ? 'Selamat sore' : 'Selamat malam'));
  $first = explode(' ', trim($u->name))[0];
@endphp

{{-- ===== Kepala: sapaan + pekerjaan yang menunggu ===== --}}
<header class="dash-head">
  <div>
    <h1>{{ $greet }}, {{ $first }}</h1>
    @if($full)
      <p>
        @if(($kpi['pending'] + $kpi['waiting']) > 0)
          Ada <b>{{ $kpi['pending'] }}</b> akun menunggu verifikasi dan <b>{{ $kpi['waiting'] }}</b> pengajuan yang perlu diproses.
        @else
          Semua pekerjaan sudah beres. Tidak ada yang menunggu tindakan Anda.
        @endif
      </p>
    @else
      <p>Ada <b>{{ $kpi['upcoming'] }}</b> kegiatan mendatang dengan <b>{{ Charts::num($kpi['upcomingRegistered']) }}</b> peserta terdaftar.</p>
    @endif
  </div>
  <div class="chips">
    @if($full)
      <a class="chip {{ $kpi['pending'] ? 'alert' : '' }}" href="{{ route('admin.residents.index', ['status' => 'pending']) }}"><b>{{ $kpi['pending'] }}</b> akun menunggu verifikasi <x-admin.icon name="arrow-right" class="icon icon-sm" /></a>
      <a class="chip {{ $kpi['waiting'] ? 'alert' : '' }}" href="{{ route('admin.applications.index', ['status' => 'sent']) }}"><b>{{ $kpi['waiting'] }}</b> pengajuan perlu diproses <x-admin.icon name="arrow-right" class="icon icon-sm" /></a>
    @else
      <a class="chip" href="{{ route('admin.activities.create') }}"><x-admin.icon name="plus" class="icon icon-sm" /> Kegiatan baru</a>
      <a class="chip" href="{{ route('admin.news.create') }}"><x-admin.icon name="plus" class="icon icon-sm" /> Tulis berita</a>
    @endif
  </div>
</header>

{{-- ===== Satu baris filter: mencakup semua kartu dan grafik di bawahnya ===== --}}
<div class="filter-row">
  <span class="label">Rentang data</span>
  <nav class="segmented" aria-label="Rentang data">
    @foreach($ranges as $r)
      <a href="{{ route('admin.dashboard', ['range' => $r]) }}" class="{{ $r === $days ? 'on' : '' }}" @if($r === $days) aria-current="true" @endif>{{ $r }} hari</a>
    @endforeach
  </nav>
  <span class="scope">Berlaku untuk kartu dan grafik bertanda “{{ $days }} hari”</span>
</div>

@if($full)
  {{-- ===== Kartu statistik: nilai + delta/catatan yang menjelaskan nilai yang sama ===== --}}
  <div class="kpis">
    @include('admin.partials.kpi', [
      'icon' => 'users', 'label' => 'Warga terverifikasi', 'value' => $kpi['verified'],
      'note' => 'dari '.Charts::num($kpi['residentsTotal']).' warga terdaftar', 'href' => route('admin.residents.index'),
    ])
    @include('admin.partials.kpi', [
      'icon' => 'user-check', 'label' => 'Pendaftar baru', 'value' => $kpi['newResidents'],
      'delta' => $kpi['newResidentsDelta'], 'deltaTone' => 'good', 'deltaNote' => 'vs '.$days.' hari lalu',
      'spark' => Charts::sparkline(array_column($newResidentsSeries, 'value'), '#4A1D6B'),
    ])
    @include('admin.partials.kpi', [
      'icon' => 'inbox', 'label' => 'Pengajuan masuk', 'value' => $kpi['apps'],
      'delta' => $kpi['appsDelta'], 'deltaTone' => 'neutral', 'deltaNote' => 'vs '.$days.' hari lalu',
      'spark' => Charts::sparkline(array_column($appsSeries, 'value'), '#6E1423'), 'href' => route('admin.applications.index'),
    ])
    @include('admin.partials.kpi', [
      'icon' => 'user-check', 'label' => 'Menunggu verifikasi', 'value' => $kpi['pending'],
      'note' => $kpi['pending'] ? 'akun perlu diperiksa' : 'tidak ada antrean', 'alert' => $kpi['pending'] > 0,
      'href' => route('admin.residents.index', ['status' => 'pending']),
    ])
    @include('admin.partials.kpi', [
      'icon' => 'file', 'label' => 'Perlu diproses', 'value' => $kpi['waiting'],
      'note' => $kpi['waitingLate'] ? $kpi['waitingLate'].' menunggu > '.\App\Support\DashboardStats::LATE_DAYS.' hari' : 'tidak ada yang terlambat',
      'alert' => $kpi['waitingLate'] > 0, 'href' => route('admin.applications.index', ['status' => 'sent']),
    ])
    @include('admin.partials.kpi', [
      'icon' => 'calendar', 'label' => 'Kegiatan mendatang', 'value' => $kpi['upcoming'],
      'note' => Charts::num($kpi['upcomingRegistered']).' peserta terdaftar', 'href' => route('admin.activities.index'),
    ])
  </div>

  {{-- ===== Tren harian ===== --}}
  <div class="grid g-2">
    <section class="card">
      <div class="card-head">
        <div><div class="card-title">Warga baru per hari</div><div class="card-sub">{{ $days }} hari terakhir · total {{ Charts::num($kpi['newResidents']) }} pendaftar</div></div>
      </div>
      <div class="chart-wrap">{{ Charts::area($newResidentsSeries, '#4A1D6B', 'Warga baru', 'Grafik garis jumlah warga baru per hari selama '.$days.' hari terakhir') }}</div>
      @include('admin.partials.tableview', ['headers' => ['Tanggal', 'Warga baru'], 'tableRows' => array_map(fn ($p) => [$p['title'], $p['value']], $newResidentsSeries)])
    </section>
    <section class="card">
      <div class="card-head">
        <div><div class="card-title">Pengajuan bantuan masuk per hari</div><div class="card-sub">{{ $days }} hari terakhir · total {{ Charts::num($kpi['apps']) }} pengajuan</div></div>
      </div>
      <div class="chart-wrap">{{ Charts::area($appsSeries, '#6E1423', 'Pengajuan', 'Grafik garis jumlah pengajuan bantuan masuk per hari selama '.$days.' hari terakhir') }}</div>
      @include('admin.partials.tableview', ['headers' => ['Tanggal', 'Pengajuan'], 'tableRows' => array_map(fn ($p) => [$p['title'], $p['value']], $appsSeries)])
    </section>
  </div>

  {{-- ===== Dua kolom bebas celah: kiri = rincian, kanan = ringkasan & antrean ===== --}}
  <div class="cols">
    <div class="col">
      <section class="card">
        <div class="card-head">
          <div><div class="card-title">Pengajuan per program</div><div class="card-sub">{{ $days }} hari terakhir · {{ $kpi['programsOpen'] }} dari {{ $kpi['programsTotal'] }} program dibuka · warna = status</div></div>
          <a class="card-link" href="{{ route('admin.programs.index') }}">Kelola program</a>
        </div>
        @include('admin.partials.stacked', ['rows' => $programRows])
      </section>
      <section class="card">
        <div class="card-head">
          <div><div class="card-title">Isi kuota kegiatan mendatang</div><div class="card-sub">Peserta terdaftar dibanding kuota</div></div>
          <a class="card-link" href="{{ route('admin.activities.index') }}">Semua kegiatan</a>
        </div>
        @include('admin.partials.meters', ['rows' => $activities])
      </section>
      <section class="card">
        <div class="card-head">
          <div><div class="card-title">Pengajuan menunggu terlama</div><div class="card-sub">Berstatus Dikirim atau Sedang Diverifikasi</div></div>
          <a class="card-link" href="{{ route('admin.applications.index') }}">Lihat semua</a>
        </div>
        <ul class="list">
          @forelse($waitingList as $a)
            @php $late = $a->submitted_at->lte(now()->subDays(\App\Support\DashboardStats::LATE_DAYS)); @endphp
            <li class="list-row">
              <span class="avatar sm">{{ mb_strtoupper(mb_substr($a->user->name, 0, 1)) }}</span>
              <div class="list-main"><b>{{ $a->user->name }}</b><span>{{ $a->program->name }}</span></div>
              @php $waitDays = (int) floor(abs(now()->diffInDays($a->submitted_at))); @endphp
              <span class="age {{ $late ? 'late' : '' }}" title="Diajukan {{ $a->submitted_at->translatedFormat('j M Y H:i') }}">{{ $waitDays === 0 ? 'Hari ini' : $waitDays.' hari' }}</span>
              <a class="btn sm sec" href="{{ route('admin.applications.show', $a) }}">Periksa</a>
            </li>
          @empty
            <li class="empty"><x-admin.icon name="check-circle" /><div>Tidak ada pengajuan yang menunggu.</div></li>
          @endforelse
        </ul>
      </section>
    </div>
    <div class="col">
      <section class="card">
        <div class="card-head"><div><div class="card-title">Status pengajuan</div><div class="card-sub">{{ $days }} hari terakhir</div></div></div>
        @include('admin.partials.segmented', ['parts' => $statusParts, 'title' => 'Status pengajuan'])
      </section>
      <section class="card">
        <div class="card-head"><div><div class="card-title">Status verifikasi warga</div><div class="card-sub">Seluruh warga · semua waktu</div></div></div>
        @include('admin.partials.segmented', ['parts' => $verificationParts, 'title' => 'Status verifikasi warga'])
      </section>
      <section class="card">
        <div class="card-head">
          <div><div class="card-title">Menunggu verifikasi</div><div class="card-sub">Pendaftar terlama lebih dulu</div></div>
          <a class="card-link" href="{{ route('admin.residents.index', ['status' => 'pending']) }}">Lihat semua</a>
        </div>
        <ul class="list">
          @forelse($pendingList as $r)
            <li class="list-row">
              <span class="avatar sm">{{ mb_strtoupper(mb_substr($r->name, 0, 1)) }}</span>
              <div class="list-main"><b>{{ $r->name }}</b><span>mendaftar {{ $r->created_at->diffForHumans() }}</span></div>
              <a class="btn sm sec" href="{{ route('admin.residents.show', $r) }}">Periksa</a>
            </li>
          @empty
            <li class="empty"><x-admin.icon name="check-circle" /><div>Tidak ada akun yang menunggu.</div></li>
          @endforelse
        </ul>
      </section>
    </div>
  </div>
@else
  {{-- ===== Admin konten ===== --}}
  <div class="kpis">
    @include('admin.partials.kpi', ['icon' => 'calendar', 'label' => 'Kegiatan mendatang', 'value' => $kpi['upcoming'], 'note' => 'sudah terbit', 'href' => route('admin.activities.index')])
    @include('admin.partials.kpi', ['icon' => 'users', 'label' => 'Peserta terdaftar', 'value' => $kpi['upcomingRegistered'], 'note' => 'pada kegiatan mendatang'])
    @include('admin.partials.kpi', ['icon' => 'news', 'label' => 'Berita terbit ('.$days.' hari)', 'value' => $kpi['news'], 'note' => 'berita dan pengumuman', 'href' => route('admin.news.index')])
    @include('admin.partials.kpi', ['icon' => 'info', 'label' => 'Pengumuman ('.$days.' hari)', 'value' => $kpi['announcements'], 'note' => 'dikirim sebagai notifikasi'])
  </div>
  <div class="grid g-main">
    <section class="card">
      <div class="card-head">
        <div><div class="card-title">Isi kuota kegiatan mendatang</div><div class="card-sub">Peserta terdaftar dibanding kuota</div></div>
        <a class="card-link" href="{{ route('admin.activities.index') }}">Semua kegiatan</a>
      </div>
      @include('admin.partials.meters', ['rows' => $activities])
    </section>
    <section class="card">
      <div class="card-head"><div><div class="card-title">Berita terbaru</div></div><a class="card-link" href="{{ route('admin.news.index') }}">Semua</a></div>
      <ul class="list">
        @forelse($latestNews as $n)
          <li class="list-row">
            <div class="list-main"><b>{{ $n->title }}</b><span>{{ $n->category->label() }} · {{ $n->published_at->translatedFormat('j M Y') }}</span></div>
            <a class="btn sm sec" href="{{ route('admin.news.edit', $n) }}">Ubah</a>
          </li>
        @empty
          <li class="empty"><x-admin.icon name="news" /><div>Belum ada berita.</div></li>
        @endforelse
      </ul>
    </section>
  </div>
@endif
@endsection
