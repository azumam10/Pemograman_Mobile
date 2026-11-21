{{-- Kartu statistik: label, nilai, delta bernama (vs periode sebelumnya), sparkline opsional. --}}
@php
  $tag = ! empty($href) ? 'a' : 'div';
  $delta = $delta ?? null;
  $deltaTone = $deltaTone ?? 'neutral';
  $cls = 'flat';
  if ($delta !== null && $deltaTone === 'good') { $cls = $delta > 0 ? 'up' : ($delta < 0 ? 'down' : 'flat'); }
@endphp
<{{ $tag }} class="kpi {{ ! empty($alert) ? 'alert' : '' }}" @if(! empty($href)) href="{{ $href }}" @endif>
  <div class="kpi-top"><span class="kpi-label">{{ $label }}</span></div>
  <div class="kpi-main">
    <div class="kpi-value">{{ \App\Support\Charts::num($value) }}</div>
    @if(! empty($spark)){!! $spark !!}@endif
  </div>
  <div class="kpi-note">
    @if($delta !== null)
      <span class="delta {{ $cls }}"><x-admin.icon :name="$delta > 0 ? 'up' : ($delta < 0 ? 'down' : 'minus')" class="icon icon-sm" />{{ $delta > 0 ? '+' : '' }}{{ \App\Support\Charts::num($delta) }}</span> {{ $deltaNote ?? '' }}
    @else
      {{ $note ?? '' }}
    @endif
  </div>
</{{ $tag }}>
