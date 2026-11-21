import 'dart:convert';

import 'package:desaku/core/api_client.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

/// Server palsu untuk tes widget: meniru jawaban backend DesaKu tanpa jaringan.
class FakeServer {
  Map<String, dynamic>? currentUser;

  static const demoNik = '3603010101900001';

  static String _mask(String v) =>
      v.length == 16 ? '${v.substring(0, 4)} •••• •••• ${v.substring(12)}' : v;

  http.Response _json(int code, Object body) => http.Response(
    jsonEncode(body),
    code,
    headers: {'content-type': 'application/json; charset=utf-8'},
  );

  Future<http.Response> handle(http.Request req) async {
    final path = req.url.path.replaceFirst('/api/v1', '');
    final body = req.body.isEmpty ? <String, dynamic>{} : jsonDecode(req.body) as Map<String, dynamic>;

    switch ('${req.method} $path') {
      case 'POST /auth/login':
        if (body['identifier'] == demoNik && body['password'] == 'demo1234') {
          currentUser = {
            'id': 3,
            'name': 'Azkiya Zahrul Umam',
            'nik_masked': _mask(demoNik),
            'kk_masked': _mask('3603010101900099'),
            'phone': '81234567890',
            'verification_status': 'verified',
            'reject_reason': null,
          };
          return _json(200, {'token': 'tok-demo', 'user': currentUser});
        }
        return _json(401, {'message': 'NIK / nomor HP atau kata sandi salah.'});

      case 'POST /auth/register':
        if (body['nik'] == demoNik) {
          const msg = 'NIK sudah terdaftar pada akun lain. Hubungi kantor desa bila ini kesalahan.';
          return _json(422, {'message': msg, 'errors': {'nik': [msg]}});
        }
        currentUser = {
          'id': 99,
          'name': body['name'],
          'nik_masked': _mask('${body['nik']}'),
          'kk_masked': _mask('${body['kk']}'),
          'phone': body['phone'],
          'verification_status': 'pending',
          'reject_reason': null,
        };
        return _json(201, {'token': 'tok-new', 'user': currentUser});

      case 'GET /me':
        return currentUser == null
            ? _json(401, {'message': 'Unauthenticated.'})
            : _json(200, {'data': currentUser});

      case 'POST /auth/logout':
        currentUser = null;
        return _json(200, {'message': 'Berhasil keluar.'});
    }
    return _json(404, {'message': 'Tidak ada: ${req.method} $path'});
  }
}

ApiClient fakeApi(FakeServer server) => ApiClient(
  client: MockClient(server.handle),
  store: MemoryTokenStore(),
  baseUrl: 'http://localhost:8000/api/v1',
);
