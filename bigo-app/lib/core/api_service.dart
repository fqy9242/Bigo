import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

import 'session_store.dart';

class ApiException implements Exception {
  ApiException(this.message);

  final String message;

  @override
  String toString() {
    return message;
  }
}

class ApiService {
  ApiService._();

  static final ApiService instance = ApiService._();

  static String get _baseUrl {
    const String envUrl = String.fromEnvironment(
      'API_BASE_URL',
      defaultValue: '',
    );
    if (envUrl.isNotEmpty) {
      return envUrl;
    }
    if (kReleaseMode) {
      return 'http://8.138.92.137:18080/api/v1';
    }
    if (kIsWeb) {
      return 'http://127.0.0.1:8080/api/v1';
    }
    if (defaultTargetPlatform == TargetPlatform.android) {
      return 'http://10.0.2.2:8080/api/v1';
    }
    return 'http://127.0.0.1:8080/api/v1';
  }

  final http.Client _client = http.Client();

  Future<Map<String, dynamic>> login({
    required String account,
    required String password,
  }) async {
    final Map<String, dynamic> data = await _requestMap(
      method: 'POST',
      path: '/auth/login',
      body: <String, dynamic>{'account': account, 'password': password},
      withAuth: false,
    );

    final dynamic user = data['user'];
    if (user is Map<String, dynamic>) {
      await SessionStore.instance.updateSession(
        token: (data['token'] ?? '').toString(),
        userId: _parseInt(user['id']),
      );
    }
    return data;
  }

  Future<Map<String, dynamic>> register({
    required String account,
    required String password,
    required String nickname,
  }) async {
    final Map<String, dynamic> data = await _requestMap(
      method: 'POST',
      path: '/auth/register',
      body: <String, dynamic>{
        'account': account,
        'password': password,
        'nickname': nickname,
      },
      withAuth: false,
    );

    final dynamic user = data['user'];
    if (user is Map<String, dynamic>) {
      await SessionStore.instance.updateSession(
        token: (data['token'] ?? '').toString(),
        userId: _parseInt(user['id']),
      );
    }
    return data;
  }

  Future<Map<String, dynamic>> getHomeStats() {
    return _requestMap(method: 'GET', path: '/user/home/stats');
  }

  Future<Map<String, dynamic>> getProfile() {
    return _requestMap(method: 'GET', path: '/user/profile');
  }

  Future<Map<String, dynamic>> updateProfile({
    String? name,
    String? avatarUrl,
  }) {
    final Map<String, dynamic> body = <String, dynamic>{};
    if (name != null) {
      body['name'] = name;
    }
    if (avatarUrl != null) {
      body['avatarUrl'] = avatarUrl;
    }
    return _requestMap(method: 'PUT', path: '/user/profile', body: body);
  }

  Future<Map<String, dynamic>> getStatsAnalysis() {
    return _requestMap(method: 'GET', path: '/user/stats/analysis');
  }

  Future<List<dynamic>> getBanks({String filter = 'all'}) async {
    final dynamic data = await _request(
      method: 'GET',
      path: '/banks?filter=$filter',
    );
    if (data is List<dynamic>) {
      return data;
    }
    return <dynamic>[];
  }

  Future<Map<String, dynamic>> createBank({
    required String name,
    required String description,
    required List<String> tags,
    bool isPublic = false,
  }) {
    return _requestMap(
      method: 'POST',
      path: '/banks',
      body: <String, dynamic>{
        'name': name,
        'description': description,
        'tags': tags,
        'isPublic': isPublic,
      },
    );
  }

  Future<void> deleteBank(String bankId) async {
    await _request(method: 'DELETE', path: '/banks/$bankId');
  }

  Future<Map<String, dynamic>> getBankDetail(String bankId) {
    return _requestMap(method: 'GET', path: '/banks/$bankId');
  }

  Future<Map<String, dynamic>> getPracticeOverview(String bankId) {
    return _requestMap(method: 'GET', path: '/banks/$bankId/practice');
  }

  Future<void> resetPractice(String bankId) async {
    await _request(method: 'POST', path: '/banks/$bankId/practice/reset');
  }

  Future<Map<String, dynamic>> createQuestion({
    required String bankId,
    required String title,
    required String type,
    List<String>? options,
    String? answer,
    String? chapter,
    String? analysis,
  }) {
    return _requestMap(
      method: 'POST',
      path: '/banks/$bankId/questions',
      body:
          <String, dynamic>{
            'title': title,
            'type': type,
            'options': options,
            'answer': answer,
            'chapter': chapter,
            'analysis': analysis,
          }..removeWhere((String key, dynamic value) {
            if (value == null) {
              return true;
            }
            if (value is String && value.trim().isEmpty) {
              return true;
            }
            if (value is List && value.isEmpty) {
              return true;
            }
            return false;
          }),
    );
  }

  Future<Map<String, dynamic>> importQuestionsByDocument({
    required String bankId,
    required List<int> fileBytes,
    required String fileName,
  }) async {
    if (fileBytes.isEmpty) {
      throw ApiException('上传文件为空');
    }
    final Uri uri = Uri.parse('$_baseUrl/banks/$bankId/questions/import');
    final SessionStore sessionStore = SessionStore.instance;

    final http.MultipartRequest request = http.MultipartRequest('POST', uri);
    if (sessionStore.userId != null) {
      request.headers['X-USER-ID'] = sessionStore.userId.toString();
    }
    if (sessionStore.token?.isNotEmpty == true) {
      request.headers['Authorization'] = 'Bearer ${sessionStore.token}';
    }
    request.files.add(
      http.MultipartFile.fromBytes('file', fileBytes, filename: fileName),
    );

    http.Response response;
    try {
      final http.StreamedResponse streamed = await request.send();
      response = await http.Response.fromStream(streamed);
    } catch (exception) {
      throw ApiException('网络请求失败: $exception');
    }

    if (response.body.isEmpty) {
      throw ApiException('服务端返回空响应');
    }

    final dynamic decoded = jsonDecode(response.body);
    if (decoded is! Map<String, dynamic>) {
      throw ApiException('响应格式错误');
    }

    final int code = _parseInt(decoded['code']);
    final String message = (decoded['message'] ?? '请求失败').toString();
    if (code != 200) {
      throw ApiException(message);
    }

    final dynamic data = decoded['data'];
    if (data is Map<String, dynamic>) {
      return data;
    }
    if (data is Map) {
      return Map<String, dynamic>.from(data);
    }
    throw ApiException('响应数据格式错误');
  }

  Future<Map<String, dynamic>> parseQuestionsWithAI({
    required String bankId,
    required List<PlatformUploadFile> questionFiles,
    List<PlatformUploadFile> answerFiles = const <PlatformUploadFile>[],
  }) async {
    if (questionFiles.isEmpty) {
      throw ApiException('请先选择题目材料');
    }

    final Uri uri = Uri.parse('$_baseUrl/banks/$bankId/questions/ai-parse');
    final http.MultipartRequest request = http.MultipartRequest('POST', uri);
    _attachAuthHeaders(request.headers);

    for (final PlatformUploadFile file in questionFiles) {
      request.files.add(
        http.MultipartFile.fromBytes(
          'questionFiles',
          file.bytes,
          filename: file.name,
        ),
      );
    }
    for (final PlatformUploadFile file in answerFiles) {
      request.files.add(
        http.MultipartFile.fromBytes(
          'answerFiles',
          file.bytes,
          filename: file.name,
        ),
      );
    }

    return _sendMultipartMap(request);
  }

  Future<Map<String, dynamic>> confirmAiImportQuestions({
    required String bankId,
    required List<Map<String, dynamic>> questions,
  }) {
    return _requestMap(
      method: 'POST',
      path: '/banks/$bankId/questions/ai-confirm',
      body: <String, dynamic>{'questions': questions},
    );
  }

  Future<Map<String, dynamic>> submitQuestion({
    required String bankId,
    required String questionId,
    String? selectedOption,
    String? userAnswer,
    int durationSeconds = 45,
  }) {
    // 后端按作答文本判分（忽略客户端 correct 标志），选择/判断题用
    // selectedOption，填空/开放题用 userAnswer，两者皆空会被后端拒绝。
    final String normalizedOption = (selectedOption ?? '').trim();
    final String normalizedAnswer = (userAnswer ?? '').trim();
    if (normalizedOption.isEmpty && normalizedAnswer.isEmpty) {
      throw ApiException('请先填写答案');
    }
    return _requestMap(
      method: 'POST',
      path: '/banks/$bankId/questions/$questionId/submit',
      body: <String, dynamic>{
        'selectedOption': normalizedOption.isEmpty ? null : normalizedOption,
        'userAnswer': normalizedAnswer.isEmpty ? null : normalizedAnswer,
        'durationSeconds': durationSeconds,
      }..removeWhere((String key, dynamic value) => value == null),
    );
  }

  Future<Map<String, dynamic>> addQuestionToWrongBook({
    required String bankId,
    required String questionId,
  }) {
    return _requestMap(
      method: 'POST',
      path: '/banks/$bankId/questions/$questionId/wrong-book',
    );
  }

  Future<Map<String, dynamic>> generateQuestionAIExplanation({
    required String bankId,
    required String questionId,
  }) {
    return _requestMap(
      method: 'POST',
      path: '/banks/$bankId/questions/$questionId/ai-explain',
    );
  }

  Future<Map<String, dynamic>> getQuestionNote({
    required String bankId,
    required String questionId,
  }) {
    return _requestMap(
      method: 'GET',
      path: '/banks/$bankId/questions/$questionId/note',
    );
  }

  Future<Map<String, dynamic>> saveQuestionNote({
    required String bankId,
    required String questionId,
    required String content,
  }) {
    return _requestMap(
      method: 'PUT',
      path: '/banks/$bankId/questions/$questionId/note',
      body: <String, dynamic>{'content': content},
    );
  }

  Future<List<dynamic>> listQuestionNotes({required String bankId}) async {
    final dynamic data = await _request(
      method: 'GET',
      path: '/banks/$bankId/notes',
    );
    if (data is List<dynamic>) {
      return data;
    }
    return <dynamic>[];
  }

  Future<Map<String, dynamic>> chat({required String message, int? sessionId}) {
    // 后端仅接受 {message, sessionId}（camelCase）；sessionId 用于延续会话。
    return _requestMap(
      method: 'POST',
      path: '/ai/chat',
      body: <String, dynamic>{'message': message, 'sessionId': sessionId}
        ..removeWhere((String key, dynamic value) => value == null),
    );
  }

  Future<Map<String, dynamic>> chatHistory({int page = 1, int limit = 50}) {
    return _requestMap(
      method: 'GET',
      path: '/ai/chat/history?page=$page&limit=$limit',
    );
  }

  Future<List<dynamic>> getWrongQuestions(String bankId) async {
    final dynamic data = await _request(
      method: 'GET',
      path: '/banks/$bankId/questions?status=wrong',
    );
    if (data is Map<String, dynamic>) {
      // QuestionPageVO { records, current, size, total }
      final dynamic records = data['records'];
      if (records is List<dynamic>) {
        return records;
      }
    }
    if (data is List<dynamic>) {
      return data;
    }
    return <dynamic>[];
  }

  Future<bool> toggleFavorite(String bankId) async {
    final dynamic data = await _request(
      method: 'PUT',
      path: '/banks/$bankId/favorite',
    );
    return data == true;
  }

  Future<List<dynamic>> getSubjects() async {
    final dynamic data = await _request(method: 'GET', path: '/banks/subjects');
    if (data is List<dynamic>) {
      return data;
    }
    return <dynamic>[];
  }

  Future<Map<String, dynamic>> uploadImage({
    required List<int> fileBytes,
    required String fileName,
  }) async {
    if (fileBytes.isEmpty) {
      throw ApiException('图片为空');
    }
    final Uri uri = Uri.parse('$_baseUrl/uploads/images');
    final http.MultipartRequest request = http.MultipartRequest('POST', uri);
    _attachAuthHeaders(request.headers);
    request.files.add(
      http.MultipartFile.fromBytes('file', fileBytes, filename: fileName),
    );
    return _sendMultipartMap(request);
  }

  /// 组卷导出 PDF：成功时返回二进制（非统一 envelope），失败时后端返回 JSON。
  Future<List<int>> exportPaperPdf({
    required String bankId,
    required List<int> questionIds,
    bool includeAnswerSheet = false,
    bool includeInlineAnswers = false,
  }) async {
    final Uri uri = Uri.parse('$_baseUrl/banks/$bankId/questions/export-paper');
    final Map<String, String> headers = <String, String>{
      'Content-Type': 'application/json',
    };
    _attachAuthHeaders(headers);

    http.Response response;
    try {
      response = await _client.post(
        uri,
        headers: headers,
        body: jsonEncode(<String, dynamic>{
          'questionIds': questionIds,
          'includeAnswerSheet': includeAnswerSheet,
          'includeInlineAnswers': includeInlineAnswers,
        }),
      );
    } catch (exception) {
      throw ApiException('网络请求失败: $exception');
    }

    final String contentType = response.headers['content-type'] ?? '';
    if (contentType.contains('application/json')) {
      try {
        final dynamic decoded = jsonDecode(response.body);
        if (decoded is Map && _parseInt(decoded['code']) != 200) {
          throw ApiException((decoded['message'] ?? '导出 PDF 失败').toString());
        }
      } on ApiException {
        rethrow;
      } catch (_) {
        // 非 JSON，忽略
      }
    }
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException('导出 PDF 失败');
    }
    return response.bodyBytes;
  }

  Future<Map<String, dynamic>> _requestMap({
    required String method,
    required String path,
    Map<String, dynamic>? body,
    bool withAuth = true,
  }) async {
    final dynamic data = await _request(
      method: method,
      path: path,
      body: body,
      withAuth: withAuth,
    );
    if (data is Map<String, dynamic>) {
      return data;
    }
    if (data is Map) {
      return Map<String, dynamic>.from(data);
    }
    throw ApiException('响应数据格式错误');
  }

  Future<dynamic> _request({
    required String method,
    required String path,
    Map<String, dynamic>? body,
    bool withAuth = true,
  }) async {
    final Uri uri = Uri.parse('$_baseUrl$path');
    final Map<String, String> headers = <String, String>{
      'Content-Type': 'application/json',
    };

    if (withAuth) {
      _attachAuthHeaders(headers);
    }

    late http.Response response;
    final String normalizedMethod = method.toUpperCase();
    try {
      switch (normalizedMethod) {
        case 'POST':
          response = await _client.post(
            uri,
            headers: headers,
            body: jsonEncode(body ?? <String, dynamic>{}),
          );
          break;
        case 'GET':
          response = await _client.get(uri, headers: headers);
          break;
        case 'DELETE':
          response = await _client.delete(uri, headers: headers);
          break;
        case 'PUT':
          response = await _client.put(
            uri,
            headers: headers,
            body: jsonEncode(body ?? <String, dynamic>{}),
          );
          break;
        default:
          throw ApiException('不支持的请求方法: $normalizedMethod');
      }
    } catch (exception) {
      throw ApiException('网络请求失败: $exception');
    }

    if (response.body.isEmpty) {
      throw ApiException('服务端返回空响应');
    }

    final dynamic decoded = jsonDecode(response.body);
    if (decoded is! Map<String, dynamic>) {
      throw ApiException('响应格式错误');
    }

    final int code = _parseInt(decoded['code']);
    final String message = (decoded['message'] ?? '请求失败').toString();
    if (code != 200) {
      throw ApiException(message);
    }
    return decoded['data'];
  }

  Future<Map<String, dynamic>> _sendMultipartMap(
    http.MultipartRequest request,
  ) async {
    late http.Response response;
    try {
      final http.StreamedResponse streamed = await request.send();
      response = await http.Response.fromStream(streamed);
    } catch (exception) {
      throw ApiException('网络请求失败: $exception');
    }

    if (response.body.isEmpty) {
      throw ApiException('服务端返回空响应');
    }

    final dynamic decoded = jsonDecode(response.body);
    if (decoded is! Map<String, dynamic>) {
      throw ApiException('响应格式错误');
    }

    final int code = _parseInt(decoded['code']);
    final String message = (decoded['message'] ?? '请求失败').toString();
    if (code != 200) {
      throw ApiException(message);
    }

    final dynamic data = decoded['data'];
    if (data is Map<String, dynamic>) {
      return data;
    }
    if (data is Map) {
      return Map<String, dynamic>.from(data);
    }
    throw ApiException('响应数据格式错误');
  }

  void _attachAuthHeaders(Map<String, String> headers) {
    final SessionStore sessionStore = SessionStore.instance;
    if (sessionStore.userId != null) {
      headers['X-USER-ID'] = sessionStore.userId.toString();
    }
    if (sessionStore.token?.isNotEmpty == true) {
      headers['Authorization'] = 'Bearer ${sessionStore.token}';
    }
  }

  int _parseInt(dynamic value) {
    if (value is int) {
      return value;
    }
    if (value is num) {
      return value.toInt();
    }
    return int.tryParse(value?.toString() ?? '') ?? 0;
  }
}

class PlatformUploadFile {
  const PlatformUploadFile({required this.name, required this.bytes});

  final String name;
  final List<int> bytes;
}
