<?php

namespace App\Support;

use Illuminate\Support\HtmlString;

/**
 * Grafik berupa SVG murni yang dibuat di server: tanpa pustaka JavaScript, tetap jalan bila
 * internet desa lambat, dan bisa dicetak. Interaksi (tooltip, crosshair, keyboard) ada di public/js/admin.js.
 *
 * Spesifikasi tanda mengikuti panduan visualisasi data: garis 2px, area ~10%, penanda dengan
 * cincin 2px warna permukaan, gridline hairline solid, label hanya pada titik akhir.
 */
final class Charts
{
    public static function num(int|float $n): string
    {
        return number_format($n, 0, ',', '.');
    }

    /** Angka tanpa locale, aman untuk atribut SVG. */
    private static function f(float $v): string
    {
        return rtrim(rtrim(number_format($v, 2, '.', ''), '0'), '.') ?: '0';
    }

    /** Data tooltip sebagai atribut HTML yang aman (dibaca JS dengan JSON.parse lalu textContent). */
    public static function tip(array $data): string
    {
        return e(json_encode($data, JSON_UNESCAPED_UNICODE));
    }

    /**
     * Langkah sumbu-y yang "bulat" (1, 2, 5, 10, ...) untuk bilangan cacah.
     *
     * @return array{0: int, 1: int} [langkah, batas atas]
     */
    public static function niceScale(int|float $max): array
    {
        $max = max(1, $max);
        $raw = $max / 4;
        $pow = 10 ** floor(log10($raw));
        $step = 1;
        foreach ([1, 2, 5, 10] as $m) {
            $step = $m * $pow;
            if ($step >= $raw) {
                break;
            }
        }
        $step = max(1, (int) ceil($step));

        return [$step, (int) (ceil($max / $step) * $step)];
    }

    /**
     * Grafik garis dengan area tipis, satu seri.
     *
     * @param  array<int, array{label: string, title: string, value: int|float}>  $points
     */
    public static function area(array $points, string $color, string $seriesName, string $ariaLabel): HtmlString
    {
        $n = count($points);
        $W = 520; $H = 220; $L = 34; $R = 14; $T = 22; $B = 26;
        $pw = $W - $L - $R;
        $ph = $H - $T - $B;
        $values = array_map(fn ($p) => (float) $p['value'], $points);
        $max = $values ? max($values) : 0;
        [$step, $top] = self::niceScale($max);

        $x = fn (int $i): float => $n > 1 ? $L + $pw * $i / ($n - 1) : $L + $pw / 2;
        $y = fn (float $v): float => $T + $ph - ($v / $top) * $ph;

        $svg = '<svg class="chart" viewBox="0 0 '.$W.' '.$H.'" role="img" tabindex="0" data-chart="line" aria-label="'.e($ariaLabel).'">';

        // gridline hairline (solid) + label sumbu-y
        for ($t = 0; $t <= $top; $t += $step) {
            $gy = self::f($y($t));
            $svg .= '<line class="'.($t === 0 ? 'axis-line' : 'grid-line').'" x1="'.$L.'" x2="'.($W - $R).'" y1="'.$gy.'" y2="'.$gy.'"/>';
            $svg .= '<text class="ax" x="'.($L - 8).'" y="'.self::f($y($t) + 4).'" text-anchor="end">'.self::num($t).'</text>';
        }

        // label sumbu-x: sekitar 6 saja
        $every = max(1, (int) ceil($n / 6));
        foreach ($points as $i => $p) {
            if ($i % $every !== 0) {
                continue;
            }
            $anchor = $i === 0 ? 'start' : 'middle';
            $svg .= '<text class="ax" x="'.self::f($x($i)).'" y="'.($H - 8).'" text-anchor="'.$anchor.'">'.e($p['label']).'</text>';
        }

        if ($n > 0) {
            $line = '';
            foreach ($values as $i => $v) {
                $line .= ($i === 0 ? 'M' : ' L').self::f($x($i)).','.self::f($y($v));
            }
            $base = self::f($y(0));
            $area = $line.' L'.self::f($x($n - 1)).','.$base.' L'.self::f($x(0)).','.$base.' Z';
            $svg .= '<path d="'.$area.'" fill="'.e($color).'" fill-opacity="0.10"/>';
            $svg .= '<path d="'.$line.'" fill="none" stroke="'.e($color).'" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>';

            // titik akhir + nilainya (satu-satunya label langsung)
            $ex = $x($n - 1);
            $ey = $y($values[$n - 1]);
            $svg .= '<circle cx="'.self::f($ex).'" cy="'.self::f($ey).'" r="4" fill="'.e($color).'" stroke="#fff" stroke-width="2"/>';
            $svg .= '<text class="val" x="'.self::f($ex).'" y="'.self::f(max(12.0, $ey - 12)).'" text-anchor="end">'.self::num($values[$n - 1]).'</text>';

            if (array_sum($values) == 0) {
                $svg .= '<text class="ax" x="'.self::f($L + $pw / 2).'" y="'.self::f($T + $ph / 2 - 6).'" text-anchor="middle">Belum ada data pada rentang ini</text>';
            }
        }

        // crosshair + titik sorot (digerakkan JS)
        $svg .= '<line class="crosshair" x1="0" x2="0" y1="'.$T.'" y2="'.($T + $ph).'"/>';
        $svg .= '<circle class="hover-dot" r="4" fill="'.e($color).'" stroke="#fff" stroke-width="2"/>';

        // area sentuh: kolom penuh (lebih besar dari tandanya)
        foreach ($points as $i => $p) {
            $x0 = $i === 0 ? $L : ($x($i - 1) + $x($i)) / 2;
            $x1 = $i === $n - 1 ? $W - $R : ($x($i) + $x($i + 1)) / 2;
            $svg .= '<rect class="hit" x="'.self::f($x0).'" y="'.$T.'" width="'.self::f($x1 - $x0).'" height="'.$ph.'"'
                .' data-x="'.self::f($x($i)).'" data-y="'.self::f($y($values[$i])).'"'
                .' data-tip="'.self::tip(['title' => $p['title'], 'rows' => [['name' => $seriesName, 'value' => self::num($values[$i]), 'color' => $color]]]).'"/>';
        }

        return new HtmlString($svg.'</svg>');
    }

    /**
     * Sparkline kecil untuk kartu statistik: garis 2px dan satu titik akhir.
     *
     * @param  array<int, int|float>  $values
     */
    public static function sparkline(array $values, string $color): HtmlString
    {
        $n = count($values);
        if ($n < 2) {
            return new HtmlString('');
        }
        $W = 96; $H = 32; $pad = 7;
        $max = max(1, ...$values);
        $line = '';
        foreach (array_values($values) as $i => $v) {
            $px = $pad + ($W - 2 * $pad) * $i / ($n - 1);
            $py = $H - $pad - ($H - 2 * $pad) * ($v / $max);
            $line .= ($i === 0 ? 'M' : ' L').self::f($px).','.self::f($py);
            $lx = $px; $ly = $py;
        }

        return new HtmlString('<svg class="spark" viewBox="0 0 '.$W.' '.$H.'" aria-hidden="true">'
            .'<path d="'.$line.'" fill="none" stroke="'.e($color).'" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>'
            .'<circle cx="'.self::f($lx).'" cy="'.self::f($ly).'" r="4" fill="'.e($color).'" stroke="#fff" stroke-width="2"/></svg>');
    }
}
