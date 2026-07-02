import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../core/api_service.dart';
import '../core/app_settings_store.dart';
import '../core/session_store.dart';
import '../core/theme.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key});

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  final TextEditingController _nameController = TextEditingController();

  Map<String, dynamic>? _profile;
  bool _loading = true;
  bool _saving = false;
  bool _uploadingAvatar = false;
  bool _autoNextOnCorrect = true;
  bool _memorizeMode = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _nameController.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      await AppSettingsStore.instance.restore();
      final Map<String, dynamic> profile = await ApiService.instance
          .getProfile();
      if (!mounted) {
        return;
      }
      _nameController.text = (profile['name'] ?? '').toString();
      setState(() {
        _profile = profile;
        _autoNextOnCorrect = AppSettingsStore.instance.autoNextOnCorrect;
        _memorizeMode = AppSettingsStore.instance.memorizeMode;
        _loading = false;
      });
    } catch (exception) {
      if (!mounted) {
        return;
      }
      setState(() {
        _error = exception.toString().replaceFirst('ApiException: ', '');
        _loading = false;
      });
    }
  }

  Future<void> _saveProfile() async {
    final String name = _nameController.text.trim();
    if (name.isEmpty) {
      _showMessage('昵称不能为空');
      return;
    }
    setState(() {
      _saving = true;
    });
    try {
      final Map<String, dynamic> profile = await ApiService.instance
          .updateProfile(name: name);
      if (!mounted) {
        return;
      }
      _nameController.text = (profile['name'] ?? '').toString();
      setState(() {
        _profile = profile;
        _saving = false;
      });
      _showMessage('资料已保存');
    } catch (exception) {
      if (!mounted) {
        return;
      }
      setState(() {
        _saving = false;
      });
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    }
  }

  Future<void> _pickAvatar() async {
    final FilePickerResult? result = await FilePicker.platform.pickFiles(
      type: FileType.image,
      withData: true,
    );
    if (result == null || result.files.isEmpty) {
      return;
    }
    final PlatformFile file = result.files.first;
    final List<int> bytes = file.bytes ?? <int>[];
    if (bytes.isEmpty) {
      _showMessage('未读取到图片内容');
      return;
    }

    setState(() {
      _uploadingAvatar = true;
    });
    try {
      final Map<String, dynamic> uploadResult = await ApiService.instance
          .uploadImage(fileBytes: bytes, fileName: file.name);
      final String avatarUrl = (uploadResult['url'] ?? '').toString().trim();
      if (avatarUrl.isEmpty) {
        throw ApiException('上传失败，未返回头像地址');
      }
      final Map<String, dynamic> profile = await ApiService.instance
          .updateProfile(avatarUrl: avatarUrl);
      if (!mounted) {
        return;
      }
      setState(() {
        _profile = profile;
        _uploadingAvatar = false;
      });
      _showMessage('头像已更新');
    } catch (exception) {
      if (!mounted) {
        return;
      }
      setState(() {
        _uploadingAvatar = false;
      });
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    }
  }

  Future<void> _clearAvatar() async {
    setState(() {
      _uploadingAvatar = true;
    });
    try {
      final Map<String, dynamic> profile = await ApiService.instance
          .updateProfile(avatarUrl: '');
      if (!mounted) {
        return;
      }
      setState(() {
        _profile = profile;
        _uploadingAvatar = false;
      });
      _showMessage('头像已移除');
    } catch (exception) {
      if (!mounted) {
        return;
      }
      setState(() {
        _uploadingAvatar = false;
      });
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    }
  }

  void _updateAutoNext(bool value) {
    setState(() {
      _autoNextOnCorrect = value;
    });
    AppSettingsStore.instance.updateAutoNextOnCorrect(value);
  }

  void _updateMemorizeMode(bool value) {
    setState(() {
      _memorizeMode = value;
    });
    AppSettingsStore.instance.updateMemorizeMode(value);
  }

  Future<void> _logout() async {
    await SessionStore.instance.clear();
    if (!mounted) {
      return;
    }
    context.go('/login');
  }

  void _showMessage(String message) {
    if (!mounted) {
      return;
    }
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message)));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('设置'),
        actions: <Widget>[
          IconButton(
            onPressed: _loading ? null : _load,
            icon: const Icon(Icons.refresh),
          ),
        ],
      ),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              const Icon(
                Icons.error_outline,
                color: Color(0xFFBA1A1A),
                size: 48,
              ),
              const SizedBox(height: 12),
              Text(
                _error!,
                textAlign: TextAlign.center,
                style: const TextStyle(color: AppTheme.onSurfaceVariantColor),
              ),
              const SizedBox(height: 16),
              FilledButton(onPressed: _load, child: const Text('重新加载')),
            ],
          ),
        ),
      );
    }

    final Map<String, dynamic> profile = _profile ?? <String, dynamic>{};
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(20, 12, 20, 32),
        children: <Widget>[
          _buildProfileSection(profile),
          const SizedBox(height: 16),
          _buildPreferenceSection(),
          const SizedBox(height: 16),
          _buildAccountSection(profile),
        ],
      ),
    );
  }

  Widget _buildProfileSection(Map<String, dynamic> profile) {
    final String avatarUrl = (profile['avatarUrl'] ?? '').toString().trim();
    return _buildSection(
      title: '个人资料',
      child: Column(
        children: <Widget>[
          Row(
            children: <Widget>[
              GestureDetector(
                onTap: _uploadingAvatar ? null : _pickAvatar,
                child: Stack(
                  children: <Widget>[
                    _buildAvatar(avatarUrl),
                    Positioned(
                      right: 0,
                      bottom: 0,
                      child: Container(
                        width: 30,
                        height: 30,
                        decoration: BoxDecoration(
                          color: AppTheme.primaryColor,
                          borderRadius: BorderRadius.circular(15),
                          border: Border.all(color: Colors.white, width: 2),
                        ),
                        child: _uploadingAvatar
                            ? const Padding(
                                padding: EdgeInsets.all(7),
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: Colors.white,
                                ),
                              )
                            : const Icon(
                                Icons.camera_alt,
                                color: Colors.white,
                                size: 16,
                              ),
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 18),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    const Text(
                      '头像',
                      style: TextStyle(
                        fontWeight: FontWeight.bold,
                        fontSize: 16,
                      ),
                    ),
                    const SizedBox(height: 6),
                    const Text(
                      '支持 jpg、png、webp、gif，单张不超过 10MB',
                      style: TextStyle(
                        color: AppTheme.outlineColor,
                        fontSize: 12,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Wrap(
                      spacing: 8,
                      children: <Widget>[
                        TextButton.icon(
                          onPressed: _uploadingAvatar ? null : _pickAvatar,
                          icon: const Icon(Icons.upload, size: 18),
                          label: const Text('上传头像'),
                        ),
                        if (avatarUrl.isNotEmpty)
                          TextButton.icon(
                            onPressed: _uploadingAvatar ? null : _clearAvatar,
                            icon: const Icon(Icons.close, size: 18),
                            label: const Text('移除'),
                          ),
                      ],
                    ),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 20),
          TextField(
            controller: _nameController,
            maxLength: 32,
            textInputAction: TextInputAction.done,
            decoration: InputDecoration(
              labelText: '昵称',
              prefixIcon: const Icon(Icons.person_outline),
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(18),
              ),
              counterText: '',
            ),
            onSubmitted: (_) {
              if (!_saving) {
                _saveProfile();
              }
            },
          ),
          const SizedBox(height: 14),
          SizedBox(
            width: double.infinity,
            child: FilledButton.icon(
              onPressed: _saving || _uploadingAvatar ? null : _saveProfile,
              icon: _saving
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: Colors.white,
                      ),
                    )
                  : const Icon(Icons.save_outlined),
              label: const Text('保存资料'),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildPreferenceSection() {
    return _buildSection(
      title: '学习设置',
      child: Column(
        children: <Widget>[
          SwitchListTile(
            value: _autoNextOnCorrect,
            onChanged: _updateAutoNext,
            contentPadding: EdgeInsets.zero,
            title: const Text(
              '答对后自动下一题',
              style: TextStyle(fontWeight: FontWeight.bold),
            ),
            subtitle: const Text('开启后，刷题答对会自动跳到下一题'),
            secondary: Container(
              width: 42,
              height: 42,
              decoration: BoxDecoration(
                color: const Color(0xFFE8F5E9),
                borderRadius: BorderRadius.circular(14),
              ),
              child: const Icon(
                Icons.skip_next,
                color: AppTheme.secondaryColor,
              ),
            ),
          ),
          const Divider(height: 8),
          SwitchListTile(
            value: _memorizeMode,
            onChanged: _updateMemorizeMode,
            contentPadding: EdgeInsets.zero,
            title: const Text(
              '背题模式',
              style: TextStyle(fontWeight: FontWeight.bold),
            ),
            subtitle: const Text('开启后，刷题页会直接显示参考答案和解析'),
            secondary: Container(
              width: 42,
              height: 42,
              decoration: BoxDecoration(
                color: const Color(0xFFE8F0FF),
                borderRadius: BorderRadius.circular(14),
              ),
              child: const Icon(Icons.visibility, color: AppTheme.primaryColor),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildAccountSection(Map<String, dynamic> profile) {
    return _buildSection(
      title: '账户',
      child: Column(
        children: <Widget>[
          _buildInfoRow(
            icon: Icons.badge_outlined,
            title: '用户 ID',
            value: (profile['userId'] ?? '-').toString(),
          ),
          const Divider(height: 24),
          _buildInfoRow(
            icon: Icons.workspace_premium_outlined,
            title: '学习等级',
            value: 'LV.${profile['level'] ?? 1}',
          ),
          const SizedBox(height: 18),
          SizedBox(
            width: double.infinity,
            child: OutlinedButton.icon(
              onPressed: _logout,
              icon: const Icon(Icons.logout),
              label: const Text('退出登录'),
              style: OutlinedButton.styleFrom(
                foregroundColor: const Color(0xFFBA1A1A),
                side: const BorderSide(color: Color(0xFFBA1A1A)),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildSection({required String title, required Widget child}) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(24),
        boxShadow: const <BoxShadow>[
          BoxShadow(
            color: Color(0x0A000000),
            blurRadius: 18,
            offset: Offset(0, 8),
          ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            title,
            style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 16),
          child,
        ],
      ),
    );
  }

  Widget _buildAvatar(String avatarUrl) {
    final bool hasAvatar =
        avatarUrl.startsWith('http://') || avatarUrl.startsWith('https://');
    return Container(
      width: 88,
      height: 88,
      decoration: BoxDecoration(
        color: const Color(0x1F0041D8),
        borderRadius: BorderRadius.circular(28),
      ),
      clipBehavior: Clip.antiAlias,
      child: hasAvatar
          ? Image.network(
              avatarUrl,
              fit: BoxFit.cover,
              errorBuilder:
                  (BuildContext context, Object error, StackTrace? stackTrace) {
                    return _buildAvatarFallback();
                  },
            )
          : _buildAvatarFallback(),
    );
  }

  Widget _buildAvatarFallback() {
    final String trimmedName = _nameController.text.trim();
    final String text = trimmedName.isEmpty
        ? 'B'
        : String.fromCharCode(trimmedName.runes.first);
    return Center(
      child: Text(
        text,
        style: const TextStyle(
          color: AppTheme.primaryColor,
          fontSize: 34,
          fontWeight: FontWeight.w900,
        ),
      ),
    );
  }

  Widget _buildInfoRow({
    required IconData icon,
    required String title,
    required String value,
  }) {
    return Row(
      children: <Widget>[
        Container(
          width: 40,
          height: 40,
          decoration: BoxDecoration(
            color: const Color(0xFFF3F4F5),
            borderRadius: BorderRadius.circular(14),
          ),
          child: Icon(icon, color: AppTheme.onSurfaceVariantColor),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Text(
            title,
            style: const TextStyle(fontWeight: FontWeight.bold),
          ),
        ),
        Text(value, style: const TextStyle(color: AppTheme.outlineColor)),
      ],
    );
  }
}
