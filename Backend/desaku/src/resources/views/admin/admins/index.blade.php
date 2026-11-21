@extends('admin.layout')
@section('title', 'Akun Admin')
@section('content')
<div class="page-head">
  <div><h1 class="page-title">Akun Admin</h1><p class="page-sub">Admin penuh mengelola semua fitur; admin konten hanya kegiatan dan berita.</p></div>
  <div class="page-actions"><a class="btn" href="{{ route('admin.admins.create') }}"><x-admin.icon name="plus" class="icon icon-sm" /> Admin baru</a></div>
</div>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Admin</th><th>Peran</th><th></th></tr></thead>
    <tbody>
    @foreach($admins as $a)
      <tr>
        <td><div class="who"><span class="avatar sm">{{ mb_strtoupper(mb_substr($a->name, 0, 1)) }}</span><div><b>{{ $a->name }}</b><span class="sub">{{ $a->email }}</span></div></div></td>
        <td><span class="badge {{ $a->role === \App\Enums\UserRole::Admin ? 'b-info' : '' }}">{{ $a->role->label() }}</span></td>
        <td class="right">@if($a->id !== auth()->id())<form class="inline" method="post" action="{{ route('admin.admins.destroy', $a) }}" onsubmit="return confirm('Hapus akun admin ini?')">@csrf @method('DELETE')<button class="btn sm sec">Hapus</button></form>@else<span class="mut">Akun Anda</span>@endif</td>
      </tr>
    @endforeach
    </tbody>
  </table></div>
</div>
@endsection
