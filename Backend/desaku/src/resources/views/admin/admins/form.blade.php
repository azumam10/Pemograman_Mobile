@extends('admin.layout')
@section('title', 'Admin Baru')
@section('content')
<h1>Admin Baru</h1>
<div class="card"><form method="post" action="{{ route('admin.admins.store') }}">@csrf
<label>Nama</label><input name="name" value="{{ old('name') }}" required>
<label>Email</label><input type="email" name="email" value="{{ old('email') }}" required>
<label>Kata sandi (minimal 8 karakter)</label><input type="password" name="password" required minlength="8">
<label>Peran</label><select name="role"><option value="content_admin">Admin Konten (kegiatan &amp; berita)</option><option value="admin">Admin Penuh (semua fitur)</option></select>
<p><button class="btn">Simpan</button> <a class="btn sec" href="{{ route('admin.admins.index') }}">Batal</a></p></form></div>
@endsection
