<?php

namespace Tests\Unit;

use App\Support\Charts;
use PHPUnit\Framework\TestCase;

class ChartsTest extends TestCase
{
    public function test_num_uses_indonesian_thousand_separator(): void
    {
        $this->assertSame('1.234', Charts::num(1234));
        $this->assertSame('0', Charts::num(0));
    }

    public function test_nice_scale_gives_round_integer_ticks(): void
    {
        $this->assertSame([1, 1], Charts::niceScale(0));   // tanpa data: sumbu tetap valid
        $this->assertSame([1, 2], Charts::niceScale(2));
        $this->assertSame([5, 10], Charts::niceScale(10));
        $this->assertSame([10, 40], Charts::niceScale(37));
        $this->assertSame([500, 1500], Charts::niceScale(1234));
    }

    private function points(array $values): array
    {
        return array_map(fn ($v, $i) => ['label' => 'H'.$i, 'title' => 'Hari ke-'.$i, 'value' => $v], $values, array_keys($values));
    }

    public function test_area_chart_follows_mark_specs(): void
    {
        $svg = (string) Charts::area($this->points([0, 3, 5, 2]), '#4A1D6B', 'Warga baru', 'Grafik uji');

        $this->assertStringContainsString('stroke-width="2"', $svg);          // garis 2px
        $this->assertStringContainsString('fill-opacity="0.10"', $svg);       // area ~10%
        $this->assertStringContainsString('stroke="#fff" stroke-width="2"', $svg); // cincin 2px warna permukaan
        $this->assertSame(4, substr_count($svg, 'class="hit"'));              // satu kolom sentuh per titik
        $this->assertStringContainsString('role="img"', $svg);
        $this->assertStringContainsString('aria-label="Grafik uji"', $svg);
        $this->assertStringNotContainsString('stroke-dasharray', $svg);       // gridline solid, tidak putus-putus
    }

    public function test_area_chart_tooltip_carries_the_value_and_date(): void
    {
        $svg = (string) Charts::area($this->points([1, 7]), '#6E1423', 'Pengajuan', 'x');
        $this->assertStringContainsString('Hari ke-1', html_entity_decode($svg));
        $this->assertStringContainsString('Pengajuan', html_entity_decode($svg));
    }

    public function test_area_chart_with_no_data_says_so(): void
    {
        $svg = (string) Charts::area($this->points([0, 0, 0]), '#4A1D6B', 'Warga baru', 'x');
        $this->assertStringContainsString('Belum ada data pada rentang ini', $svg);
    }

    public function test_labels_from_data_are_escaped(): void
    {
        $evil = '"><script>alert(1)</script>';
        $svg = (string) Charts::area([['label' => $evil, 'title' => $evil, 'value' => 2], ['label' => 'b', 'title' => 'b', 'value' => 1]], '#4A1D6B', $evil, $evil);

        $this->assertStringNotContainsString('<script>', $svg);
        $this->assertStringContainsString('&lt;script&gt;', $svg);
    }

    public function test_sparkline_needs_two_points_and_ends_with_a_dot(): void
    {
        $this->assertSame('', (string) Charts::sparkline([5], '#4A1D6B'));
        $svg = (string) Charts::sparkline([1, 4, 2, 6], '#4A1D6B');
        $this->assertStringContainsString('<circle', $svg);
        $this->assertStringContainsString('aria-hidden="true"', $svg);        // hiasan; angkanya ada di kartu
    }
}
