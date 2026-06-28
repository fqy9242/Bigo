import 'package:go_router/go_router.dart';

import '../screens/ai_screen.dart';
import '../screens/bank_detail_screen.dart';
import '../screens/banks_screen.dart';
import '../screens/home_screen.dart';
import '../screens/login_screen.dart';
import '../screens/main_scaffold.dart';
import '../screens/practice_screen.dart';
import '../screens/profile_screen.dart';
import '../screens/register_screen.dart';
import '../screens/settings_screen.dart';
import '../screens/splash_screen.dart';
import '../screens/stats_screen.dart';

final GoRouter appRouter = GoRouter(
  initialLocation: '/splash',
  routes: <RouteBase>[
    GoRoute(path: '/splash', builder: (context, state) => const SplashScreen()),
    GoRoute(path: '/login', builder: (context, state) => const LoginScreen()),
    GoRoute(
      path: '/register',
      builder: (context, state) => const RegisterScreen(),
    ),
    GoRoute(
      path: '/bank_detail/:id',
      builder: (context, state) {
        final String id = state.pathParameters['id']!;
        return BankDetailScreen(id: id);
      },
    ),
    GoRoute(
      path: '/practice/:id',
      builder: (context, state) {
        final String id = state.pathParameters['id']!;
        final String mode = state.uri.queryParameters['mode'] ?? 'normal';
        final String? type = state.uri.queryParameters['type'];
        final String? chapter = state.uri.queryParameters['chapter'];
        return PracticeScreen(
          bankId: id,
          mode: mode,
          type: type,
          chapter: chapter,
        );
      },
    ),
    ShellRoute(
      builder: (context, state, child) {
        return MainScaffold(child: child);
      },
      routes: <RouteBase>[
        GoRoute(path: '/home', builder: (context, state) => const HomeScreen()),
        GoRoute(
          path: '/banks',
          builder: (context, state) => BanksScreen(
            initialFilter: state.uri.queryParameters['filter'] ?? 'all',
          ),
        ),
        GoRoute(
          path: '/ai',
          builder: (context, state) {
            final int? contextBankId = int.tryParse(
              state.uri.queryParameters['bankId'] ?? '',
            );
            return AiScreen(
              initialContext: state.uri.queryParameters['context'],
              contextTitle: state.uri.queryParameters['contextTitle'],
              contextBankId: contextBankId,
            );
          },
        ),
        GoRoute(
          path: '/stats',
          builder: (context, state) => const StatsScreen(),
        ),
        GoRoute(
          path: '/profile',
          builder: (context, state) => const ProfileScreen(),
        ),
        GoRoute(
          path: '/settings',
          builder: (context, state) => const SettingsScreen(),
        ),
      ],
    ),
  ],
);