import 'package:flutter/material.dart';

import '../core/app_theme.dart';
import '../core/models.dart';

/// Gambar berita: foto yang diunggah pegawai desa. Bila berita tidak punya gambar
/// (atau gagal dimuat), dipakai motif batik sebagai pengganti.
class NewsImage extends StatelessWidget {
  const NewsImage({super.key, required this.item, this.cacheWidth = 700});

  final NewsItem item;
  final int cacheWidth;

  Widget _batik() => Stack(
    fit: StackFit.expand,
    children: [
      Image.asset(
        item.category == NewsCategory.pengumuman ? AppAssets.batik1 : AppAssets.batik2,
        fit: BoxFit.cover,
        cacheWidth: cacheWidth,
      ),
      DecoratedBox(
        decoration: BoxDecoration(
          gradient: LinearGradient(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: [Colors.transparent, AppColors.purpleDark.withValues(alpha: 0.85)],
          ),
        ),
      ),
    ],
  );

  @override
  Widget build(BuildContext context) {
    final url = item.imageUrl;
    if (url == null || url.isEmpty) return _batik();
    return Image.network(
      url,
      fit: BoxFit.cover,
      width: double.infinity,
      height: double.infinity,
      cacheWidth: cacheWidth,
      loadingBuilder: (context, child, progress) => progress == null
          ? child
          : const ColoredBox(
              color: AppColors.purpleSoft,
              child: Center(
                child: SizedBox(
                  width: 26,
                  height: 26,
                  child: CircularProgressIndicator(strokeWidth: 2.5),
                ),
              ),
            ),
      errorBuilder: (context, error, stack) => _batik(),
    );
  }
}
