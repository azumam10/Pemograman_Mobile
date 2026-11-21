import 'package:desaku/core/models.dart';
import 'package:desaku/features/news/news_page.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('NewsItem.fromJson membaca gambar yang diunggah pegawai desa', () {
    final n = NewsItem.fromJson({
      'id': 7,
      'title': 'Kerja Bakti',
      'body': 'Paragraf satu.\nParagraf dua.',
      'category': 'pengumuman',
      'image_url': 'http://localhost:8000/storage/news/abc.png',
      'published_at': '2026-11-21T08:00:00+07:00',
      'author': 'Admin Desa Sukamaju',
    });
    expect(n.id, '7'); // id dari server berupa angka, di aplikasi String
    expect(n.category, NewsCategory.pengumuman);
    expect(n.imageUrl, 'http://localhost:8000/storage/news/abc.png');
    expect(n.excerpt, 'Paragraf satu.');
    expect(n.categoryLabel, 'Pengumuman');
  });

  test('NewsItem.fromJson: berita tanpa gambar dan tanpa penulis', () {
    final n = NewsItem.fromJson({
      'id': 1,
      'title': 'Jadwal Imunisasi',
      'body': 'Isi.',
      'category': 'berita',
      'image_url': null,
      'published_at': '2026-11-20T09:00:00+07:00',
      'author': null,
    });
    expect(n.imageUrl, isNull);
    expect(n.category, NewsCategory.berita);
    expect(n.author, 'Admin Desa');
  });

  // cacheWidth membungkus provider gambar dengan ResizeImage: buka dulu pembungkusnya.
  ImageProvider unwrap(ImageProvider p) => p is ResizeImage ? p.imageProvider : p;

  Future<void> pumpCard(WidgetTester tester, NewsItem item) => tester.pumpWidget(
    MaterialApp(home: Scaffold(body: SingleChildScrollView(child: NewsCard(item: item)))),
  );

  NewsItem item({String? imageUrl}) => NewsItem(
    id: '1',
    title: 'Judul',
    body: 'Isi',
    category: NewsCategory.berita,
    date: DateTime(2026, 11, 20),
    author: 'Admin',
    imageUrl: imageUrl,
  );

  testWidgets('Kartu berita menampilkan gambar dari server bila ada', (tester) async {
    const url = 'http://localhost:8000/storage/news/abc.png';
    await pumpCard(tester, item(imageUrl: url));
    expect(
      find.byWidgetPredicate((w) {
        if (w is! Image) return false;
        final p = unwrap(w.image);
        return p is NetworkImage && p.url == url;
      }),
      findsOneWidget,
    );
  });

  testWidgets('Kartu berita tanpa gambar memakai motif batik, bukan jaringan', (tester) async {
    await pumpCard(tester, item());
    expect(find.byWidgetPredicate((w) => w is Image && unwrap(w.image) is NetworkImage), findsNothing);
    expect(find.byWidgetPredicate((w) => w is Image && unwrap(w.image) is AssetImage), findsOneWidget); // motif batik
  });
}
