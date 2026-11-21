@extends('admin.layout')
@section('title', 'Log Aktivitas')
@section('content')
<div class="page-head"><div><h1 class="page-title">Log Aktivitas Admin</h1><p class="page-sub">Catatan tindakan admin: siapa, apa, dan kapan.</p></div></div>
<div class="card flush">
  <div class="table-wrap"><table>
    <thead><tr><th>Waktu</th><th>Admin</th><th>Tindakan</th></tr></thead>
    <tbody>
    @forelse($logs as $l)
      <tr><td class="nowrap">{{ $l->created_at->translatedFormat('j M Y') }}<span class="sub">{{ $l->created_at->format('H:i:s') }}</span></td><td>{{ $l->admin?->name ?? '-' }}</td><td>{{ $l->description }}</td></tr>
    @empty
      <tr><td colspan="3" class="empty"><x-admin.icon name="clock" /><div>Belum ada aktivitas.</div></td></tr>
    @endforelse
    </tbody>
  </table></div>
  {{ $logs->links() }}
</div>
@endsection
