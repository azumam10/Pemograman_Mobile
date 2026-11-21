@extends('admin.layout')
@section('title', 'Berita')
@section('content')
<div class="page-head">
  <div><h1 class="page-title">Berita &amp; Pengumuman</h1><p class="page-sub">Pengumuman otomatis dikirim sebagai notifikasi ke warga.</p></div>
  <div class="page-actions"><a class="btn" href="{{ route('admin.news.create') }}"><x-admin.icon name="plus" class="icon icon-sm" /> Tulis baru</a></div>
</div>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Judul</th><th>Kategori</th><th>Terbit</th><th>Penulis</th><th></th></tr></thead>
    <tbody>
    @forelse($items as $n)
      <tr>
        <td><div class="who">
          @if($n->imageUrl())<img class="thumb" src="{{ $n->imageUrl() }}" alt="" loading="lazy">@else<span class="thumb ph"><x-admin.icon name="news" /></span>@endif
          <b>{{ $n->title }}</b></div></td>
        <td><span class="badge {{ $n->category->value === 'pengumuman' ? 'b-warning' : 'b-info' }}">{{ $n->category->label() }}</span></td>
        <td class="nowrap">{{ $n->published_at->translatedFormat('j M Y') }}<span class="sub">{{ $n->published_at->format('H:i') }}</span></td>
        <td>{{ $n->author?->name }}</td>
        <td class="right nowrap"><a class="btn sm sec" href="{{ route('admin.news.edit', $n) }}">Ubah</a>
          <form class="inline" method="post" action="{{ route('admin.news.destroy', $n) }}" onsubmit="return confirm('Hapus berita ini?')">@csrf @method('DELETE')<button class="btn sm sec" aria-label="Hapus"><x-admin.icon name="trash" class="icon icon-sm" /></button></form></td>
      </tr>
    @empty
      <tr><td colspan="5" class="empty"><x-admin.icon name="news" /><div>Belum ada berita.</div></td></tr>
    @endforelse
    </tbody>
  </table></div>
  {{ $items->links() }}
</div>
@endsection
