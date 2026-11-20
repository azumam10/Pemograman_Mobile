@extends('admin.layout')
@section('title', 'Berita')
@section('content')
<div class="bar"><h1 style="margin:0">Berita &amp; Pengumuman</h1><span style="flex:1"></span><a class="btn" href="{{ route('admin.news.create') }}">+ Tulis baru</a></div>
<div class="card"><table><tr><th>Judul</th><th>Kategori</th><th>Terbit</th><th>Penulis</th><th></th></tr>
@forelse($items as $n)
<tr><td>{{ $n->title }}</td><td><span class="badge">{{ $n->category->label() }}</span></td><td>{{ $n->published_at->format('d M Y H:i') }}</td><td>{{ $n->author?->name }}</td>
<td><a href="{{ route('admin.news.edit', $n) }}">Ubah</a>
<form class="inline" method="post" action="{{ route('admin.news.destroy', $n) }}" onsubmit="return confirm('Hapus?')">@csrf @method('DELETE')<button class="btn sm sec">Hapus</button></form></td></tr>
@empty <tr><td colspan="5" class="mut">Belum ada.</td></tr> @endforelse</table>{{ $items->links() }}</div>
@endsection
