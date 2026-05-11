import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../core/api_service.dart';

class BanksScreen extends StatefulWidget {
  const BanksScreen({super.key});

  @override
  State<BanksScreen> createState() => _BanksScreenState();
}

class _BanksScreenState extends State<BanksScreen> {
  final TextEditingController _searchController = TextEditingController();

  String _filter = 'all';
  List<dynamic> _banks = <dynamic>[];
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _loadBanks();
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
      final List<dynamic> banks = await ApiService.instance.getBanks(filter: _filter);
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
                      decoration: const InputDecoration(
                        labelText: '标签（逗号分隔）',
                      ),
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
                            );
                            shouldCloseDialog = true;
                            if (dialogContext.mounted) {
                              Navigator.of(dialogContext).pop(true);
                            }
                          } catch (exception) {
                            if (parentContext.mounted) {
                              _showMessage(
                                exception.toString().replaceFirst('ApiException: ', ''),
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
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(message)),
    );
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
        title: const Text('我的题库', style: TextStyle(fontWeight: FontWeight.bold)),
        centerTitle: false,
        actions: <Widget>[
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: _loadBanks,
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _loadBanks,
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(20.0),
          child: Column(
            children: <Widget>[
              TextField(
                controller: _searchController,
                onChanged: (_) => setState(() {}),
                decoration: InputDecoration(
                  hintText: '搜索我的题库...',
                  prefixIcon: const Icon(Icons.search, color: Color(0xFF747687)),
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
                    _buildFilterChip('进行中', 'in_progress'),
                    const SizedBox(width: 12),
                    _buildFilterChip('已收藏', 'favorites'),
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
              const SizedBox(height: 40),
            ],
          ),
        ),
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: _showCreateDialog,
        backgroundColor: const Color(0xFF0041D8),
        child: const Icon(Icons.add, color: Colors.white),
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

  Widget _buildBankCard(Map<String, dynamic> bank) {
    final int progress = _asInt(bank['progress']);
    final int studied = _asInt(bank['studied_count']);
    final int total = _asInt(bank['total_count']);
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
            child: const Center(
              child: Icon(Icons.menu_book, size: 48, color: Color(0xFF0041D8)),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Row(
                  children: <Widget>[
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
                      style:
                          const TextStyle(fontSize: 12, color: Color(0xFF747687)),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                Text(
                  (bank['name'] ?? '').toString(),
                  style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 4),
                Text(
                  (bank['description'] ?? '').toString(),
                  style: const TextStyle(fontSize: 14, color: Color(0xFF434655)),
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
                        Icon(Icons.arrow_forward, size: 16, color: Color(0xFF0041D8)),
                      ],
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                LinearProgressIndicator(
                  value: progress / 100,
                  backgroundColor: const Color(0xFFE1E3E4),
                  valueColor: const AlwaysStoppedAnimation<Color>(Color(0xFF0041D8)),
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

