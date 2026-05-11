import 'package:flutter/material.dart';

import 'core/router.dart';
import 'core/theme.dart';

void main() {
  runApp(const BigoApp());
}

class BigoApp extends StatelessWidget {
  const BigoApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'Bigo 学习',
      theme: AppTheme.lightTheme,
      routerConfig: appRouter,
      debugShowCheckedModeBanner: false,
    );
  }
}
