import 'package:flutter/material.dart';

import '../../core/app_state.dart';
import '../../core/app_theme.dart';
import '../../core/formatters.dart';
import '../../widgets/batik_widgets.dart';
import '../../widgets/news_image.dart';
import '../../widgets/form_widgets.dart';

class NewsDetailPage extends StatelessWidget {
  const NewsDetailPage({super.key, required this.newsId});
  final String newsId;

  @override
  Widget build(BuildContext context) {
    final n = appState.news.where((e) => e.id == newsId).firstOrNull;
    if (n == null) {
      return Scaffold(
        appBar: desaAppBar('Detail Berita'),
        body: const Center(
          child: EmptyState(
            icon: Icons.newspaper_rounded,
            title: 'Berita tidak ditemukan',
            message: 'Berita ini mungkin sudah dihapus oleh admin desa.',
          ),
        ),
      );
    }
    return Scaffold(
      appBar: desaAppBar('Detail Berita'),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 32),
        children: [
          ClipRRect(
            borderRadius: BorderRadius.circular(20),
            child: SizedBox(
              height: n.imageUrl != null ? 210 : 150,
              width: double.infinity,
              child: NewsImage(item: n, cacheWidth: 900),
            ),
          ),
          const SizedBox(height: 14),
          Align(
            alignment: Alignment.centerLeft,
            child: StatusChip(label: n.categoryLabel, color: AppColors.maroon),
          ),
          const SizedBox(height: 10),
          Text(
            n.title,
            style: const TextStyle(
              fontSize: 22,
              fontWeight: FontWeight.w800,
              height: 1.3,
            ),
          ),
          const SizedBox(height: 8),
          IconLine(
            icon: Icons.calendar_today_rounded,
            text: fmtDateLong(n.date),
            color: AppColors.textMuted,
          ),
          IconLine(
            icon: Icons.person_outline_rounded,
            text: n.author,
            color: AppColors.textMuted,
          ),
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 12),
            child: BatikDivider(height: 6),
          ),
          Text(n.body, style: const TextStyle(fontSize: 17, height: 1.6)),
        ],
      ),
    );
  }
}
