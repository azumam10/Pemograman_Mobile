import 'package:flutter/material.dart';

import '../../core/app_state.dart';
import '../../core/app_theme.dart';
import '../../widgets/batik_widgets.dart';
import 'login_page.dart';

class SplashPage extends StatefulWidget {
  const SplashPage({super.key});

  @override
  State<SplashPage> createState() => _SplashPageState();
}

class _SplashPageState extends State<SplashPage> {
  @override
  void initState() {
    super.initState();
    _boot();
  }

  /// Splash tampil minimal 2,2 detik sambil memeriksa token yang tersimpan:
  /// masih berlaku → langsung ke beranda/verifikasi, selain itu → login.
  Future<void> _boot() async {
    final results = await Future.wait<Object?>([
      appState.restoreSession(),
      Future<void>.delayed(const Duration(milliseconds: 2200)),
    ]);
    if (!mounted) return;
    final restored = results.first == true && appState.user != null;
    final Widget next = restored ? homeScreenFor(appState.user!) : const LoginPage();
    Navigator.of(context).pushReplacement(
      PageRouteBuilder(
        transitionDuration: const Duration(milliseconds: 500),
        pageBuilder: (_, _, _) => next,
        transitionsBuilder: (_, a, _, child) =>
            FadeTransition(opacity: a, child: child),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: BatikBackground(
        asset: AppAssets.batik1,
        overlayOpacity: 0.72,
        child: SafeArea(
          child: SizedBox(
            width: double.infinity,
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Container(
                  width: 104,
                  height: 104,
                  decoration: BoxDecoration(
                    color: Colors.white.withValues(alpha: 0.12),
                    shape: BoxShape.circle,
                    border: Border.all(color: AppColors.gold, width: 2.2),
                  ),
                  child: const Icon(
                    Icons.account_balance_rounded,
                    size: 52,
                    color: AppColors.goldLight,
                  ),
                ),
                const SizedBox(height: 22),
                const Text(
                  'DesaKu',
                  style: TextStyle(
                    fontSize: 36,
                    fontWeight: FontWeight.w900,
                    color: Colors.white,
                    letterSpacing: 1,
                  ),
                ),
                const SizedBox(height: 6),
                const Text(
                  'Portal Layanan Warga Digital',
                  style: TextStyle(
                    fontSize: 16,
                    color: AppColors.goldLight,
                    letterSpacing: .6,
                  ),
                ),
                const SizedBox(height: 28),
                const SizedBox(width: 180, child: BatikDivider(height: 8)),
                const SizedBox(height: 28),
                const SizedBox(
                  width: 22,
                  height: 22,
                  child: CircularProgressIndicator(
                    strokeWidth: 2.4,
                    color: AppColors.gold,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
