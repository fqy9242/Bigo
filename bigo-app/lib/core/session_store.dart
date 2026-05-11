import 'package:flutter/foundation.dart';

class SessionStore extends ChangeNotifier {
  SessionStore._();

  static final SessionStore instance = SessionStore._();

  String? token;
  int? userId;

  void updateSession({required String token, required int userId}) {
    this.token = token;
    this.userId = userId;
    notifyListeners();
  }

  void clear() {
    token = null;
    userId = null;
    notifyListeners();
  }
}
