import 'package:flutter/material.dart';

import '../core/api_service.dart';
import '../widgets/simple_markdown.dart';

class AiScreen extends StatefulWidget {
  const AiScreen({
    super.key,
    this.initialContext,
    this.contextTitle,
    this.contextBankId,
  });

  final String? initialContext;
  final String? contextTitle;
  final int? contextBankId;

  @override
  State<AiScreen> createState() => _AiScreenState();
}

class _AiScreenState extends State<AiScreen> {
  final TextEditingController _inputController = TextEditingController();
  final ScrollController _scrollController = ScrollController();

  List<Map<String, dynamic>> _messages = <Map<String, dynamic>>[];
  bool _loading = true;
  bool _sending = false;
  int? _sessionId;

  List<dynamic> _banks = <dynamic>[];
  int? _selectedBankId;
  String _selectedBankName = '';

  String get _contextText => (widget.initialContext ?? '').trim();

  @override
  void initState() {
    super.initState();
    _loadHistory();
    if (_contextText.isEmpty) {
      _loadBanks();
    }
  }

  Future<void> _loadBanks() async {
    try {
      final List<dynamic> banks = await ApiService.instance.getBanks();
      if (!mounted) {
        return;
      }
      setState(() {
        _banks = banks;
      });
    } catch (_) {
      // 题库加载失败不阻塞聊天
    }
  }

  @override
  void dispose() {
    _inputController.dispose();
    _scrollController.dispose();
    super.dispose();
  }

  Future<void> _loadHistory() async {
    setState(() {
      _loading = true;
    });
    try {
      final Map<String, dynamic> data = await ApiService.instance.chatHistory();
      final List<dynamic> sessions =
          data['sessions'] as List<dynamic>? ?? <dynamic>[];

      List<Map<String, dynamic>> messages = <Map<String, dynamic>>[];
      int? latestSessionId;
      if (sessions.isNotEmpty) {
        // 取最近一个会话（sessionId 最大）作为当前会话延续
        final List<Map<String, dynamic>> sessionList =
            sessions
                .map((dynamic s) => Map<String, dynamic>.from(s as Map))
                .toList()
              ..sort(
                (Map<String, dynamic> a, Map<String, dynamic> b) =>
                    _asInt(a['sessionId']).compareTo(_asInt(b['sessionId'])),
              );
        final Map<String, dynamic> latest = sessionList.last;
        final int sid = _asInt(latest['sessionId']);
        latestSessionId = sid == 0 ? null : sid;
        final List<dynamic> rawMessages =
            latest['messages'] as List<dynamic>? ?? <dynamic>[];
        messages = rawMessages
            .map(
              (dynamic m) =>
                  _normalizeMessage(Map<String, dynamic>.from(m as Map)),
            )
            .toList();
      }

      if (!mounted) {
        return;
      }
      setState(() {
        _messages = messages;
        _sessionId = latestSessionId;
      });
      _scrollToBottom();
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

  Future<void> _sendMessage() async {
    if (_sending) {
      return;
    }
    final String text = _inputController.text.trim();
    if (text.isEmpty) {
      return;
    }

    setState(() {
      _sending = true;
      _messages = <Map<String, dynamic>>[
        ..._messages,
        <String, dynamic>{
          'role': 'user',
          'content': text,
          'createdAt': DateTime.now().toIso8601String(),
        },
      ];
    });
    _inputController.clear();
    _scrollToBottom();

    try {
      String payloadText;
      if (_contextText.isNotEmpty) {
        payloadText = '[当前上下文]\n$_contextText\n\n[用户问题]\n$text';
      } else if (_selectedBankName.isNotEmpty) {
        payloadText = '[题库：$_selectedBankName]\n$text';
      } else {
        payloadText = text;
      }
      final Map<String, dynamic> data = await ApiService.instance.chat(
        message: payloadText,
        sessionId: _sessionId,
      );
      if (!mounted) {
        return;
      }

      final int sid = _asInt(data['sessionId']);
      if (sid != 0) {
        _sessionId = sid;
      }

      setState(() {
        _messages = <Map<String, dynamic>>[
          ..._messages,
          <String, dynamic>{
            'role': 'assistant',
            'content': (data['reply'] ?? '').toString(),
            'createdAt': DateTime.now().toIso8601String(),
          },
        ];
      });
      _scrollToBottom();
    } catch (exception) {
      _showMessage(exception.toString().replaceFirst('ApiException: ', ''));
    } finally {
      if (mounted) {
        setState(() {
          _sending = false;
        });
      }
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

  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scrollController.hasClients) {
        return;
      }
      _scrollController.animateTo(
        _scrollController.position.maxScrollExtent + 120,
        duration: const Duration(milliseconds: 250),
        curve: Curves.easeOut,
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: const Color(0xFFF8F9FA),
      appBar: AppBar(
        title: const Text(
          'AI 助教',
          style: TextStyle(
            fontWeight: FontWeight.bold,
            color: Color(0xFF0041D8),
          ),
        ),
        centerTitle: true,
        actions: <Widget>[
          IconButton(icon: const Icon(Icons.history), onPressed: _loadHistory),
        ],
      ),
      body: Column(
        children: <Widget>[
          if (_contextText.isNotEmpty)
            Container(
              width: double.infinity,
              margin: const EdgeInsets.fromLTRB(16, 12, 16, 0),
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: const Color(0xFFEAF1FF),
                borderRadius: BorderRadius.circular(14),
                border: Border.all(
                  color: const Color(0xFF0041D8).withOpacity(0.12),
                ),
              ),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  const Icon(
                    Icons.auto_awesome,
                    color: Color(0xFF0041D8),
                    size: 18,
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      widget.contextTitle?.trim().isNotEmpty == true
                          ? widget.contextTitle!.trim()
                          : '已附带当前上下文',
                      style: const TextStyle(
                        color: Color(0xFF0041D8),
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          Expanded(
            child: _loading
                ? const Center(child: CircularProgressIndicator())
                : ListView.builder(
                    controller: _scrollController,
                    padding: const EdgeInsets.all(20.0),
                    itemCount: _messages.length + (_sending ? 1 : 0),
                    itemBuilder: (BuildContext context, int index) {
                      if (index >= _messages.length) {
                        return _buildAiMessage('正在思考中...');
                      }
                      final Map<String, dynamic> item = _messages[index];
                      final bool isUser = _isUserMessage(item);
                      if (isUser) {
                        return Padding(
                          padding: const EdgeInsets.only(bottom: 24),
                          child: _buildUserMessage(
                            (item['content'] ?? '').toString(),
                          ),
                        );
                      }

                      final Map<String, dynamic>? insight =
                          _asStringMap(item['insight']);
                      return Padding(
                        padding: const EdgeInsets.only(bottom: 24),
                        child: _buildAiMessage(
                          (item['content'] ?? '').toString(),
                          insightTitle: insight?['title']?.toString(),
                          insightContent: insight?['content']?.toString(),
                        ),
                      );
                    },
                  ),
          ),
          if (_contextText.isEmpty && _banks.isNotEmpty) _buildBankSelector(),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: Colors.white,
              boxShadow: <BoxShadow>[
                BoxShadow(
                  color: Colors.black.withOpacity(0.05),
                  blurRadius: 10,
                  offset: const Offset(0, -4),
                ),
              ],
            ),
            child: SafeArea(
              child: Row(
                children: <Widget>[
                  IconButton(
                    icon: const Icon(
                      Icons.add_photo_alternate_outlined,
                      color: Color(0xFF747687),
                    ),
                    tooltip: '图片问答',
                    onPressed: () {
                      _showMessage('当前 AI 聊天暂不支持图片，请先用文字描述图片内容');
                    },
                  ),
                  Expanded(
                    child: Container(
                      padding: const EdgeInsets.symmetric(horizontal: 16),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF3F4F5),
                        borderRadius: BorderRadius.circular(24),
                      ),
                      child: TextField(
                        controller: _inputController,
                        minLines: 1,
                        maxLines: 4,
                        decoration: const InputDecoration(
                          hintText: '向 AI 助教提问...',
                          border: InputBorder.none,
                          isDense: true,
                          contentPadding: EdgeInsets.symmetric(vertical: 12),
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Container(
                    decoration: const BoxDecoration(
                      color: Color(0xFF0041D8),
                      shape: BoxShape.circle,
                    ),
                    child: IconButton(
                      icon: _sending
                          ? const SizedBox(
                              width: 16,
                              height: 16,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                color: Colors.white,
                              ),
                            )
                          : const Icon(Icons.arrow_upward, color: Colors.white),
                      onPressed: _sending ? null : _sendMessage,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildBankSelector() {
    return Container(
      margin: const EdgeInsets.fromLTRB(16, 8, 16, 0),
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: const Color(0xFFF3F4F5),
        borderRadius: BorderRadius.circular(12),
      ),
      child: DropdownButtonHideUnderline(
        child: DropdownButton<int?>(
          isExpanded: true,
          value: _selectedBankId,
          hint: const Text('选择题库作为上下文（可选）'),
          items: <DropdownMenuItem<int?>>[
            const DropdownMenuItem<int?>(value: null, child: Text('不指定题库')),
            ..._banks.map((dynamic bank) {
              final Map<String, dynamic> b = bank as Map<String, dynamic>;
              return DropdownMenuItem<int?>(
                value: b['id'] as int?,
                child: Text((b['name'] ?? '').toString()),
              );
            }),
          ],
          onChanged: (int? value) {
            setState(() {
              _selectedBankId = value;
              _selectedBankName = value == null
                  ? ''
                  : (_banks.firstWhere(
                              (dynamic b) => (b as Map)['id'] == value,
                              orElse: () => <String, dynamic>{},
                            )['name'] ??
                            '')
                        .toString();
            });
          },
        ),
      ),
    );
  }

  Widget _buildUserMessage(String text, {bool hasImage = false}) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.end,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        ConstrainedBox(
          constraints: BoxConstraints(
            maxWidth: MediaQuery.of(context).size.width * 0.72,
          ),
          child: Container(
            padding: const EdgeInsets.all(16),
            decoration: const BoxDecoration(
              color: Color(0xFF0041D8),
              borderRadius: BorderRadius.only(
                topLeft: Radius.circular(20),
                bottomLeft: Radius.circular(20),
                bottomRight: Radius.circular(4),
                topRight: Radius.circular(20),
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: <Widget>[
                if (hasImage)
                  Container(
                    margin: const EdgeInsets.only(bottom: 8),
                    height: 100,
                    width: 150,
                    decoration: BoxDecoration(
                      color: Colors.white.withOpacity(0.2),
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: const Icon(
                      Icons.image,
                      color: Colors.white,
                      size: 40,
                    ),
                  ),
                SimpleMarkdown(
                  text,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 15,
                    height: 1.5,
                  ),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(width: 12),
        const CircleAvatar(
          radius: 16,
          backgroundColor: Color(0xFFE7E8E9),
          child: Icon(Icons.person, size: 20, color: Color(0xFF747687)),
        ),
      ],
    );
  }

  Widget _buildAiMessage(
    String text, {
    String? insightTitle,
    String? insightContent,
  }) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Container(
          width: 32,
          height: 32,
          decoration: BoxDecoration(
            color: const Color(0xFF2D5CF7),
            borderRadius: BorderRadius.circular(10),
          ),
          child: const Icon(Icons.psychology, color: Colors.white, size: 20),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Container(
                padding: const EdgeInsets.all(16),
                decoration: const BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.only(
                    topRight: Radius.circular(20),
                    bottomLeft: Radius.circular(20),
                    bottomRight: Radius.circular(20),
                    topLeft: Radius.circular(4),
                  ),
                ),
                child: SimpleMarkdown(
                  text,
                  style: const TextStyle(
                    color: Color(0xFF191C1D),
                    fontSize: 15,
                    height: 1.6,
                  ),
                ),
              ),
              if (insightTitle != null && insightContent != null) ...<Widget>[
                const SizedBox(height: 12),
                Container(
                  padding: const EdgeInsets.all(16),
                  decoration: BoxDecoration(
                    color: const Color(0xFFE3F2FD),
                    borderRadius: BorderRadius.circular(16),
                    border: Border.all(
                      color: const Color(0xFF0041D8).withOpacity(0.1),
                    ),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Row(
                        children: <Widget>[
                          const Icon(
                            Icons.lightbulb_outline,
                            color: Color(0xFF0041D8),
                            size: 16,
                          ),
                          const SizedBox(width: 8),
                          Text(
                            insightTitle,
                            style: const TextStyle(
                              color: Color(0xFF0041D8),
                              fontWeight: FontWeight.bold,
                              fontSize: 14,
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 8),
                      SimpleMarkdown(
                        insightContent,
                        style: const TextStyle(
                          color: Color(0xFF434655),
                          fontSize: 13,
                          height: 1.5,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }

  Map<String, dynamic> _normalizeMessage(Map<String, dynamic> message) {
    return <String, dynamic>{
      ...message,
      'role': _normalizeRole(message['role'] ?? message['roleType']),
    };
  }

  bool _isUserMessage(Map<String, dynamic> message) {
    return _normalizeRole(message['role'] ?? message['roleType']) == 'user';
  }

  String _normalizeRole(dynamic value) {
    final String role = (value ?? '').toString().trim().toLowerCase();
    final String compact = role.replaceAll(
      RegExp(r'[^a-z0-9\u4e00-\u9fa5]'),
      '',
    );

    if (role == 'user' ||
        role == 'human' ||
        role == 'me' ||
        role == '我' ||
        compact == 'roleuser' ||
        compact.endsWith('user')) {
      return 'user';
    }
    if (role == 'assistant' ||
        role == 'ai' ||
        role == 'bot' ||
        role == 'model' ||
        role == '助手' ||
        compact == 'roleassistant' ||
        compact.endsWith('assistant')) {
      return 'assistant';
    }
    if (role == 'system' || compact.endsWith('system')) {
      return 'system';
    }
    return role;
  }

  Map<String, dynamic>? _asStringMap(dynamic value) {
    if (value is Map<String, dynamic>) {
      return value;
    }
    if (value is Map) {
      return Map<String, dynamic>.from(value);
    }
    return null;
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
