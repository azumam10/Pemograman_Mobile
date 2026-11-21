@extends('admin.layout')
@section('title', 'Masuk')
@section('content')
<div class="auth">
  <div class="auth-card">
    <div class="auth-logo"><span class="brand-mark"><x-admin.icon name="bank" /></span> DesaKu</div>
    <h1>Masuk Panel Admin</h1>
    <p class="lead">Gunakan akun admin dari pemerintah desa.</p>
    @if(session('error'))<div class="flash err" role="alert"><x-admin.icon name="alert" /><div>{{ session('error') }}</div></div>@endif
    @if($errors->any())<div class="flash err" role="alert"><x-admin.icon name="alert" /><div>{{ $errors->first() }}</div></div>@endif
    <form method="post" action="{{ route('admin.login') }}" class="card">@csrf
      <label style="margin-top:0" for="email">Email</label>
      <input id="email" type="email" name="email" value="{{ old('email') }}" required autofocus autocomplete="username" placeholder="nama@desa.go.id">
      <label for="password">Kata sandi</label>
      <input id="password" type="password" name="password" required autocomplete="current-password">
      <button class="btn btn-block" style="margin-top:20px">Masuk</button>
    </form>
    <div class="auth-foot">Desa Sukamaju · Kabupaten Tangerang</div>
  </div>
</div>
@endsection
