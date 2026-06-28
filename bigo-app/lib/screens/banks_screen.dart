import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../core/api_service.dart';

class BanksScreen extends StatefulWidget {
  const BanksScreen({super.key, this.initialFilter = 'all'});

  final String initialFilter;

  @override
  State<BanksScreen> createState() => _BanksScreenState();
}

class _BanksScreenState extends State<BanksScreen> {
  final TextEditingController _searchController = TextEditingController();

  late String _filter;
  List<dynamic> _banks = <dynamic>[];
  bool _loading = true;

  // 视图模式：mine = 我的题库（平铺）；subjects = 学科目录（学科 > 章节 > 题库）
  String _viewMode = 'mine';
  List<dynamic> _subjects = <dynamic>[];
  bool _subjectsLoading = false;
  bool _subjectsLoaded = false;

  @override
  void initState() {
    super.initState();
    _filter = _normalizeFilter(widget.initialFilter);
    _loadBanks();
  }

  @override
  void didUpdateWidget(covariant BanksScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    final String nextFilter = _normalizeFilter(widget.initialFilter);
    if (nextFilter == _filter) {
      return;
    }
    setState(() {
      _filter = nextFilter;
      _viewMode = 'mine';
    });
    _loadBanks();
  }

  Future<void> _loadSubjects() async {
    setState(() {
      _subjectsLoading = true;
    });
    try {
      final List<dynamic> subjects = await ApiService.instance.getSubjects();
      if (!mounted) {
        return;
      }
      setState(() {
        _subjects = subjects;
        _subjectsLoaded = true;
      });
    } catch (exception) {
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    } finally {
      if (mounted) {
        setState(() {
          _subjectsLoading = false;
        });
      }
    }
  }

  void _switchView(String mode) {
    if (_filter == 'public' && mode == 'subjects') {
      _showMessage('公开题库暂不按个人学科目录展示');
      return;
    }
    if (_viewMode == mode) {
      return;
    }
    setState(() {
      _viewMode = mode;
    });
    if (mode == 'subjects' && !_subjectsLoaded) {
      _loadSubjects();
    }
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  Future<void> _loadBanks() async {
    setState(() {
      _loading = true;
    });
    try {
      final List<dynamic> banks = await ApiService.instance.getBanks(
        filter: _filter,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _banks = banks;
      });
    } catch (exception) {
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    } finally {
      if (mounted) {
        setState(() {
          _loading = false;
        });
      }
    }
  }

  Future<void> _showCreateDialog() async {
    final BuildContext parentContext = context;
    final TextEditingController nameController = TextEditingController();
    final TextEditingController descriptionController = TextEditingController();
    final TextEditingController tagsController = TextEditingController();
    bool isPublic = false;

    final bool? created = await showDialog<bool>(
      context: parentContext,
      builder: (BuildContext dialogContext) {
        bool submitting = false;
        return StatefulBuilder(
          builder: (BuildContext context, StateSetter setDialogState) {
            return AlertDialog(
              title: const Text('创建题库'),
              content: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    TextField(
                      controller: nameController,
                      decoration: const InputDecoration(labelText: '题库名称'),
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: descriptionController,
                      decoration: const InputDecoration(labelText: '题库描述'),
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: tagsController,
                      decoration: const InputDecoration(labelText: '标签（逗号分隔）'),
                    ),
                    const SizedBox(height: 8),
                    SwitchListTile(
                      contentPadding: EdgeInsets.zero,
                      title: const Text('公开题库'),
                      subtitle: const Text('所有登录用户都可以练习这个题库'),
                      value: isPublic,
                      onChanged: (bool value) {
                        setDialogState(() {
                          isPublic = value;
                        });
                      },
                    ),
                  ],
                ),
              ),
              actions: <Widget>[
                TextButton(
                  onPressed: submitting
                      ? null
                      : () => Navigator.of(dialogContext).pop(false),
                  child: const Text('取消'),
                ),
                FilledButton(
                  onPressed: submitting
                      ? null
                      : () async {
                          final String name = nameController.text.trim();
                          if (name.isEmpty) {
                            _showMessage('题库名称不能为空');
                            return;
                          }

                          setDialogState(() {
                            submitting = true;
                          });

                          bool shouldCloseDialog = false;
                          try {
                            await ApiService.instance.createBank(
                              name: name,
                              description: descriptionController.text.trim(),
                              tags: tagsController.text
                                  .split(',')
                                  .map((String e) => e.trim())
                                  .where((String e) => e.isNotEmpty)
                                  .toList(),
                              isPublic: isPublic,
                            );
                            shouldCloseDialog = true;
                            if (dialogContext.mounted) {
                              Navigator.of(dialogContext).pop(true);
                            }
                          } catch (exception) {
                            if (parentContext.mounted) {
                              _showMessage(
                                exception.toString().replaceFirst(
                                  'ApiException: ',
                                  '',
                                ),
                              );
                            }
                          } finally {
                            if (!shouldCloseDialog && dialogContext.mounted) {
                              setDialogState(() {
                                submitting = false;
                              });
                            }
                          }
                        },
                  child: submitting
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Text('创建'),
                ),
              ],
            );
          },
        );
      },
    );

    nameController.dispose();
    descriptionController.dispose();
    tagsController.dispose();

    if (created == true) {
      await _loadBanks();
    }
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
    final List<dynamic> displayBanks = _banks.where((dynamic item) {
      if (_searchController.text.trim().isEmpty) {
        return true;
      }
      final String name = (item['name'] ?? '').toString();
      return name.contains(_searchController.text.trim());
    }).toList();

    return Scaffold(
      appBar: AppBar(
        title: Text(
          _filter == 'public' ? '公开题库' : '我的题库',
          style: const TextStyle(fontWeight: FontWeight.bold),
        ),
        centerTitle: false,
        actions: <Widget>[
          IconButton(
            icon: const Icon(Icons.add_circle_outline),
            onPressed: _showCreateDialog,
            tooltip: '创建题库',
          ),
          IconButton(icon: const Icon(Icons.refresh), onPressed: _loadBanks),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _viewMode == 'mine' ? _loadBanks : _loadSubjects,
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(20.0),
          child: Column(
            children: <Widget>[
              _buildViewToggle(),
              const SizedBox(height: 16),
              if (_viewMode == 'mine') ...<Widget>[
                TextField(
                  controller: _searchController,
                  onChanged: (_) => setState(() {}),
                  decoration: InputDecoration(
                    hintText: _filter == 'public' ? '搜索公开题库...' : '搜索我的题库...',
                    prefixIcon: const Icon(
                      Icons.search,
                      color: Color(0xFF747687),
                    ),
                    filled: true,
                    fillColor: const Color(0xFFF3F4F5),
                    border: OutlineInputBorder(
                      borderRadius: BorderRadius.circular(16),
                      borderSide: BorderSide.none,
                    ),
                  ),
                ),
                const SizedBox(height: 16),
                SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  child: Row(
                    children: <Widget>[
                      _buildFilterChip('全部题库', 'all'),
                      const SizedBox(width: 12),
                      _buildFilterChip('公开题库', 'public'),
                      const SizedBox(width: 12),
                      _buildFilterChip('进行中', 'in_progress'),
                      const SizedBox(width: 12),
                      _buildFilterChip('已收藏', 'favorite'),
                      const SizedBox(width: 12),
                      _buildFilterChip('待回顾', 'review'),
                    ],
                  ),
                ),
                const SizedBox(height: 24),
                if (_loading)
                  const Padding(
                    padding: EdgeInsets.only(top: 40),
                    child: CircularProgressIndicator(),
                  )
                else if (displayBanks.isEmpty)
                  const Padding(
                    padding: EdgeInsets.only(top: 40),
                    child: Text('暂无题库数据'),
                  )
                else
                  ...displayBanks.map((dynamic bank) {
                    return Padding(
                      padding: const EdgeInsets.only(bottom: 16),
                      child: GestureDetector(
                        onTap: () => context.push('/bank_detail/${bank['id']}'),
                        child: _buildBankCard(bank as Map<String, dynamic>),
                      ),
                    );
                  }),
              ] else
                _buildSubjectsView(),
              const SizedBox(height: 40),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildFilterChip(String label, String filter) {
    final bool selected = _filter == filter;
    return GestureDetector(
      onTap: () {
        if (_filter == filter) {
          return;
        }
        setState(() {
          _filter = filter;
          _viewMode = 'mine';
        });
        _loadBanks();
      },
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 10),
        decoration: BoxDecoration(
          color: selected ? const Color(0xFF0041D8) : const Color(0xFFE7E8E9),
          borderRadius: BorderRadius.circular(20),
        ),
        child: Text(
          label,
          style: TextStyle(
            color: selected ? Colors.white : const Color(0xFF434655),
            fontWeight: FontWeight.bold,
            fontSize: 14,
          ),
        ),
      ),
    );
  }

  String _normalizeFilter(String value) {
    switch (value) {
      case 'favorite':
      case 'in_progress':
      case 'review':
      case 'public':
      case 'all':
        return value;
      default:
        return 'all';
    }
  }

  Widget _buildViewToggle() {
    return Container(
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: const Color(0xFFF3F4F5),
        borderRadius: BorderRadius.circular(14),
      ),
      child: Row(
        children: <Widget>[
          _buildToggleSegment('我的题库', 'mine'),
          _buildToggleSegment('学科目录', 'subjects'),
        ],
      ),
    );
  }

  Widget _buildToggleSegment(String label, String mode) {
    final bool selected = _viewMode == mode;
    return Expanded(
      child: GestureDetector(
        onTap: () => _switchView(mode),
        child: Container(
          padding: const EdgeInsets.symmetric(vertical: 10),
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: selected ? Colors.white : Colors.transparent,
            borderRadius: BorderRadius.circular(10),
            boxShadow: selected
                ? <BoxShadow>[
                    BoxShadow(
                      color: Colors.black.withOpacity(0.06),
                      blurRadius: 6,
                    ),
                  ]
                : null,
          ),
          child: Text(
            label,
            style: TextStyle(
              fontWeight: FontWeight.bold,
              color: selected
                  ? const Color(0xFF0041D8)
                  : const Color(0xFF747687),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildSubjectsView() {
    if (_subjectsLoading) {
      return const Padding(
        padding: EdgeInsets.only(top: 40),
        child: CircularProgressIndicator(),
      );
    }
    if (_subjects.isEmpty) {
      return const Padding(
        padding: EdgeInsets.only(top: 40),
        child: Text('暂无学科目录'),
      );
    }
    return Column(
      children: _subjects.map((dynamic raw) {
        final Map<String, dynamic> subject = Map<String, dynamic>.from(
          raw as Map,
        );
        final List<dynamic> categories =
            subject['categories'] as List<dynamic>? ?? <dynamic>[];
        return Card(
          margin: const EdgeInsets.only(bottom: 12),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(16),
          ),
          child: ExpansionTile(
            leading: const Icon(
              Icons.collections_bookmark,
              color: Color(0xFF0041D8),
            ),
            title: Text(
              (subject['name'] ?? '').toString(),
              style: const TextStyle(fontWeight: FontWeight.bold),
            ),
            subtitle: Text('${categories.length} 个章节'),
            childrenPadding: const EdgeInsets.only(
              left: 8,
              right: 8,
              bottom: 8,
            ),
            children: categories.map((dynamic c) {
              final Map<String, dynamic> category = Map<String, dynamic>.from(
                c as Map,
              );
              final List<dynamic> banks =
                  category['banks'] as List<dynamic>? ?? <dynamic>[];
              return ExpansionTile(
                leading: const Icon(
                  Icons.folder_outlined,
                  color: Color(0xFF747687),
                ),
                title: Text((category['name'] ?? '').toString()),
                subtitle: Text('${banks.length} 个题库'),
                children: banks.map((dynamic b) {
                  final Map<String, dynamic> bank = Map<String, dynamic>.from(
                    b as Map,
                  );
                  final int progress = _asInt(bank['progress']);
                  return ListTile(
                    leading: const Icon(
                      Icons.menu_book,
                      color: Color(0xFF0041D8),
                    ),
                    title: Text((bank['name'] ?? '').toString()),
                    subtitle: Text(
                      '已学 ${_asInt(bank['studiedCount'])} / ${_asInt(bank['totalCount'])} · $progress%',
                    ),
                    trailing: const Icon(Icons.chevron_right),
                    onTap: () => context.push('/bank_detail/${bank['id']}'),
                  );
                }).toList(),
              );
            }).toList(),
          ),
        );
      }).toList(),
    );
  }

  Future<void> _toggleFavorite(Map<String, dynamic> bank) async {
    final String bankId = (bank['id'] ?? '').toString();
    if (bankId.isEmpty) {
      return;
    }
    try {
      final bool newVal = await ApiService.instance.toggleFavorite(bankId);
      setState(() {
        bank['favorite'] = newVal;
      });
    } catch (exception) {
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    }
  }

  Widget _buildBankCard(Map<String, dynamic> bank) {
    final int progress = _asInt(bank['progress']);
    final int studied = _asInt(bank['studiedCount']);
    final int total = _asInt(bank['totalCount']);
    final List<dynamic> tags = (bank['tags'] as List<dynamic>? ?? <dynamic>[]);

    return Container(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(24),
        border: Border.all(color: Colors.grey.withOpacity(0.2)),
        boxShadow: <BoxShadow>[
          BoxShadow(color: Colors.black.withOpacity(0.02), blurRadius: 10),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Container(
            height: 120,
            decoration: const BoxDecoration(
              color: Color(0xFFDDE1FF),
              borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
            ),
            child: Stack(
              children: <Widget>[
                const Center(
                  child: Icon(
                    Icons.menu_book,
                    size: 48,
                    color: Color(0xFF0041D8),
                  ),
                ),
                if (bank['isOwner'] != false)
                  Positioned(
                    top: 8,
                    right: 8,
                    child: GestureDetector(
                      onTap: () => _toggleFavorite(bank),
                      child: Icon(
                        bank['favorite'] == true
                            ? Icons.star_rounded
                            : Icons.star_border_rounded,
                        color: bank['favorite'] == true
                            ? const Color(0xFFF9901F)
                            : const Color(0xFFBABBBD),
                        size: 28,
                      ),
                    ),
                  ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Row(
                  children: <Widget>[
                    if (bank['isPublic'] == true) ...<Widget>[
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 8,
                          vertical: 2,
                        ),
                        decoration: BoxDecoration(
                          color: const Color(0xFFE9F8EE),
                          borderRadius: BorderRadius.circular(4),
                        ),
                        child: const Text(
                          '公开',
                          style: TextStyle(
                            fontSize: 10,
                            color: Color(0xFF0A7A35),
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                      ),
                      const SizedBox(width: 6),
                    ],
                    if (tags.isNotEmpty)
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 8,
                          vertical: 2,
                        ),
                        decoration: BoxDecoration(
                          color: const Color(0xFF6FFB85),
                          borderRadius: BorderRadius.circular(4),
                        ),
                        child: Text(
                          tags.first.toString(),
                          style: const TextStyle(
                            fontSize: 10,
                            color: Color(0xFF00732A),
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                      ),
                    const Spacer(),
                    Text(
                      '已学 $studied / $total',
                      style: const TextStyle(
                        fontSize: 12,
                        color: Color(0xFF747687),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                Text(
                  (bank['name'] ?? '').toString(),
                  style: const TextStyle(
                    fontSize: 18,
                    fontWeight: FontWeight.bold,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  (bank['description'] ?? '').toString(),
                  style: const TextStyle(
                    fontSize: 14,
                    color: Color(0xFF434655),
                  ),
                ),
                const SizedBox(height: 20),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: <Widget>[
                    Text(
                      '$progress%',
                      style: const TextStyle(
                        fontSize: 32,
                        fontWeight: FontWeight.w900,
                        color: Color(0xFF0041D8),
                        height: 1,
                      ),
                    ),
                    const Spacer(),
                    const Row(
                      children: <Widget>[
                        Text(
                          '继续学习',
                          style: TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.bold,
                            color: Color(0xFF0041D8),
                          ),
                        ),
                        Icon(
                          Icons.arrow_forward,
                          size: 16,
                          color: Color(0xFF0041D8),
                        ),
                      ],
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                LinearProgressIndicator(
                  value: progress / 100,
                  backgroundColor: const Color(0xFFE1E3E4),
                  valueColor: const AlwaysStoppedAnimation<Color>(
                    Color(0xFF0041D8),
                  ),
                  borderRadius: BorderRadius.circular(4),
                  minHeight: 8,
                ),
              ],
            ),
          ),
        ],
      ),
    );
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
}
