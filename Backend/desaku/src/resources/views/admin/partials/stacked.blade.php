{{-- Batang horizontal bertumpuk per baris (mis. per program), segmen = status. Legenda selalu tampil (>= 2 seri). --}}
@php
  $max = max(1, collect($rows)->max('total') ?? 1);
@endphp
@if(empty($rows))
  <div class="empty"><x-admin.icon name="inbox" /><div>Belum ada program bantuan.</div></div>
@else
  <div class="hbars">
    @foreach($rows as $r)
      @php
        $tipRows = collect($r['segments'])->map(fn ($s) => ['name' => $s['label'], 'value' => \App\Support\Charts::num($s['value']), 'color' => $s['color']])->all();
        $pct = $r['total'] > 0 ? max(4, round($r['total'] / $max * 100)) : 0;
      @endphp
      <div class="hbar-row" tabindex="0" data-tip="{{ \App\Support\Charts::tip(['title' => $r['label'].' · total '.\App\Support\Charts::num($r['total']), 'rows' => $tipRows]) }}"
           aria-label="{{ $r['label'] }}: total {{ $r['total'] }} pengajuan">
        <div class="hbar-label">{{ $r['label'] }}</div>
        <div class="hbar-track">
          <div class="hbar" style="width: {{ $pct }}%">
            @foreach($r['segments'] as $s)
              @if($s['value'] > 0)<span style="flex: {{ $s['value'] }} 1 0; --c: {{ $s['color'] }}"></span>@endif
            @endforeach
          </div>
        </div>
        <div class="hbar-total">{{ \App\Support\Charts::num($r['total']) }}</div>
      </div>
    @endforeach
  </div>
  <div class="legend" aria-label="Keterangan warna">
    @foreach($rows[0]['segments'] as $s)
      <span class="legend-item"><span class="swatch" style="background: {{ $s['color'] }}"></span>{{ $s['label'] }}</span>
    @endforeach
  </div>
  @include('admin.partials.tableview', [
    'headers' => array_merge(['Program'], array_column($rows[0]['segments'], 'label'), ['Total']),
    'tableRows' => collect($rows)->map(fn ($r) => array_merge([$r['label']], array_column($r['segments'], 'value'), [$r['total']]))->all(),
  ])
@endif
