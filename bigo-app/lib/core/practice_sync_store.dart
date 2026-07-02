import 'dart:convert';
import 'dart:io';

import 'package:path_provider/path_provider.dart';

class PracticeSyncEntry {
  const PracticeSyncEntry({
    required this.bankId,
    required this.questionId,
    this.selectedOption,
    this.userAnswer,
    this.durationSeconds = 45,
  });

  final String bankId;
  final String questionId;
  final String? selectedOption;
  final String? userAnswer;
  final int durationSeconds;

  String get key => '$bankId:$questionId';

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'bankId': bankId,
      'questionId': questionId,
      'selectedOption': selectedOption,
      'userAnswer': userAnswer,
      'durationSeconds': durationSeconds,
    }..removeWhere((String key, dynamic value) => value == null);
  }

  static PracticeSyncEntry? fromJson(dynamic raw) {
    if (raw is! Map) {
      return null;
    }
    final String bankId = (raw['bankId'] ?? '').toString().trim();
    final String questionId = (raw['questionId'] ?? '').toString().trim();
    if (bankId.isEmpty || questionId.isEmpty) {
      return null;
    }
    final String selectedOption = (raw['selectedOption'] ?? '')
        .toString()
        .trim();
    final String userAnswer = (raw['userAnswer'] ?? '').toString().trim();
    if (selectedOption.isEmpty && userAnswer.isEmpty) {
      return null;
    }
    return PracticeSyncEntry(
      bankId: bankId,
      questionId: questionId,
      selectedOption: selectedOption.isEmpty ? null : selectedOption,
      userAnswer: userAnswer.isEmpty ? null : userAnswer,
      durationSeconds: _asInt(raw['durationSeconds']) ?? 45,
    );
  }

  static int? _asInt(dynamic value) {
    if (value is int) {
      return value;
    }
    if (value is num) {
      return value.toInt();
    }
    return int.tryParse(value?.toString() ?? '');
  }
}

class PracticeSyncStore {
  PracticeSyncStore._();

  static final PracticeSyncStore instance = PracticeSyncStore._();
  static const String _fileName = 'bigo_practice_sync_queue.json';

  final Map<String, PracticeSyncEntry> _entries = <String, PracticeSyncEntry>{};
  bool _restored = false;

  List<PracticeSyncEntry> get entries =>
      List<PracticeSyncEntry>.unmodifiable(_entries.values);

  Future<void> restore() async {
    if (_restored) {
      return;
    }
    _restored = true;

    try {
      final File file = await _queueFile();
      if (!await file.exists()) {
        return;
      }
      final dynamic decoded = jsonDecode(await file.readAsString());
      if (decoded is! List) {
        await file.delete();
        return;
      }
      _entries
        ..clear()
        ..addEntries(
          decoded
              .map(PracticeSyncEntry.fromJson)
              .whereType<PracticeSyncEntry>()
              .map(
                (PracticeSyncEntry entry) =>
                    MapEntry<String, PracticeSyncEntry>(entry.key, entry),
              ),
        );
    } catch (_) {
      _entries.clear();
    }
  }

  Future<void> upsert(PracticeSyncEntry entry) async {
    await restore();
    _entries[entry.key] = entry;
    await _save();
  }

  Future<void> remove(String key) async {
    await restore();
    if (_entries.remove(key) == null) {
      return;
    }
    await _save();
  }

  Future<void> _save() async {
    try {
      final File file = await _queueFile();
      await file.writeAsString(
        jsonEncode(
          _entries.values.map((PracticeSyncEntry e) => e.toJson()).toList(),
        ),
        flush: true,
      );
    } catch (_) {
      // 本地同步队列写入失败不阻断刷题，内存队列仍会继续尝试同步。
    }
  }

  Future<File> _queueFile() async {
    final Directory dir = await getApplicationSupportDirectory();
    return File('${dir.path}${Platform.pathSeparator}$_fileName');
  }
}
