<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light">
<title>@yield('title', 'Panel Admin') · DesaKu</title>
<link rel="icon" href="{{ asset('favicon.ico') }}">
<link rel="stylesheet" href="{{ asset('css/admin.css') }}?v={{ @filemtime(public_path('css/admin.css')) }}">
</head>
<body>
@php $u = auth()->user(); @endphp
@if($u)
@php
  $full = $u->role === \App\Enums\UserRole::Admin;
  $nav = [
    'Ringkasan' => [['admin.dashboard', 'dashboard', 'Beranda', null, 'admin.dashboard']],
    'Layanan' => $full ? [
      ['admin.residents.index', 'users', 'Warga', $navCounts['residents'] ?? 0, 'admin.residents.*'],
      ['admin.applications.index', 'file', 'Pengajuan', $navCounts['applications'] ?? 0, 'admin.applications.*'],
      ['admin.programs.index', 'heart', 'Program Bantuan', null, 'admin.programs.*'],
    ] : [],
    'Konten' => [
      ['admin.activities.index', 'calendar', 'Kegiatan', null, 'admin.activities.*'],
      ['admin.news.index', 'news', 'Berita & Pengumuman', null, 'admin.news.*'],
    ],
    'Sistem' => $full ? [
      ['admin.admins.index', 'shield', 'Akun Admin', null, 'admin.admins.*'],
      ['admin.logs.index', 'clock', 'Log Aktivitas', null, 'admin.logs.*'],
    ] : [],
  ];
  $initials = collect(explode(' ', trim($u->name)))->filter()->take(2)->map(fn ($w) => mb_strtoupper(mb_substr($w, 0, 1)))->implode('');
@endphp
<div class="shell">
  <aside class="sidebar" id="sidebar" aria-label="Menu utama">
    <a class="brand" href="{{ route('admin.dashboard') }}">
      <span class="brand-mark"><x-admin.icon name="bank" /></span>
      <span><span class="brand-name">DesaKu</span><span class="brand-sub">Panel Admin Desa</span></span>
    </a>
    <nav class="nav">
      @foreach($nav as $label => $items)
        @if($items)
          <div class="nav-label">{{ $label }}</div>
          @foreach($items as [$route, $icon, $text, $count, $pattern])
            <a class="nav-item {{ request()->routeIs($pattern) ? 'on' : '' }}" href="{{ route($route) }}" @if(request()->routeIs($pattern)) aria-current="page" @endif>
              <x-admin.icon :name="$icon" /> <span>{{ $text }}</span>
              @if($count)<span class="nav-badge" title="{{ $count }} perlu tindakan">{{ $count }}</span>@endif
            </a>
          @endforeach
        @endif
      @endforeach
    </nav>
    <div class="userbox">
      <div class="avatar">{{ $initials }}</div>
      <div class="userbox-text"><div class="userbox-name">{{ $u->name }}</div><div class="userbox-role">{{ $u->role->label() }}</div></div>
      <form method="post" action="{{ route('admin.logout') }}">@csrf
        <button class="icon-btn" title="Keluar" aria-label="Keluar"><x-admin.icon name="logout" /></button>
      </form>
    </div>
  </aside>
  <div class="scrim" data-nav-toggle></div>

  <div class="main">
    <header class="topbar">
      <button class="icon-btn menu-btn" data-nav-toggle aria-label="Buka menu" aria-controls="sidebar"><x-admin.icon name="menu" /></button>
      <span class="topbar-title">@yield('title', 'Panel Admin')</span>
      <span class="topbar-date"><x-admin.icon name="calendar" class="icon icon-sm" /> {{ now()->translatedFormat('l, d F Y') }}</span>
    </header>
    <main class="content">
      @if(session('success'))<div class="flash ok" role="status"><x-admin.icon name="check-circle" /><div>{{ session('success') }}</div></div>@endif
      @if(session('error'))<div class="flash err" role="alert"><x-admin.icon name="alert" /><div>{{ session('error') }}</div></div>@endif
      @if($errors->any())<div class="flash err" role="alert"><x-admin.icon name="alert" /><div><ul>@foreach($errors->all() as $e)<li>{{ $e }}</li>@endforeach</ul></div></div>@endif
      @yield('content')
    </main>
  </div>
</div>
@else
  @yield('content')
@endif
<script src="{{ asset('js/admin.js') }}?v={{ @filemtime(public_path('js/admin.js')) }}" defer></script>
</body>
</html>
