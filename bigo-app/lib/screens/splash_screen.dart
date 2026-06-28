import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../core/session_store.dart';
import '../widgets/app_logo.dart';

class SplashScreen extends StatefulWidget {
  const SplashScreen({super.key});

  @override
  State<SplashScreen> createState() => _SplashScreenState();
}

class _SplashScreenState extends State<SplashScreen> {
  bool _checkingSession = true;

  @override
  void initState() {
    super.initState();
    _restoreSession();
  }

  Future<void> _restoreSession() async {
    await SessionStore.instance.restore();
    if (!mounted) {
      return;
    }
    if (SessionStore.instance.hasSession) {
      context.go('/home');
      return;
    }
    setState(() {
      _checkingSession = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Container(
        width: double.infinity,
        decoration: const BoxDecoration(
          color: Color(0xFFF8F9FA),
        ),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            const Spacer(),
            const AppLogo(size: 96, borderRadius: 24),
            const SizedBox(height: 32),
            // Title
            RichText(
              text: const TextSpan(
                style: TextStyle(
                  fontSize: 48,
                  fontWeight: FontWeight.w900,
                  color: Color(0xFF191C1D),
                  fontFamily: 'Manrope',
                ),
                children: [
                  TextSpan(text: 'Bigo'),
                  TextSpan(
                    text: '.',
                    style: TextStyle(color: Color(0xFF0041D8)),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 16),
            Container(
              height: 4,
              width: 48,
              decoration: BoxDecoration(
                color: const Color(0xFF0041D8),
                borderRadius: BorderRadius.circular(2),
              ),
            ),
            const SizedBox(height: 24),
            const Text(
              '让刷题更简单\n让考试更有底',
              textAlign: TextAlign.center,
              style: TextStyle(
                fontSize: 18,
                color: Color(0xFF434655),
                fontWeight: FontWeight.w500,
                height: 1.5,
              ),
            ),
            const Spacer(),
            // CTA Buttons
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 32),
              child: ElevatedButton(
                onPressed: _checkingSession ? null : () => context.go('/login'),
                style: ElevatedButton.styleFrom(
                  backgroundColor: const Color(0xFF0041D8),
                  foregroundColor: Colors.white,
                  minimumSize: const Size(double.infinity, 64),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(32),
                  ),
                  elevation: 8,
                  shadowColor: const Color(0xFF0041D8).withOpacity(0.3),
                ),
                child: _checkingSession
                    ? const SizedBox(
                        width: 22,
                        height: 22,
                        child: CircularProgressIndicator(
                          strokeWidth: 2.5,
                          color: Colors.white,
                        ),
                      )
                    : const Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Text(
                            '开启学习之旅',
                            style: TextStyle(
                              fontSize: 18,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                          SizedBox(width: 8),
                          Icon(Icons.arrow_forward),
                        ],
                      ),
              ),
            ),
            const SizedBox(height: 24),
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                TextButton(
                  onPressed: _checkingSession ? null : () => context.go('/login'),
                  child: const Text(
                    '登录账号',
                    style: TextStyle(color: Color(0xFF747687)),
                  ),
                ),
                const Text('|', style: TextStyle(color: Color(0xFFC4C5D8))),
                TextButton(
                  onPressed: _checkingSession
                      ? null
                      : () => context.go('/register'),
                  child: const Text(
                    '注册新用户',
                    style: TextStyle(color: Color(0xFF747687)),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 48),
          ],
        ),
      ),
    );
  }
}

