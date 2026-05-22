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

  String get _contextText => (widget.initialContext ?? '').trim();

  @override
  void initState() {
    super.initState();
    _loadHistory();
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
      final List<dynamic> list = data['list'] as List<dynamic>? ?? <dynamic>[];
      final List<Map<String, dynamic>> converted = list
          .map((dynamic item) => Map<String, dynamic>.from(item as Map))
          .toList();

      if (!mounted) {
        return;
      }
      setState(() {
        _messages = converted;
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
          'created_at': DateTime.now().toIso8601String(),
        },
      ];
    });
    _inputController.clear();
    _scrollToBottom();

    try {
      final String payloadText = _contextText.isEmpty
          ? text
          : '[当前上下文]\n$_contextText\n\n[用户问题]\n$text';
      final Map<String, dynamic> data = await ApiService.instance.chat(
        message: payloadText,
        sessionId: _sessionId,
        contextBankId: widget.contextBankId,
      );
      if (!mounted) {
        return;
      }

      _sessionId = _asInt(data['session_id']);

      final Map<String, dynamic>? insight =
          data['insight'] as Map<String, dynamic>?;

      setState(() {
        _messages = <Map<String, dynamic>>[
          ..._messages,
          <String, dynamic>{
            'role': 'ai',
            'content': (data['content'] ?? '').toString(),
            'insight': insight,
            'created_at': DateTime.now().toIso8601String(),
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
                      final bool isUser = (item['role'] ?? '') == 'user';
                      if (isUser) {
                        return Padding(
                          padding: const EdgeInsets.only(bottom: 24),
                          child: _buildUserMessage(
                            (item['content'] ?? '').toString(),
                          ),
                        );
                      }

                      final Map<String, dynamic>? insight =
                          item['insight'] as Map<String, dynamic>?;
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
                    onPressed: () {},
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

  Widget _buildUserMessage(String text, {bool hasImage = false}) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.end,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Flexible(
          child: Container(
            padding: const EdgeInsets.all(16),
            decoration: const BoxDecoration(
              color: Color(0xFF0041D8),
              borderRadius: BorderRadius.only(
                topLeft: Radius.circular(20),
                bottomLeft: Radius.circular(20),
                bottomRight: Radius.circular(20),
                topRight: Radius.circular(4),
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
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
