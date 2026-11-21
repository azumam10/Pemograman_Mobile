@extends('admin.layout')
@section('title', 'Admin Baru')
@section('content')
<a class="back" href="{{ route('admin.admins.index') }}"><x-admin.icon name="arrow-left" class="icon icon-sm" /> Daftar admin</a>
<div class="page-head"><div><h1 class="page-title">Admin Baru</h1></div></div>
<form class="card form-narrow" method="post" action="{{ route('admin.admins.store') }}">@csrf
  <label style="margin-top:0" for="name">Nama</label><input id="name" name="name" value="{{ old('name') }}" required>
  <label for="email">Email</label><input id="email" type="email" name="email" value="{{ old('email') }}" required>
  <label for="password">Kata sandi <span class="mut">(minimal 8 karakter)</span></label><input id="password" type="password" name="password" required minlength="8" autocomplete="new-password">
  <label for="role">Peran</label><select id="role" name="role"><option value="content_admin">Admin Konten (kegiatan &amp; berita)</option><option value="admin">Admin Penuh (semua fitur)</option></select>
  <div class="form-actions"><button class="btn">Simpan</button><a class="btn sec" href="{{ route('admin.admins.index') }}">Batal</a></div>
</form>
@endsection
