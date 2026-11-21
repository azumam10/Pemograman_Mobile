import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import 'core/api_client.dart';
import 'core/app_state.dart';
import 'core/app_theme.dart';
import 'features/auth/login_page.dart';
import 'features/auth/splash_page.dart';
import 'widgets/form_widgets.dart';

/// Dipakai untuk berpindah layar dari luar widget (mis. saat sesi berakhir).
final navigatorKey = GlobalKey<NavigatorState>();

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  SystemChrome.setPreferredOrientations([DeviceOrientation.portraitUp]);

  // Server menolak token (dicabut/kedaluwarsa): kembali ke login dengan pesan.
  api.onUnauthorized = () {
    appState.sessionExpired();
    navigatorKey.currentState?.pushAndRemoveUntil(
      MaterialPageRoute(builder: (_) => const LoginPage()),
      (_) => false,
    );
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final context = navigatorKey.currentContext;
      if (context != null) showInfo(context, 'Sesi Anda berakhir. Silakan masuk kembali.');
    });
  };

  runApp(const DesaKuApp());
}

class DesaKuApp extends StatelessWidget {
  const DesaKuApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'DesaKu',
      navigatorKey: navigatorKey,
      debugShowCheckedModeBanner: false,
      theme: buildTheme(),
      home: const SplashPage(),
    );
  }
}
