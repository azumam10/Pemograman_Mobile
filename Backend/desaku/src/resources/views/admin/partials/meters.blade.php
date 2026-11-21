{{-- Daftar meter: tiap baris satu rasio terhadap batasnya sendiri (kuota). Status selalu ada ikon + teks. --}}
@if(empty($rows))
  <div class="empty"><x-admin.icon name="calendar" /><div>Belum ada kegiatan mendatang.</div></div>
@else
  <div class="meters">
    @foreach($rows as $m)
      <div class="meter {{ $m['tone'] }}">
        <div class="meter-top">
          <div>
            <a class="meter-name" href="{{ route('admin.activities.show', $m['id']) }}">{{ $m['name'] }}</a>
            <div class="meter-sub">{{ $m['sub'] }}</div>
          </div>
          <div class="meter-fig">{{ $m['value'] }}<small> / {{ $m['max'] }}</small></div>
        </div>
        <div class="meter-track" role="progressbar" aria-valuemin="0" aria-valuemax="{{ $m['max'] }}" aria-valuenow="{{ $m['value'] }}" aria-label="{{ $m['name'] }}: {{ $m['value'] }} dari {{ $m['max'] }} peserta">
          <div class="meter-fill" style="width: {{ $m['percent'] }}%"></div>
        </div>
        <div class="meter-state" style="margin-top:6px"><x-admin.icon :name="$m['tone'] === 'warn' ? 'alert' : 'check-circle'" class="icon icon-sm" /> {{ $m['state'] }}</div>
      </div>
    @endforeach
  </div>
@endif
