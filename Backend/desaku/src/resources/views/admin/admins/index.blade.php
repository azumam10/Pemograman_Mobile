@extends('admin.layout')
@section('title', 'Admin')
@section('content')
<div class="bar"><h1 style="margin:0">Akun Admin</h1><span style="flex:1"></span><a class="btn" href="{{ route('admin.admins.create') }}">+ Admin baru</a></div>
<div class="card"><table><tr><th>Nama</th><th>Email</th><th>Peran</th><th></th></tr>
@foreach($admins as $a)<tr><td>{{ $a->name }}</td><td>{{ $a->email }}</td><td><span class="badge">{{ $a->role->label() }}</span></td>
<td>@if($a->id !== auth()->id())<form class="inline" method="post" action="{{ route('admin.admins.destroy', $a) }}" onsubmit="return confirm('Hapus akun admin ini?')">@csrf @method('DELETE')<button class="btn sm sec">Hapus</button></form>@else<span class="mut">Anda</span>@endif</td></tr>@endforeach</table></div>
@endsection
