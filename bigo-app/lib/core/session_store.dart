import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:path_provider/path_provider.dart';

class SessionStore extends ChangeNotifier {
  SessionStore._();

  static final SessionStore instance = SessionStore._();
  static const String _sessionFileName = 'bigo_session.json';

  String? token;
  int? userId;
  bool _restored = false;

  bool get hasSession => token?.isNotEmpty == true && userId != null;

  Future<void> restore() async {
    if (_restored) {
      return;
    }
    _restored = true;

    try {
      final File file = await _sessionFile();
      if (!await file.exists()) {
        return;
      }
      final String raw = await file.readAsString();
      final dynamic decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) {
        await file.delete();
        return;
      }
      final String storedToken = (decoded['token'] ?? '').toString();
      final int? storedUserId = _asInt(decoded['userId']);
      if (storedToken.isEmpty || storedUserId == null || storedUserId <= 0) {
        await file.delete();
        return;
      }
      token = storedToken;
      userId = storedUserId;
      notifyListeners();
    } catch (_) {
      token = null;
      userId = null;
    }
  }

  Future<void> updateSession({required String token, required int userId}) async {
    this.token = token;
    this.userId = userId;
    notifyListeners();
    try {
      await _save();
    } catch (_) {
      // 本地写入失败时仍保留内存登录态，避免阻断登录流程。
    }
  }

  Future<void> clear() async {
    token = null;
    userId = null;
    notifyListeners();
    try {
      final File file = await _sessionFile();
      if (await file.exists()) {
        await file.delete();
      }
    } catch (_) {
      // 清理失败不阻塞退出登录
    }
  }

  Future<void> _save() async {
    final File file = await _sessionFile();
    await file.writeAsString(
      jsonEncode(<String, dynamic>{
        'token': token,
        'userId': userId,
      }),
      flush: true,
    );
  }

  Future<File> _sessionFile() async {
    final Directory dir = await getApplicationSupportDirectory();
    return File('${dir.path}${Platform.pathSeparator}$_sessionFileName');
  }

  int? _asInt(dynamic value) {
    if (value is int) {
      return value;
    }
    if (value is num) {
      return value.toInt();
    }
    return int.tryParse(value?.toString() ?? '');
  }
}
