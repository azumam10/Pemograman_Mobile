<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>@yield('title', 'Panel Admin') · DesaKu</title>
<style>
:root{--bg:#f4f6f5;--card:#fff;--ink:#1c2b24;--mut:#6b7a73;--line:#e1e7e4;--pri:#1f7a4d;--pri-d:#16603b;--danger:#c0392b;--warn:#b7791f;--info:#2563a8}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:15px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
a{color:var(--pri);text-decoration:none}a:hover{text-decoration:underline}
.top{background:var(--pri);color:#fff;display:flex;align-items:center;gap:6px;padding:0 20px;flex-wrap:wrap}
.top .brand{font-weight:700;font-size:18px;padding:14px 12px 14px 0;color:#fff}
.top a{color:#e8f5ee;padding:14px 10px;font-size:14px}.top a.on,.top a:hover{background:var(--pri-d);text-decoration:none;color:#fff}
.top .sp{flex:1}.top form{margin:0}.top button{background:none;border:0;color:#e8f5ee;cursor:pointer;padding:14px 10px;font:inherit;font-size:14px}
main{max-width:1100px;margin:24px auto;padding:0 16px}
h1{font-size:22px;margin:0 0 16px}h2{font-size:17px;margin:0 0 10px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:18px;margin-bottom:18px}
.grid{display:grid;gap:14px;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));margin-bottom:18px}
.stat{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:14px 16px}.stat b{display:block;font-size:28px}.stat span{color:var(--mut);font-size:13px}
table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:9px 10px;border-bottom:1px solid var(--line);vertical-align:top;font-size:14px}th{color:var(--mut);font-weight:600;font-size:12px;text-transform:uppercase;letter-spacing:.03em}
.badge{display:inline-block;padding:2px 9px;border-radius:99px;font-size:12px;font-weight:600;background:#e5e7eb;color:#374151}
.b-sent{background:#dbeafe;color:#1e40af}.b-verifying,.b-pending{background:#fef3c7;color:#92400e}.b-needs_fix{background:#ffedd5;color:#9a3412}.b-approved,.b-verified,.b-published{background:#d1fae5;color:#065f46}.b-rejected,.b-cancelled{background:#fee2e2;color:#991b1b}
.btn{display:inline-block;background:var(--pri);color:#fff;border:0;border-radius:8px;padding:8px 14px;font:inherit;font-size:14px;cursor:pointer}.btn:hover{background:var(--pri-d);text-decoration:none}
.btn.sec{background:#fff;color:var(--ink);border:1px solid var(--line)}.btn.danger{background:var(--danger)}.btn.sm{padding:4px 10px;font-size:13px}
label{display:block;font-weight:600;font-size:13px;margin:12px 0 4px}input,select,textarea{width:100%;padding:8px 10px;border:1px solid #c9d3ce;border-radius:8px;font:inherit;background:#fff}
textarea{min-height:90px;font-family:inherit}textarea.code{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:13px;min-height:220px}
.row{display:grid;gap:14px;grid-template-columns:1fr 1fr}@media(max-width:700px){.row{grid-template-columns:1fr}}
.flash{padding:10px 14px;border-radius:8px;margin-bottom:14px}.ok{background:#d1fae5;color:#065f46}.err{background:#fee2e2;color:#991b1b}.err ul{margin:0;padding-left:18px}
.bar{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:14px;align-items:center}.bar input,.bar select{width:auto}
.mut{color:var(--mut)}.inline{display:inline}.kv{display:grid;grid-template-columns:170px 1fr;gap:6px 12px}.kv dt{color:var(--mut)}.kv dd{margin:0}
.tl{list-style:none;margin:0;padding:0}.tl li{padding:8px 0 8px 16px;border-left:3px solid var(--line);margin-left:6px}
.pagination{display:flex;gap:4px;list-style:none;padding:0;margin:14px 0 0;flex-wrap:wrap}.page-link{display:block;padding:5px 10px;border:1px solid var(--line);border-radius:6px;background:#fff;font-size:13px}.active .page-link{background:var(--pri);color:#fff;border-color:var(--pri)}.disabled .page-link{color:#aaa}
.login{max-width:380px;margin:12vh auto}
</style>
</head>
<body>
@php($u = auth()->user())
@if($u)
<nav class="top">
  <a class="brand" href="{{ route('admin.dashboard') }}">DesaKu Admin</a>
  <a href="{{ route('admin.dashboard') }}" @class(['on' => request()->routeIs('admin.dashboard')])>Beranda</a>
  @if($u->role === \App\Enums\UserRole::Admin)
    <a href="{{ route('admin.residents.index') }}" @class(['on' => request()->routeIs('admin.residents.*')])>Warga</a>
    <a href="{{ route('admin.applications.index') }}" @class(['on' => request()->routeIs('admin.applications.*')])>Pengajuan</a>
    <a href="{{ route('admin.programs.index') }}" @class(['on' => request()->routeIs('admin.programs.*')])>Program Bantuan</a>
  @endif
  <a href="{{ route('admin.activities.index') }}" @class(['on' => request()->routeIs('admin.activities.*')])>Kegiatan</a>
  <a href="{{ route('admin.news.index') }}" @class(['on' => request()->routeIs('admin.news.*')])>Berita</a>
  @if($u->role === \App\Enums\UserRole::Admin)
    <a href="{{ route('admin.admins.index') }}" @class(['on' => request()->routeIs('admin.admins.*')])>Admin</a>
    <a href="{{ route('admin.logs.index') }}" @class(['on' => request()->routeIs('admin.logs.*')])>Log</a>
  @endif
  <span class="sp"></span>
  <span style="font-size:13px;color:#cfe9da">{{ $u->name }} · {{ $u->role->label() }}</span>
  <form method="post" action="{{ route('admin.logout') }}">@csrf<button>Keluar</button></form>
</nav>
@endif
<main>
  @if(session('success'))<div class="flash ok">{{ session('success') }}</div>@endif
  @if(session('error'))<div class="flash err">{{ session('error') }}</div>@endif
  @if($errors->any())<div class="flash err"><ul>@foreach($errors->all() as $e)<li>{{ $e }}</li>@endforeach</ul></div>@endif
  @yield('content')
</main>
</body>
</html>
