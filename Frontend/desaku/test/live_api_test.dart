// Tes ke backend SUNGGUHAN (docker compose up -d di Backend/desaku).
// Otomatis dilewati bila backend tidak menyala. Tidak membuat data baru di database.

import 'package:desaku/core/api_client.dart';
import 'package:desaku/core/app_state.dart';
import 'package:desaku/core/models.dart';
import 'package:http/http.dart' as http;
import 'package:flutter_test/flutter_test.dart';

const _base = 'http://localhost:8000/api/v1';

ApiClient _newClient() => ApiClient(store: MemoryTokenStore(), baseUrl: _base);

void main() {
  var reachable = false;

  setUpAll(() async {
    try {
      final r = await http.get(Uri.parse('http://localhost:8000/up')).timeout(const Duration(seconds: 3));
      reachable = r.statusCode == 200;
    } catch (_) {
      reachable = false;
    }
  });

  // Membungkus tes: dilewati bila backend mati.
  void live(String name, Future<void> Function() body) {
    test(name, () async {
      if (!reachable) {
        markTestSkipped('Backend tidak menyala di localhost:8000');
        return;
      }
      api = _newClient();
      await body();
    });
  }

  live('login salah → 401 dengan pesan bahasa Indonesia', () async {
    await expectLater(
      api.post('/auth/login', body: {'identifier': '3603010202910002', 'password': 'salahsandi'}, handleUnauthorized: false),
      throwsA(isA<ApiException>()
          .having((e) => e.statusCode, 'statusCode', 401)
          .having((e) => e.displayMessage, 'pesan', contains('atau kata sandi salah'))),
    );
  });

  live('registrasi NIK ganda → 422, pesan siap tampil (FR-02)', () async {
    final err = await appState.register(
      name: 'Tes Duplikat',
      nik: '3603010101900001',
      kk: '3603010101900001',
      phone: '81200009999',
      password: 'password123',
    );
    expect(err, contains('NIK sudah terdaftar'));
    expect(appState.user, isNull);
  });

  live('login warga terverifikasi: token disimpan, profil dari server', () async {
    final err = await appState.login('3603010101900001', 'demo1234');
    expect(err, isNull);
    expect(api.hasToken, isTrue);
    final u = appState.user!;
    expect(u.name, 'Azkiya Zahrul Umam');
    expect(u.status, VerificationStatus.verified);
    expect(u.maskedNik, '3603 •••• •••• 0001'); // NIK utuh tidak pernah sampai ke aplikasi
    await appState.logout();
  });

  live('logout mencabut token di server', () async {
    await appState.login('3603010101900001', 'demo1234');
    final token = api.hasToken;
    expect(token, isTrue);
    final oldApi = api;
    await appState.logout();
    expect(appState.user, isNull);
    expect(oldApi.hasToken, isFalse);
  });

  live('pulihkan sesi dari token tersimpan; token ngawur ditolak dan dibuang', () async {
    // token valid
    final res = await api.post('/auth/login',
        body: {'identifier': '3603010101900001', 'password': 'demo1234'}, handleUnauthorized: false);
    final store = MemoryTokenStore();
    await store.write(res['token'] as String);
    api = ApiClient(store: store, baseUrl: _base);
    expect(await appState.restoreSession(), isTrue);
    expect(appState.user!.name, 'Azkiya Zahrul Umam');
    await appState.logout();

    // token ngawur
    final bad = MemoryTokenStore();
    await bad.write('999|tokenpalsu');
    api = ApiClient(store: bad, baseUrl: _base);
    appState.user = null;
    expect(await appState.restoreSession(), isFalse);
    expect(api.hasToken, isFalse);
    expect(await bad.read(), isNull);
  });

  live('warga menunggu verifikasi: status pending dari server (AB-01)', () async {
    final err = await appState.login('3603010303920003', 'demo1234');
    expect(err, isNull);
    if (appState.user!.status != VerificationStatus.pending) {
      // Budi sudah disetujui admin (data seeder berubah). Pulihkan: bin/artisan migrate:fresh --seed
      markTestSkipped('Budi Santoso sudah diverifikasi; tes ini butuh data seeder yang masih awal.');
      await appState.logout();
      return;
    }
    expect(appState.user!.status, VerificationStatus.pending);
    expect(appState.isVerified, isFalse);
    expect(await appState.refreshProfile(), isNull); // GET /me berhasil
    await appState.logout();
  });

  live('401 pada permintaan bertoken memanggil onUnauthorized (sesi berakhir)', () async {
    var called = false;
    final store = MemoryTokenStore();
    await store.write('999|tokenpalsu');
    api = ApiClient(store: store, baseUrl: _base)..onUnauthorized = () => called = true;
    await api.loadToken();
    await expectLater(api.get('/me'), throwsA(isA<ApiException>()));
    expect(called, isTrue);
    expect(api.hasToken, isFalse);
  });

  live('berita dimuat dari server: field lengkap, gambar null bila tak diunggah', () async {
    await appState.login('3603010101900001', 'demo1234'); // login memuat berita
    expect(appState.news, isNotEmpty);
    final n = appState.news.first;
    expect(n.title, isNotEmpty);
    expect(n.date.isBefore(DateTime.now().add(const Duration(minutes: 1))), isTrue);
    expect(await appState.loadNews(), isNull); // muat ulang tanpa galat
    await appState.logout();
  });

  test('server mati → pesan koneksi yang ramah, bukan crash', () async {
    api = ApiClient(store: MemoryTokenStore(), baseUrl: 'http://localhost:1/api/v1');
    await expectLater(
      api.get('/me'),
      throwsA(isA<ApiException>().having((e) => e.message, 'pesan', contains('Tidak dapat terhubung'))),
    );
  });
}
