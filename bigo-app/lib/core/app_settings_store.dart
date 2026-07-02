import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:path_provider/path_provider.dart';

class AppSettingsStore extends ChangeNotifier {
  AppSettingsStore._();

  static final AppSettingsStore instance = AppSettingsStore._();
  static const String _settingsFileName = 'bigo_settings.json';

  bool autoNextOnCorrect = true;
  bool memorizeMode = false;
  bool _restored = false;

  Future<void> restore() async {
    if (_restored) {
      return;
    }
    _restored = true;

    try {
      final File file = await _settingsFile();
      if (!await file.exists()) {
        return;
      }
      final dynamic decoded = jsonDecode(await file.readAsString());
      if (decoded is! Map<String, dynamic>) {
        await file.delete();
        return;
      }
      final dynamic storedAutoNext = decoded['autoNextOnCorrect'];
      if (storedAutoNext is bool) {
        autoNextOnCorrect = storedAutoNext;
      }
      final dynamic storedMemorizeMode = decoded['memorizeMode'];
      if (storedMemorizeMode is bool) {
        memorizeMode = storedMemorizeMode;
      }
      notifyListeners();
    } catch (_) {
      autoNextOnCorrect = true;
      memorizeMode = false;
    }
  }

  Future<void> updateAutoNextOnCorrect(bool value) async {
    autoNextOnCorrect = value;
    notifyListeners();
    try {
      await _save();
    } catch (_) {
      // 设置持久化失败不阻断当前操作，内存值仍然生效。
    }
  }

  Future<void> updateMemorizeMode(bool value) async {
    memorizeMode = value;
    notifyListeners();
    try {
      await _save();
    } catch (_) {
      // 设置持久化失败不阻断当前操作，内存值仍然生效。
    }
  }

  Future<void> _save() async {
    final File file = await _settingsFile();
    await file.writeAsString(
      jsonEncode(<String, dynamic>{
        'autoNextOnCorrect': autoNextOnCorrect,
        'memorizeMode': memorizeMode,
      }),
      flush: true,
    );
  }

  Future<File> _settingsFile() async {
    final Directory dir = await getApplicationSupportDirectory();
    return File('${dir.path}${Platform.pathSeparator}$_settingsFileName');
  }
}
