import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

/// Alamat API backend.
///
/// Bisa diganti saat menjalankan tanpa mengubah kode, misalnya untuk HP asli:
///   flutter run --dart-define=API_BASE_URL=http://192.168.1.5:8000/api/v1
String defaultBaseUrl() {
  const fromEnv = String.fromEnvironment('API_BASE_URL');
  if (fromEnv.isNotEmpty) return fromEnv;
  // Emulator Android: 10.0.2.2 berarti "komputer tempat emulator berjalan".
  if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
    return 'http://10.0.2.2:8000/api/v1';
  }
  // Chrome dan desktop berjalan di komputer yang sama dengan backend.
  return 'http://localhost:8000/api/v1';
}

/// Kegagalan saat memanggil API. [message] sudah berbahasa Indonesia dan siap ditampilkan.
class ApiException implements Exception {
  ApiException(this.message, {this.statusCode, this.errors = const {}});

  final String message;
  final int? statusCode;

  /// Galat validasi per kolom (status 422): `{"nik": ["NIK sudah terdaftar ..."]}`.
  final Map<String, List<String>> errors;

  bool get isUnauthorized => statusCode == 401;

  /// Teks untuk pengguna: semua galat validasi bila ada, selain itu pesan umum.
  String get displayMessage {
    final all = errors.values.expand((e) => e).toSet();
    return all.isEmpty ? message : all.join('\n');
  }

  factory ApiException.fromResponse(int status, Map<String, dynamic> json) {
    final errors = <String, List<String>>{};
    final raw = json['errors'];
    if (raw is Map) {
      raw.forEach((k, v) {
        if (v is List) errors['$k'] = v.map((e) => '$e').toList();
      });
    }
    final message = switch (status) {
      429 => 'Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.',
      >= 500 => 'Terjadi gangguan pada server. Coba lagi nanti.',
      _ => (json['message'] as String?) ?? 'Terjadi kesalahan (kode $status).',
    };
    return ApiException(message, statusCode: status, errors: errors);
  }

  @override
  String toString() => message;
}

/// Tempat menyimpan token login di perangkat.
abstract class TokenStore {
  Future<String?> read();
  Future<void> write(String token);
  Future<void> clear();
}

/// Penyimpanan aman: Keychain/Keystore di HP, penyimpanan terenkripsi di web.
class SecureTokenStore implements TokenStore {
  static const _key = 'auth_token';
  final _storage = const FlutterSecureStorage();

  @override
  Future<String?> read() async {
    try {
      return await _storage.read(key: _key);
    } catch (_) {
      return null; // penyimpanan tak tersedia: anggap belum login
    }
  }

  @override
  Future<void> write(String token) async {
    try {
      await _storage.write(key: _key, value: token);
    } catch (_) {
      // gagal menyimpan: sesi tetap jalan, hanya tidak bertahan setelah aplikasi ditutup
    }
  }

  @override
  Future<void> clear() async {
    try {
      await _storage.delete(key: _key);
    } catch (_) {}
  }
}

/// Penyimpanan di memori, untuk tes.
class MemoryTokenStore implements TokenStore {
  String? _token;

  @override
  Future<String?> read() async => _token;

  @override
  Future<void> write(String token) async => _token = token;

  @override
  Future<void> clear() async => _token = null;
}

/// Klien HTTP untuk backend DesaKu. Menambahkan header, membawa token,
/// dan mengubah semua kegagalan menjadi [ApiException].
class ApiClient {
  ApiClient({http.Client? client, TokenStore? store, String? baseUrl})
    : _http = client ?? http.Client(),
      _store = store ?? SecureTokenStore(),
      baseUrl = baseUrl ?? defaultBaseUrl();

  final http.Client _http;
  final TokenStore _store;
  final String baseUrl;
  String? _token;

  /// Dipanggil bila server menolak token yang sedang dipakai (kedaluwarsa/dicabut).
  VoidCallback? onUnauthorized;

  bool get hasToken => _token != null;

  Future<void> loadToken() async => _token = await _store.read();

  Future<void> setToken(String token) async {
    _token = token;
    await _store.write(token);
  }

  Future<void> clearToken() async {
    _token = null;
    await _store.clear();
  }

  /// [handleUnauthorized] = false untuk panggilan yang gagal-401 nya sudah ditangani sendiri
  /// (login salah kata sandi juga 401, bukan "sesi berakhir").
  Future<Map<String, dynamic>> get(String path, {bool handleUnauthorized = true}) =>
      _send('GET', path, handleUnauthorized: handleUnauthorized);

  Future<Map<String, dynamic>> post(
    String path, {
    Map<String, dynamic>? body,
    bool handleUnauthorized = true,
  }) => _send('POST', path, body: body, handleUnauthorized: handleUnauthorized);

  Future<Map<String, dynamic>> patch(
    String path, {
    Map<String, dynamic>? body,
    bool handleUnauthorized = true,
  }) => _send('PATCH', path, body: body, handleUnauthorized: handleUnauthorized);

  Future<Map<String, dynamic>> delete(String path, {bool handleUnauthorized = true}) =>
      _send('DELETE', path, handleUnauthorized: handleUnauthorized);

  Future<Map<String, dynamic>> _send(
    String method,
    String path, {
    Map<String, dynamic>? body,
    required bool handleUnauthorized,
  }) async {
    final sentToken = _token;
    final request = http.Request(method, Uri.parse('$baseUrl$path'))
      ..headers['Accept'] = 'application/json';
    if (sentToken != null) request.headers['Authorization'] = 'Bearer $sentToken';
    if (body != null) {
      request.headers['Content-Type'] = 'application/json';
      request.body = jsonEncode(body);
    }

    final http.Response res;
    try {
      final streamed = await _http.send(request).timeout(const Duration(seconds: 20));
      res = await http.Response.fromStream(streamed);
    } on TimeoutException {
      throw ApiException('Server tidak merespons. Coba lagi sebentar.');
    } catch (_) {
      throw ApiException('Tidak dapat terhubung ke server. Periksa koneksi internet Anda.');
    }

    // utf8.decode eksplisit: server tidak mengirim charset, sehingga res.body akan salah baca (latin1).
    var json = <String, dynamic>{};
    if (res.bodyBytes.isNotEmpty) {
      try {
        final decoded = jsonDecode(utf8.decode(res.bodyBytes));
        if (decoded is Map<String, dynamic>) json = decoded;
      } catch (_) {}
    }

    if (res.statusCode >= 200 && res.statusCode < 300) return json;

    if (res.statusCode == 401 && sentToken != null && handleUnauthorized) {
      await clearToken();
      onUnauthorized?.call();
    }
    throw ApiException.fromResponse(res.statusCode, json);
  }
}

/// Satu klien untuk seluruh aplikasi. Bisa diganti di tes.
ApiClient api = ApiClient();
