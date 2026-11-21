{{-- Batang tersegmen tipis + daftar angka (satu keseluruhan dibagi beberapa bagian). Daftar = padanan tabelnya. --}}
@php
  $total = array_sum(array_column($parts, 'value'));
  $summary = collect($parts)->map(fn ($p) => $p['label'].' '.$p['value'])->implode(', ');
  $tipRows = collect($parts)->map(fn ($p) => ['name' => $p['label'], 'value' => \App\Support\Charts::num($p['value']), 'color' => $p['color']])->all();
@endphp
@if($total > 0)
  <div class="seg-bar" role="img" tabindex="0" aria-label="{{ $title }}: {{ $summary }}"
       data-tip="{{ \App\Support\Charts::tip(['title' => $title.' · total '.\App\Support\Charts::num($total), 'rows' => $tipRows]) }}">
    @foreach($parts as $p)
      @if($p['value'] > 0)<span style="flex: {{ $p['value'] }} 1 0; --c: {{ $p['color'] }}"></span>@endif
    @endforeach
  </div>
@else
  <div class="seg-bar empty-bar" role="img" aria-label="{{ $title }}: belum ada data"></div>
@endif
<ul class="stat-list">
  @foreach($parts as $p)
    <li>
      <span class="swatch" style="background: {{ $p['color'] }}"></span>
      <span class="name">{{ $p['label'] }}</span>
      <span class="val">{{ \App\Support\Charts::num($p['value']) }}</span>
      <span class="pct">{{ $total > 0 ? round($p['value'] / $total * 100) : 0 }}%</span>
    </li>
  @endforeach
</ul>
