@extends('admin.layout')
@section('title', 'Log Aktivitas')
@section('content')
<h1>Log Aktivitas Admin</h1>
<div class="card"><table><tr><th>Waktu</th><th>Admin</th><th>Aksi</th></tr>
@forelse($logs as $l)<tr><td>{{ $l->created_at->format('d M Y H:i:s') }}</td><td>{{ $l->admin?->name ?? '-' }}</td><td>{{ $l->description }}</td></tr>
@empty <tr><td colspan="3" class="mut">Belum ada aktivitas.</td></tr> @endforelse</table>{{ $logs->links() }}</div>
@endsection
