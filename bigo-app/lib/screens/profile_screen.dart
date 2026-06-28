import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../core/api_service.dart';
import '../core/session_store.dart';
import '../widgets/app_logo.dart';

class ProfileScreen extends StatefulWidget {
  const ProfileScreen({super.key});

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  late Future<Map<String, dynamic>> _future;

  @override
  void initState() {
    super.initState();
    _future = ApiService.instance.getProfile();
  }

  Future<void> _reload() async {
    setState(() {
      _future = ApiService.instance.getProfile();
    });
    await _future;
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            AppLogo(size: 28, borderRadius: 8, withShadow: false),
            SizedBox(width: 10),
            Text(
              'Bigo 学习',
              style: TextStyle(
                fontWeight: FontWeight.bold,
                color: Color(0xFF0041D8),
              ),
            ),
          ],
        ),
        centerTitle: false,
        actions: <Widget>[
          IconButton(
            icon: const Icon(Icons.refresh, color: Color(0xFF0041D8)),
            onPressed: _reload,
          ),
        ],
      ),
      body: FutureBuilder<Map<String, dynamic>>(
        future: _future,
        builder: (BuildContext context, AsyncSnapshot<Map<String, dynamic>> snapshot) {
          if (snapshot.connectionState == ConnectionState.waiting) {
            return const Center(child: CircularProgressIndicator());
          }
          if (snapshot.hasError || !snapshot.hasData) {
            return Center(
              child: TextButton(
                onPressed: _reload,
                child: const Text('加载失败，点击重试'),
              ),
            );
          }

          final Map<String, dynamic> profile = snapshot.data!;
          final List<dynamic> badges =
              profile['badges'] as List<dynamic>? ?? <dynamic>[];

          return RefreshIndicator(
            onRefresh: _reload,
            child: SingleChildScrollView(
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.all(20.0),
              child: Column(
                children: <Widget>[
                  Container(
                    padding: const EdgeInsets.all(24),
                    decoration: BoxDecoration(
                      gradient: const LinearGradient(
                        colors: <Color>[Color(0xFF0041D8), Color(0xFF2D5CF7)],
                        begin: Alignment.topLeft,
                        end: Alignment.bottomRight,
                      ),
                      borderRadius: BorderRadius.circular(32),
                      boxShadow: <BoxShadow>[
                        BoxShadow(
                          color: const Color(0xFF0041D8).withOpacity(0.3),
                          blurRadius: 20,
                          offset: const Offset(0, 8),
                        ),
                      ],
                    ),
                    child: Column(
                      children: <Widget>[
                        Row(
                          children: <Widget>[
                            Container(
                              width: 80,
                              height: 80,
                              decoration: BoxDecoration(
                                color: Colors.white.withOpacity(0.2),
                                borderRadius: BorderRadius.circular(24),
                                border: Border.all(
                                  color: Colors.white.withOpacity(0.5),
                                  width: 2,
                                ),
                              ),
                              child: ClipRRect(
                                borderRadius: BorderRadius.circular(24),
                                child: _hasValidAvatar(profile)
                                    ? Image.network(
                                        profile['avatarUrl'].toString(),
                                        fit: BoxFit.cover,
                                        errorBuilder:
                                            (
                                              BuildContext context,
                                              Object error,
                                              StackTrace? stackTrace,
                                            ) {
                                              return const Icon(
                                                Icons.person,
                                                color: Colors.white,
                                                size: 40,
                                              );
                                            },
                                      )
                                    : const Icon(
                                        Icons.person,
                                        color: Colors.white,
                                        size: 40,
                                      ),
                              ),
                            ),
                            const SizedBox(width: 20),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: <Widget>[
                                  Row(
                                    children: <Widget>[
                                      Text(
                                        (profile['name'] ?? '').toString(),
                                        style: const TextStyle(
                                          color: Colors.white,
                                          fontSize: 24,
                                          fontWeight: FontWeight.bold,
                                        ),
                                      ),
                                      const SizedBox(width: 8),
                                      Container(
                                        padding: const EdgeInsets.symmetric(
                                          horizontal: 8,
                                          vertical: 2,
                                        ),
                                        decoration: BoxDecoration(
                                          color: const Color(0xFF006E28),
                                          borderRadius: BorderRadius.circular(
                                            12,
                                          ),
                                          border: Border.all(
                                            color: Colors.white,
                                            width: 1,
                                          ),
                                        ),
                                        child: Text(
                                          'LV.${_asInt(profile['level'])}',
                                          style: const TextStyle(
                                            color: Colors.white,
                                            fontSize: 10,
                                            fontWeight: FontWeight.bold,
                                          ),
                                        ),
                                      ),
                                    ],
                                  ),
                                  const SizedBox(height: 4),
                                  Text(
                                    '坚持学习的第 ${_asInt(profile['studyDays'])} 天',
                                    style: TextStyle(
                                      color: Colors.white.withOpacity(0.8),
                                      fontSize: 14,
                                    ),
                                  ),
                                  const SizedBox(height: 12),
                                  Container(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: 12,
                                      vertical: 4,
                                    ),
                                    decoration: BoxDecoration(
                                      color: Colors.white.withOpacity(0.2),
                                      borderRadius: BorderRadius.circular(16),
                                    ),
                                    child: Text(
                                      '${profile['title']} · ${_asInt(profile['points'])} 积分',
                                      style: const TextStyle(
                                        color: Colors.white,
                                        fontSize: 11,
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 24),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.spaceAround,
                          children: badges.take(4).map((dynamic item) {
                            final Map<String, dynamic> badge =
                                item as Map<String, dynamic>;
                            return _buildBadge(
                              Icons.auto_awesome,
                              (badge['name'] ?? '').toString(),
                              _parseColor((badge['color'] ?? '').toString()),
                            );
                          }).toList(),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 16),
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: Container(
                          padding: const EdgeInsets.all(20),
                          decoration: BoxDecoration(
                            color: Colors.white,
                            borderRadius: BorderRadius.circular(24),
                            boxShadow: <BoxShadow>[
                              BoxShadow(
                                color: Colors.black.withOpacity(0.03),
                                blurRadius: 10,
                              ),
                            ],
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              const Text(
                                '累计学习题目',
                                style: TextStyle(
                                  color: Color(0xFF747687),
                                  fontSize: 12,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                              const SizedBox(height: 4),
                              Text(
                                '${_asInt(profile['totalQuestions'])}',
                                style: const TextStyle(
                                  color: Color(0xFF0041D8),
                                  fontSize: 28,
                                  fontWeight: FontWeight.w900,
                                ),
                              ),
                              const SizedBox(height: 8),
                              Row(
                                children: <Widget>[
                                  const Icon(
                                    Icons.trending_up,
                                    size: 14,
                                    color: Color(0xFF006E28),
                                  ),
                                  const SizedBox(width: 4),
                                  Text(
                                    '比上周提升 ${_asInt(profile['weeklyGrowth'])}%',
                                    style: TextStyle(
                                      color: const Color(
                                        0xFF006E28,
                                      ).withOpacity(0.8),
                                      fontSize: 10,
                                    ),
                                  ),
                                ],
                              ),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(width: 16),
                      Expanded(
                        child: Container(
                          padding: const EdgeInsets.all(20),
                          decoration: BoxDecoration(
                            color: Colors.white,
                            borderRadius: BorderRadius.circular(24),
                            boxShadow: <BoxShadow>[
                              BoxShadow(
                                color: Colors.black.withOpacity(0.03),
                                blurRadius: 10,
                              ),
                            ],
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              const Text(
                                '答题准确率',
                                style: TextStyle(
                                  color: Color(0xFF747687),
                                  fontSize: 12,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                              const SizedBox(height: 4),
                              Row(
                                crossAxisAlignment: CrossAxisAlignment.baseline,
                                textBaseline: TextBaseline.alphabetic,
                                children: <Widget>[
                                  Text(
                                    _asDouble(
                                      profile['accuracyRate'],
                                    ).toStringAsFixed(1),
                                    style: const TextStyle(
                                      color: Color(0xFF0041D8),
                                      fontSize: 28,
                                      fontWeight: FontWeight.w900,
                                    ),
                                  ),
                                  const Text(
                                    '%',
                                    style: TextStyle(
                                      color: Color(0xFF0041D8),
                                      fontSize: 16,
                                      fontWeight: FontWeight.bold,
                                    ),
                                  ),
                                ],
                              ),
                              const SizedBox(height: 8),
                              Row(
                                children: <Widget>[
                                  const Icon(
                                    Icons.history,
                                    size: 14,
                                    color: Color(0xFF747687),
                                  ),
                                  const SizedBox(width: 4),
                                  Text(
                                    '状态：非常稳定',
                                    style: TextStyle(
                                      color: const Color(
                                        0xFF747687,
                                      ).withOpacity(0.8),
                                      fontSize: 10,
                                    ),
                                  ),
                                ],
                              ),
                            ],
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 16),
                  Container(
                    padding: const EdgeInsets.all(8),
                    decoration: BoxDecoration(
                      color: const Color(0xFFF3F4F5),
                      borderRadius: BorderRadius.circular(32),
                    ),
                    child: Column(
                      children: <Widget>[
                        _buildMenuItem(
                          Icons.bookmark,
                          '我的收藏',
                          '收藏题库',
                          const Color(0xFFE3F2FD),
                          Colors.blue,
                          onTap: () => context.go('/banks?filter=favorite'),
                        ),
                        const SizedBox(height: 4),
                        _buildMenuItem(
                          Icons.assessment,
                          '学习周报',
                          'New',
                          const Color(0xFFE8F5E9),
                          Colors.green,
                          isNew: true,
                        ),
                        const SizedBox(height: 4),
                        _buildMenuItem(
                          Icons.ios_share,
                          '我的导出',
                          '',
                          const Color(0xFFFFF8E1),
                          Colors.amber,
                        ),
                        const SizedBox(height: 16),
                        _buildMenuItem(
                          Icons.settings,
                          '设置',
                          '',
                          Colors.white,
                          Colors.grey,
                          onTap: () {
                            context.push('/settings').then((_) {
                              if (mounted) {
                                _reload();
                              }
                            });
                          },
                        ),
                        const SizedBox(height: 4),
                        _buildMenuItem(
                          Icons.help,
                          '帮助中心',
                          '',
                          Colors.white,
                          Colors.grey,
                        ),
                        const SizedBox(height: 16),
                        _buildMenuItem(
                          Icons.logout,
                          '退出登录',
                          '',
                          Colors.white,
                          Colors.red,
                          onTap: () async {
                            await SessionStore.instance.clear();
                            if (!context.mounted) {
                              return;
                            }
                            context.go('/login');
                          },
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 16),
                  Container(
                    padding: const EdgeInsets.all(24),
                    decoration: BoxDecoration(
                      color: const Color(0xFFE7E8E9).withOpacity(0.3),
                      borderRadius: BorderRadius.circular(32),
                      border: Border.all(
                        color: const Color(0xFFC4C5D8).withOpacity(0.2),
                      ),
                    ),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: <Widget>[
                        Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: <Widget>[
                            const Text(
                              '邀请好友，共赴名校',
                              style: TextStyle(
                                fontWeight: FontWeight.bold,
                                fontSize: 16,
                              ),
                            ),
                            const SizedBox(height: 4),
                            Text(
                              '双方均可获得 30 天会员权益',
                              style: TextStyle(
                                color: const Color(0xFF434655).withOpacity(0.8),
                                fontSize: 12,
                              ),
                            ),
                          ],
                        ),
                        ElevatedButton(
                          onPressed: () {
                            ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(content: Text('邀请功能暂未开放')),
                            );
                          },
                          style: ElevatedButton.styleFrom(
                            backgroundColor: const Color(0xFF0041D8),
                            foregroundColor: Colors.white,
                            shape: RoundedRectangleBorder(
                              borderRadius: BorderRadius.circular(20),
                            ),
                            elevation: 4,
                          ),
                          child: const Text(
                            '立即邀请',
                            style: TextStyle(fontWeight: FontWeight.bold),
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 40),
                ],
              ),
            ),
          );
        },
      ),
    );
  }

  Widget _buildBadge(IconData icon, String label, Color color) {
    return Column(
      children: <Widget>[
        Container(
          padding: const EdgeInsets.all(8),
          decoration: BoxDecoration(
            color: Colors.white.withOpacity(0.1),
            borderRadius: BorderRadius.circular(16),
          ),
          child: Icon(icon, color: color, size: 24),
        ),
        const SizedBox(height: 4),
        Text(
          label,
          style: TextStyle(color: Colors.white.withOpacity(0.8), fontSize: 10),
        ),
      ],
    );
  }

  Widget _buildMenuItem(
    IconData icon,
    String title,
    String trailingText,
    Color iconBgColor,
    Color iconColor, {
    bool isNew = false,
    VoidCallback? onTap,
  }) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(24),
      child: Container(
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(24),
        ),
        child: Row(
          children: <Widget>[
            Container(
              width: 40,
              height: 40,
              decoration: BoxDecoration(
                color: iconBgColor,
                borderRadius: BorderRadius.circular(12),
              ),
              child: Icon(icon, color: iconColor),
            ),
            const SizedBox(width: 16),
            Expanded(
              child: Text(
                title,
                style: const TextStyle(
                  fontWeight: FontWeight.bold,
                  fontSize: 16,
                ),
              ),
            ),
            if (isNew)
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                decoration: BoxDecoration(
                  color: const Color(0xFFBA1A1A),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: const Text(
                  'New',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 10,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              )
            else if (trailingText.isNotEmpty)
              Text(
                trailingText,
                style: const TextStyle(color: Color(0xFF747687), fontSize: 12),
              ),
            const SizedBox(width: 8),
            const Icon(Icons.chevron_right, color: Color(0xFF747687)),
          ],
        ),
      ),
    );
  }

  bool _hasValidAvatar(Map<String, dynamic> profile) {
    final String url = (profile['avatarUrl'] ?? '').toString().trim();
    return url.isNotEmpty &&
        (url.startsWith('http://') || url.startsWith('https://'));
  }

  int _asInt(dynamic value) {
    if (value is int) {
      return value;
    }
    if (value is num) {
      return value.toInt();
    }
    return int.tryParse(value?.toString() ?? '') ?? 0;
  }

  double _asDouble(dynamic value) {
    if (value is double) {
      return value;
    }
    if (value is num) {
      return value.toDouble();
    }
    return double.tryParse(value?.toString() ?? '') ?? 0;
  }

  Color _parseColor(String hex) {
    if (hex.isEmpty) {
      return Colors.white;
    }
    String value = hex.replaceAll('#', '');
    if (value.length == 6) {
      value = 'FF$value';
    }
    return Color(int.tryParse(value, radix: 16) ?? 0xFFFFFFFF);
  }
}
