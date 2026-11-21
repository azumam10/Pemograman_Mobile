{{-- Padanan tabel untuk sebuah grafik (nilai tetap terbaca tanpa hover, juga untuk pembaca layar). --}}
<details class="tableview">
  <summary>Lihat sebagai tabel</summary>
  <table>
    <thead><tr>@foreach($headers as $i => $h)<th class="{{ $i > 0 ? 'num' : '' }}">{{ $h }}</th>@endforeach</tr></thead>
    <tbody>
      @foreach($tableRows as $row)
        <tr>@foreach($row as $i => $cell)<td class="{{ $i > 0 ? 'num' : '' }}">{{ is_numeric($cell) ? \App\Support\Charts::num($cell) : $cell }}</td>@endforeach</tr>
      @endforeach
    </tbody>
  </table>
</details>
