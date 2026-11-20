@extends('admin.layout')
@section('title', 'Masuk')
@section('content')
<div class="login card">
  <h1>Masuk Panel Admin</h1>
  <form method="post" action="{{ route('admin.login') }}">@csrf
    <label>Email</label><input type="email" name="email" value="{{ old('email') }}" required autofocus>
    <label>Kata sandi</label><input type="password" name="password" required>
    <p><button class="btn" style="width:100%">Masuk</button></p>
  </form>
</div>
@endsection
