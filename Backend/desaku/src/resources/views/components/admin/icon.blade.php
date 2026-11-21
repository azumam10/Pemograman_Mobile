@props(['name'])
@php
// Ikon bergaya garis (stroke) 24x24, digambar sendiri agar tidak butuh pustaka eksternal.
$paths = [
  'dashboard' => 'M4 4h7v9H4z M13 4h7v5h-7z M13 11h7v9h-7z M4 15h7v5H4z',
  'users'     => 'M16 20v-1.5a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4V20 M9.5 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7z M21 20v-1.5a4 4 0 0 0-3-3.87 M15.5 4.2a3.5 3.5 0 0 1 0 6.6',
  'file'      => 'M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z M14 3v5h5 M9 13h6 M9 17h6',
  'heart'     => 'M12 20.5 4.2 12.8a5 5 0 0 1 7.1-7.1l.7.7.7-.7a5 5 0 0 1 7.1 7.1z',
  'calendar'  => 'M4 6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v13a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z M16 2.5V6 M8 2.5V6 M4 10h16',
  'news'      => 'M4 5a1 1 0 0 1 1-1h12a1 1 0 0 1 1 1v14a2 2 0 0 0 2 2H6a2 2 0 0 1-2-2z M18 9h2a1 1 0 0 1 1 1v9a2 2 0 0 1-2 2 M8 8h6 M8 12h6 M8 16h4',
  'shield'    => 'M12 3 4.5 6v5.5c0 4.5 3 8 7.5 9.5 4.5-1.5 7.5-5 7.5-9.5V6z M9 12l2.2 2.2L15.5 10',
  'clock'     => 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z M12 7v5l3.2 2',
  'logout'    => 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4 M16 17l5-5-5-5 M21 12H9',
  'menu'      => 'M4 6h16 M4 12h16 M4 18h16',
  'plus'      => 'M12 5v14 M5 12h14',
  'arrow-left'  => 'M19 12H5 M11 6l-6 6 6 6',
  'arrow-right' => 'M5 12h14 M13 6l6 6-6 6',
  'check'     => 'M5 12.5l4.5 4.5L19 7.5',
  'check-circle' => 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z M8 12.2l2.7 2.7L16 9.6',
  'x'         => 'M6 6l12 12 M18 6 6 18',
  'alert'     => 'M12 3.5 2.5 20h19z M12 10v4.5 M12 17.5v.01',
  'info'      => 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z M12 11v5 M12 8v.01',
  'up'        => 'M7 14l5-5 5 5',
  'down'      => 'M7 10l5 5 5-5',
  'minus'     => 'M5 12h14',
  'search'    => 'M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14z M21 21l-4.3-4.3',
  'eye'       => 'M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z',
  'bank'      => 'M12 3 3 8.5h18z M5.5 10.5V18 M10 10.5V18 M14 10.5V18 M18.5 10.5V18 M3 21h18',
  'chart'     => 'M4 20V10 M10 20V4 M16 20v-8 M22 20H2',
  'user-check'=> 'M15 20v-1.5a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4V20 M8.5 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7z M16 11l2 2 4-4',
  'inbox'     => 'M3 13l3-8h12l3 8 M3 13v6a1 1 0 0 0 1 1h16a1 1 0 0 0 1-1v-6 M3 13h5l1 2h6l1-2h5',
  'edit'      => 'M4 20h4L19.5 8.5a2.1 2.1 0 0 0-3-3L5 17z M14 7l3 3',
  'trash'     => 'M4 7h16 M9 7V4h6v3 M6 7l1 13h10l1-13 M10 11v6 M14 11v6',
];
@endphp
<svg {{ $attributes->merge(['class' => 'icon']) }} viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="{{ $paths[$name] ?? $paths['info'] }}"/></svg>
