import 'dart:io';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:file_picker/file_picker.dart';
import 'package:open_filex/open_filex.dart';
import 'package:path_provider/path_provider.dart';

import '../core/api_service.dart';
import '../widgets/simple_markdown.dart';

class BankDetailScreen extends StatefulWidget {
  const BankDetailScreen({super.key, required this.id});

  final String id;

  @override
  State<BankDetailScreen> createState() => _BankDetailScreenState();
}

class _BankDetailScreenState extends State<BankDetailScreen> {
  late Future<Map<String, dynamic>> _future;

  @override
  void initState() {
    super.initState();
    _future = ApiService.instance.getBankDetail(widget.id);
  }

  Future<void> _reload() async {
    setState(() {
      _future = ApiService.instance.getBankDetail(widget.id);
    });
    await _future;
  }

  Future<void> _deleteBank() async {
    final bool? confirmed = await showDialog<bool>(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          title: const Text('删除题库'),
          content: const Text('删除后不可恢复，是否确认删除该题库？'),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('取消'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              style: FilledButton.styleFrom(
                backgroundColor: const Color(0xFFBA1A1A),
              ),
              child: const Text('删除'),
            ),
          ],
        );
      },
    );
    if (confirmed != true) {
      return;
    }

    try {
      await ApiService.instance.deleteBank(widget.id);
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('题库已删除')));
      context.pop();
    } catch (exception) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            exception.toString().replaceFirst('ApiException: ', ''),
          ),
        ),
      );
    }
  }

  Future<void> _importQuestionsFromDocument() async {
    bool loadingDialogShown = false;
    try {
      final FilePickerResult? picked = await FilePicker.platform.pickFiles(
        type: FileType.custom,
        allowMultiple: true,
        withData: true,
        allowedExtensions: <String>['docx', 'pdf', 'txt', 'json', 'md'],
      );
      if (picked == null || picked.files.isEmpty) {
        return;
      }

      if (!mounted) {
        return;
      }

      showDialog<void>(
        context: context,
        barrierDismissible: false,
        builder: (BuildContext context) {
          return AlertDialog(
            content: Row(
              children: <Widget>[
                const SizedBox(
                  width: 22,
                  height: 22,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                const SizedBox(width: 14),
                Expanded(child: Text('正在导入 ${picked.files.length} 个文件...')),
              ],
            ),
          );
        },
      );
      loadingDialogShown = true;

      int detected = 0;
      int imported = 0;
      int failedQuestions = 0;
      int failedFiles = 0;
      final List<String> reasons = <String>[];

      for (final PlatformFile file in picked.files) {
        final List<int> bytes = file.bytes?.toList() ?? <int>[];
        if (bytes.isEmpty) {
          failedFiles += 1;
          reasons.add('${file.name}: 未读取到文件内容');
          continue;
        }

        try {
          final Map<String, dynamic> result = await ApiService.instance
              .importQuestionsByDocument(
                bankId: widget.id,
                fileBytes: bytes,
                fileName: file.name,
              );
          detected += _asInt(result['detectedCount']);
          imported += _asInt(result['importedCount']);
          failedQuestions += _asInt(result['failedCount']);

          final List<dynamic> fileReasons =
              result['failureReasons'] as List<dynamic>? ?? <dynamic>[];
          for (final dynamic reason in fileReasons) {
            final String text = reason.toString().trim();
            if (text.isNotEmpty) {
              reasons.add('${file.name}: $text');
            }
          }
        } catch (exception) {
          failedFiles += 1;
          reasons.add(
            '${file.name}: ${exception.toString().replaceFirst('ApiException: ', '')}',
          );
        }
      }

      if (!mounted) {
        return;
      }
      Navigator.of(context, rootNavigator: true).pop();
      loadingDialogShown = false;

      final String failedFileText = failedFiles > 0
          ? '，失败文件 $failedFiles 个'
          : '';
      final String summary =
          '处理 ${picked.files.length} 个文件，识别 $detected 题，导入成功 $imported 题，失败 $failedQuestions 题$failedFileText';
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(summary)));

      if ((failedQuestions > 0 || failedFiles > 0) && reasons.isNotEmpty) {
        await showDialog<void>(
          context: context,
          builder: (BuildContext dialogContext) {
            return AlertDialog(
              title: const Text('部分题目导入失败'),
              content: SizedBox(
                width: 420,
                child: SingleChildScrollView(
                  child: Text(reasons.take(20).join('\n')),
                ),
              ),
              actions: <Widget>[
                TextButton(
                  onPressed: () => Navigator.of(dialogContext).pop(),
                  child: const Text('知道了'),
                ),
              ],
            );
          },
        );
      }

      await _reload();
    } catch (exception) {
      if (!mounted) {
        return;
      }
      if (loadingDialogShown) {
        final NavigatorState navigator = Navigator.of(
          context,
          rootNavigator: true,
        );
        if (navigator.canPop()) {
          navigator.pop();
        }
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            exception.toString().replaceFirst('ApiException: ', ''),
          ),
        ),
      );
    }
  }

  Future<List<PlatformUploadFile>> _pickAiImportFiles(String title) async {
    final FilePickerResult? picked = await FilePicker.platform.pickFiles(
      type: FileType.custom,
      allowMultiple: true,
      withData: true,
      dialogTitle: title,
      allowedExtensions: <String>[
        'png',
        'jpg',
        'jpeg',
        'webp',
        'txt',
        'md',
        'docx',
        'pdf',
      ],
    );
    if (picked == null || picked.files.isEmpty) {
      return <PlatformUploadFile>[];
    }

    final List<PlatformUploadFile> files = <PlatformUploadFile>[];
    for (final PlatformFile file in picked.files) {
      final List<int> bytes = file.bytes?.toList() ?? <int>[];
      if (bytes.isEmpty) {
        continue;
      }
      files.add(PlatformUploadFile(name: file.name, bytes: bytes));
    }
    return files;
  }

  Future<void> _importQuestionsWithAI() async {
    bool loadingDialogShown = false;
    try {
      final List<PlatformUploadFile> questionFiles = await _pickAiImportFiles(
        '选择题目材料',
      );
      if (questionFiles.isEmpty) {
        return;
      }

      if (!mounted) {
        return;
      }
      final bool? withAnswers = await showDialog<bool>(
        context: context,
        builder: (BuildContext context) {
          return AlertDialog(
            title: const Text('答案材料'),
            content: const Text('是否继续选择答案、解析或参考资料？不选择也可以直接解析题目。'),
            actions: <Widget>[
              TextButton(
                onPressed: () => Navigator.of(context).pop(false),
                child: const Text('跳过'),
              ),
              FilledButton(
                onPressed: () => Navigator.of(context).pop(true),
                child: const Text('选择答案材料'),
              ),
            ],
          );
        },
      );

      final List<PlatformUploadFile> answerFiles = withAnswers == true
          ? await _pickAiImportFiles('选择答案材料')
          : <PlatformUploadFile>[];

      if (!mounted) {
        return;
      }
      showDialog<void>(
        context: context,
        barrierDismissible: false,
        builder: (BuildContext context) {
          return const AlertDialog(
            content: Row(
              children: <Widget>[
                SizedBox(
                  width: 22,
                  height: 22,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                SizedBox(width: 14),
                Expanded(child: Text('AI 正在解析，请稍候...')),
              ],
            ),
          );
        },
      );
      loadingDialogShown = true;

      final Map<String, dynamic> parsed = await ApiService.instance
          .parseQuestionsWithAI(
            bankId: widget.id,
            questionFiles: questionFiles,
            answerFiles: answerFiles,
          );

      if (!mounted) {
        return;
      }
      Navigator.of(context, rootNavigator: true).pop();
      loadingDialogShown = false;

      final List<Map<String, dynamic>> questions =
          (parsed['questions'] as List<dynamic>? ?? <dynamic>[])
              .whereType<Map>()
              .map((Map item) => Map<String, dynamic>.from(item))
              .where((Map<String, dynamic> item) {
                return (item['title'] ?? '').toString().trim().isNotEmpty;
              })
              .toList();
      final List<String> warnings =
          (parsed['warnings'] as List<dynamic>? ?? <dynamic>[])
              .map((dynamic item) => item.toString())
              .where((String item) => item.trim().isNotEmpty)
              .toList();

      if (questions.isEmpty) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(const SnackBar(content: Text('AI 未识别到可导入题目')));
        return;
      }

      final bool? confirmed = await _showAiImportPreview(
        questions: questions,
        warnings: warnings,
      );
      if (confirmed != true) {
        return;
      }

      final Map<String, dynamic> result = await ApiService.instance
          .confirmAiImportQuestions(bankId: widget.id, questions: questions);
      if (!mounted) {
        return;
      }

      final int detected = _asInt(result['detectedCount']);
      final int imported = _asInt(result['importedCount']);
      final int failed = _asInt(result['failedCount']);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('识别 $detected 题，导入成功 $imported 题，失败 $failed 题')),
      );
      await _reload();
    } catch (exception) {
      if (!mounted) {
        return;
      }
      if (loadingDialogShown) {
        final NavigatorState navigator = Navigator.of(
          context,
          rootNavigator: true,
        );
        if (navigator.canPop()) {
          navigator.pop();
        }
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            exception.toString().replaceFirst('ApiException: ', ''),
          ),
        ),
      );
    }
  }

  Future<void> _exportPdf() async {
    final Map<String, dynamic> detail = await ApiService.instance.getBankDetail(
      widget.id,
    );
    final List<dynamic> questions =
        detail['questions'] as List<dynamic>? ?? <dynamic>[];
    if (!mounted) {
      return;
    }
    if (questions.isEmpty) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('题库暂无可导出的题目')));
      return;
    }

    bool includeAnswers = true;
    bool includeInlineAnswers = false;
    final bool? confirmed = await showDialog<bool>(
      context: context,
      builder: (BuildContext ctx) {
        return StatefulBuilder(
          builder: (BuildContext context, StateSetter setDialogState) {
            return AlertDialog(
              title: const Text('导出试卷 PDF'),
              content: Column(
                mainAxisSize: MainAxisSize.min,
                children: <Widget>[
                  Text('共 ${questions.length} 道题，确认导出？'),
                  const SizedBox(height: 12),
                  CheckboxListTile(
                    value: includeAnswers,
                    onChanged: (bool? v) {
                      setDialogState(() {
                        includeAnswers = v ?? true;
                      });
                    },
                    title: const Text('包含答案与解析'),
                    controlAffinity: ListTileControlAffinity.leading,
                    contentPadding: EdgeInsets.zero,
                  ),
                  CheckboxListTile(
                    value: includeInlineAnswers,
                    onChanged: (bool? v) {
                      setDialogState(() {
                        includeInlineAnswers = v ?? false;
                      });
                    },
                    title: const Text('在题目中显示答案'),
                    subtitle: const Text('短答案会显示为题干后的括号内容'),
                    controlAffinity: ListTileControlAffinity.leading,
                    contentPadding: EdgeInsets.zero,
                  ),
                ],
              ),
              actions: <Widget>[
                TextButton(
                  onPressed: () => Navigator.of(ctx).pop(false),
                  child: const Text('取消'),
                ),
                FilledButton(
                  onPressed: () => Navigator.of(ctx).pop(true),
                  child: const Text('导出'),
                ),
              ],
            );
          },
        );
      },
    );
    if (confirmed != true || !mounted) {
      return;
    }

    ScaffoldMessenger.of(
      context,
    ).showSnackBar(const SnackBar(content: Text('正在生成 PDF，请稍候...')));

    try {
      final List<int> ids = questions
          .map<int>((dynamic q) => _asInt((q as Map<String, dynamic>)['id']))
          .where((int id) => id > 0)
          .toList();
      final List<int> pdfBytes = await ApiService.instance.exportPaperPdf(
        bankId: widget.id,
        questionIds: ids,
        includeAnswerSheet: includeAnswers,
        includeInlineAnswers: includeInlineAnswers,
      );

      final Directory dir = await getTemporaryDirectory();
      final String name = (detail['name'] ?? '试卷').toString();
      final String safeName = name.replaceAll(RegExp(r'[^\w一-龥]'), '_');
      final String filePath = '${dir.path}/$safeName.pdf';
      final File file = File(filePath);
      await file.writeAsBytes(pdfBytes, flush: true);

      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('PDF 已保存：$filePath')));
      await OpenFilex.open(filePath);
    } catch (exception) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            '导出失败：${exception.toString().replaceFirst('ApiException: ', '')}',
          ),
        ),
      );
    }
  }

  Future<void> _showWrongQuestions() async {
    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (BuildContext ctx) {
        return DraggableScrollableSheet(
          expand: false,
          initialChildSize: 0.7,
          maxChildSize: 0.9,
          minChildSize: 0.3,
          builder: (BuildContext context, ScrollController scrollController) {
            return FutureBuilder<List<dynamic>>(
              future: ApiService.instance.getWrongQuestions(widget.id),
              builder:
                  (
                    BuildContext context,
                    AsyncSnapshot<List<dynamic>> snapshot,
                  ) {
                    if (snapshot.connectionState == ConnectionState.waiting) {
                      return const Center(child: CircularProgressIndicator());
                    }
                    if (snapshot.hasError) {
                      return Center(
                        child: Text(
                          '加载失败：${snapshot.error.toString().replaceFirst('ApiException: ', '')}',
                        ),
                      );
                    }
                    final List<dynamic> wrongQuestions =
                        snapshot.data ?? <dynamic>[];
                    if (wrongQuestions.isEmpty) {
                      return const Center(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: <Widget>[
                            Icon(
                              Icons.check_circle_outline,
                              size: 48,
                              color: Color(0xFF006E28),
                            ),
                            SizedBox(height: 12),
                            Text('暂无错题，继续加油！', style: TextStyle(fontSize: 16)),
                          ],
                        ),
                      );
                    }
                    return Column(
                      children: <Widget>[
                        Padding(
                          padding: const EdgeInsets.all(16),
                          child: Row(
                            children: <Widget>[
                              const Icon(
                                Icons.error_outline,
                                color: Color(0xFFBA1A1A),
                              ),
                              const SizedBox(width: 8),
                              Text(
                                '错题本（${wrongQuestions.length} 题）',
                                style: const TextStyle(
                                  fontSize: 18,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                              const Spacer(),
                              TextButton(
                                onPressed: () => Navigator.of(ctx).pop(),
                                child: const Text('关闭'),
                              ),
                            ],
                          ),
                        ),
                        const Divider(height: 1),
                        Expanded(
                          child: ListView.separated(
                            controller: scrollController,
                            padding: const EdgeInsets.all(16),
                            itemCount: wrongQuestions.length,
                            separatorBuilder:
                                (BuildContext context, int index) =>
                                    const SizedBox(height: 8),
                            itemBuilder: (BuildContext context, int index) {
                              final Map<String, dynamic> q =
                                  Map<String, dynamic>.from(
                                    wrongQuestions[index] as Map,
                                  );
                              final String title = (q['title'] ?? '')
                                  .toString();
                              final String type = (q['type'] ?? '').toString();
                              final String chapter = (q['chapter'] ?? '')
                                  .toString();
                              return Card(
                                shape: RoundedRectangleBorder(
                                  borderRadius: BorderRadius.circular(12),
                                ),
                                child: ListTile(
                                  leading: CircleAvatar(
                                    backgroundColor: const Color(0xFFFFEBEE),
                                    child: Text(
                                      '${index + 1}',
                                      style: const TextStyle(
                                        color: Color(0xFFBA1A1A),
                                        fontWeight: FontWeight.bold,
                                      ),
                                    ),
                                  ),
                                  title: Text(
                                    title.isEmpty ? '（无标题）' : title,
                                    maxLines: 2,
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                  subtitle: Row(
                                    children: <Widget>[
                                      if (type.isNotEmpty)
                                        Container(
                                          padding: const EdgeInsets.symmetric(
                                            horizontal: 6,
                                            vertical: 2,
                                          ),
                                          decoration: BoxDecoration(
                                            color: const Color(0xFFE3F2FD),
                                            borderRadius: BorderRadius.circular(
                                              4,
                                            ),
                                          ),
                                          child: Text(
                                            type,
                                            style: const TextStyle(
                                              fontSize: 11,
                                              color: Color(0xFF0041D8),
                                            ),
                                          ),
                                        ),
                                      if (chapter.isNotEmpty) ...<Widget>[
                                        const SizedBox(width: 8),
                                        Text(
                                          chapter,
                                          style: const TextStyle(
                                            fontSize: 12,
                                            color: Color(0xFF747687),
                                          ),
                                        ),
                                      ],
                                    ],
                                  ),
                                  trailing: const Icon(
                                    Icons.arrow_forward_ios,
                                    size: 16,
                                  ),
                                  onTap: () {
                                    Navigator.of(ctx).pop();
                                    context.push(
                                      '/practice/${widget.id}?mode=wrong',
                                    );
                                  },
                                ),
                              );
                            },
                          ),
                        ),
                      ],
                    );
                  },
            );
          },
        );
      },
    );
  }

  Future<bool?> _showAiImportPreview({
    required List<Map<String, dynamic>> questions,
    required List<String> warnings,
  }) {
    return showDialog<bool>(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          title: Text('AI 已识别 ${questions.length} 题'),
          content: SizedBox(
            width: 520,
            height: 520,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                if (warnings.isNotEmpty) ...<Widget>[
                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.all(10),
                    decoration: BoxDecoration(
                      color: const Color(0xFFFFF7ED),
                      borderRadius: BorderRadius.circular(10),
                    ),
                    child: Text(
                      warnings.take(3).join('\n'),
                      style: const TextStyle(
                        color: Color(0xFF9A3412),
                        fontSize: 12,
                      ),
                    ),
                  ),
                  const SizedBox(height: 12),
                ],
                Expanded(
                  child: ListView.separated(
                    itemCount: questions.length,
                    separatorBuilder: (BuildContext context, int index) =>
                        const Divider(height: 18),
                    itemBuilder: (BuildContext context, int index) {
                      final Map<String, dynamic> question = questions[index];
                      final String title = (question['title'] ?? '')
                          .toString()
                          .trim();
                      final String type = (question['type'] ?? 'single')
                          .toString()
                          .trim();
                      final String answer = (question['answer'] ?? '')
                          .toString()
                          .trim();
                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          Text(
                            '${index + 1}. $title',
                            maxLines: 3,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(fontWeight: FontWeight.bold),
                          ),
                          const SizedBox(height: 4),
                          Text(
                            '题型：$type${answer.isEmpty ? '' : ' · 答案：$answer'}',
                            style: const TextStyle(
                              color: Color(0xFF747687),
                              fontSize: 12,
                            ),
                          ),
                        ],
                      );
                    },
                  ),
                ),
              ],
            ),
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('取消'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: const Text('确认导入'),
            ),
          ],
        );
      },
    );
  }

  Future<void> _showQuestionNotes() async {
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (BuildContext sheetContext) {
        return SafeArea(
          child: SizedBox(
            height: MediaQuery.of(sheetContext).size.height * 0.75,
            child: FutureBuilder<List<dynamic>>(
              future: ApiService.instance.listQuestionNotes(bankId: widget.id),
              builder:
                  (
                    BuildContext context,
                    AsyncSnapshot<List<dynamic>> snapshot,
                  ) {
                    if (snapshot.connectionState == ConnectionState.waiting) {
                      return const Center(child: CircularProgressIndicator());
                    }
                    if (snapshot.hasError) {
                      return Center(
                        child: Text(
                          snapshot.error.toString().replaceFirst(
                            'ApiException: ',
                            '',
                          ),
                        ),
                      );
                    }

                    final List<Map<String, dynamic>> notes =
                        (snapshot.data ?? <dynamic>[])
                            .whereType<Map>()
                            .map((Map item) => Map<String, dynamic>.from(item))
                            .toList();

                    return Padding(
                      padding: const EdgeInsets.fromLTRB(20, 16, 20, 20),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          const Text(
                            '我的笔记',
                            style: TextStyle(
                              fontSize: 20,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                          const SizedBox(height: 12),
                          if (notes.isEmpty)
                            const Expanded(child: Center(child: Text('暂无笔记')))
                          else
                            Expanded(
                              child: ListView.separated(
                                itemCount: notes.length,
                                separatorBuilder:
                                    (BuildContext context, int index) =>
                                        const SizedBox(height: 10),
                                itemBuilder: (BuildContext context, int index) {
                                  final Map<String, dynamic> note =
                                      notes[index];
                                  final String title =
                                      (note['questionTitle'] ?? '未命名题目')
                                          .toString();
                                  return Container(
                                    padding: const EdgeInsets.all(14),
                                    decoration: BoxDecoration(
                                      color: Colors.white,
                                      borderRadius: BorderRadius.circular(14),
                                      border: Border.all(
                                        color: const Color(0xFFE1E3E4),
                                      ),
                                    ),
                                    child: Column(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.start,
                                      children: <Widget>[
                                        Text(
                                          title,
                                          maxLines: 2,
                                          overflow: TextOverflow.ellipsis,
                                          style: const TextStyle(
                                            fontWeight: FontWeight.bold,
                                          ),
                                        ),
                                        const SizedBox(height: 6),
                                        Text(
                                          [
                                                (note['chapter'] ?? '未分章')
                                                    .toString(),
                                                _noteUpdatedAt(note),
                                              ]
                                              .where(
                                                (String item) =>
                                                    item.isNotEmpty,
                                              )
                                              .join(' · '),
                                          style: const TextStyle(
                                            color: Color(0xFF747687),
                                            fontSize: 12,
                                          ),
                                        ),
                                        const SizedBox(height: 8),
                                        SimpleMarkdown(
                                          (note['content'] ?? '').toString(),
                                          style: const TextStyle(
                                            color: Color(0xFF0F172A),
                                            fontSize: 13,
                                          ),
                                        ),
                                      ],
                                    ),
                                  );
                                },
                              ),
                            ),
                        ],
                      ),
                    );
                  },
            ),
          ),
        );
      },
    );
  }

  String _noteUpdatedAt(Map<String, dynamic> note) {
    return (note['updatedAt'] ?? note['updated_at'] ?? '').toString();
  }

  Future<void> _showCreateQuestionDialog() async {
    final BuildContext parentContext = context;
    final TextEditingController titleController = TextEditingController();
    final TextEditingController chapterController = TextEditingController();
    final TextEditingController optionAController = TextEditingController();
    final TextEditingController optionBController = TextEditingController();
    final TextEditingController optionCController = TextEditingController();
    final TextEditingController optionDController = TextEditingController();
    final TextEditingController multiAnswerController = TextEditingController();
    final TextEditingController fillAnswerController = TextEditingController();
    String type = '单选题';
    String singleAnswer = 'A';
    String judgeAnswer = 'A';
    bool submitting = false;

    final bool? created = await showDialog<bool>(
      context: parentContext,
      builder: (BuildContext dialogContext) {
        return StatefulBuilder(
          builder: (BuildContext context, StateSetter setDialogState) {
            final bool isChoice = type == '单选题' || type == '多选题';
            return AlertDialog(
              title: const Text('新增题目'),
              content: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    TextField(
                      controller: titleController,
                      decoration: const InputDecoration(labelText: '题目标题'),
                    ),
                    const SizedBox(height: 12),
                    DropdownButtonFormField<String>(
                      initialValue: type,
                      decoration: const InputDecoration(labelText: '题目类型'),
                      items: const <DropdownMenuItem<String>>[
                        DropdownMenuItem(value: '单选题', child: Text('单选题')),
                        DropdownMenuItem(value: '多选题', child: Text('多选题')),
                        DropdownMenuItem(value: '判断题', child: Text('判断题')),
                        DropdownMenuItem(value: '填空题', child: Text('填空题')),
                      ],
                      onChanged: submitting
                          ? null
                          : (String? value) {
                              if (value == null) {
                                return;
                              }
                              setDialogState(() {
                                type = value;
                              });
                            },
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: chapterController,
                      decoration: const InputDecoration(labelText: '章节（可选）'),
                    ),
                    if (isChoice) ...<Widget>[
                      const SizedBox(height: 12),
                      TextField(
                        controller: optionAController,
                        decoration: const InputDecoration(labelText: '选项A'),
                      ),
                      const SizedBox(height: 8),
                      TextField(
                        controller: optionBController,
                        decoration: const InputDecoration(labelText: '选项B'),
                      ),
                      const SizedBox(height: 8),
                      TextField(
                        controller: optionCController,
                        decoration: const InputDecoration(labelText: '选项C（可选）'),
                      ),
                      const SizedBox(height: 8),
                      TextField(
                        controller: optionDController,
                        decoration: const InputDecoration(labelText: '选项D（可选）'),
                      ),
                    ],
                    if (type == '单选题') ...<Widget>[
                      const SizedBox(height: 12),
                      DropdownButtonFormField<String>(
                        initialValue: singleAnswer,
                        decoration: const InputDecoration(labelText: '正确答案'),
                        items: const <DropdownMenuItem<String>>[
                          DropdownMenuItem(value: 'A', child: Text('A')),
                          DropdownMenuItem(value: 'B', child: Text('B')),
                          DropdownMenuItem(value: 'C', child: Text('C')),
                          DropdownMenuItem(value: 'D', child: Text('D')),
                        ],
                        onChanged: submitting
                            ? null
                            : (String? value) {
                                if (value == null) {
                                  return;
                                }
                                setDialogState(() {
                                  singleAnswer = value;
                                });
                              },
                      ),
                    ],
                    if (type == '多选题') ...<Widget>[
                      const SizedBox(height: 12),
                      TextField(
                        controller: multiAnswerController,
                        decoration: const InputDecoration(
                          labelText: '正确答案（示例 A,C）',
                        ),
                      ),
                    ],
                    if (type == '判断题') ...<Widget>[
                      const SizedBox(height: 12),
                      DropdownButtonFormField<String>(
                        initialValue: judgeAnswer,
                        decoration: const InputDecoration(labelText: '正确答案'),
                        items: const <DropdownMenuItem<String>>[
                          DropdownMenuItem(value: 'A', child: Text('正确')),
                          DropdownMenuItem(value: 'B', child: Text('错误')),
                        ],
                        onChanged: submitting
                            ? null
                            : (String? value) {
                                if (value == null) {
                                  return;
                                }
                                setDialogState(() {
                                  judgeAnswer = value;
                                });
                              },
                      ),
                    ],
                    if (type == '填空题') ...<Widget>[
                      const SizedBox(height: 12),
                      TextField(
                        controller: fillAnswerController,
                        decoration: const InputDecoration(labelText: '参考答案'),
                      ),
                    ],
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
                          final String title = titleController.text.trim();
                          if (title.isEmpty) {
                            if (parentContext.mounted) {
                              ScaffoldMessenger.of(parentContext).showSnackBar(
                                const SnackBar(content: Text('题目标题不能为空')),
                              );
                            }
                            return;
                          }

                          List<String>? options;
                          String? submitAnswer;
                          if (type == '单选题' || type == '多选题') {
                            options =
                                <String>[
                                      optionAController.text.trim(),
                                      optionBController.text.trim(),
                                      optionCController.text.trim(),
                                      optionDController.text.trim(),
                                    ]
                                    .where((String value) => value.isNotEmpty)
                                    .toList();

                            if (options.length < 2) {
                              if (parentContext.mounted) {
                                ScaffoldMessenger.of(
                                  parentContext,
                                ).showSnackBar(
                                  SnackBar(content: Text('$type至少需要2个选项')),
                                );
                              }
                              return;
                            }

                            if (type == '单选题') {
                              final int answerIndex = const <String>[
                                'A',
                                'B',
                                'C',
                                'D',
                              ].indexOf(singleAnswer);
                              if (answerIndex < 0 ||
                                  answerIndex >= options.length) {
                                if (parentContext.mounted) {
                                  ScaffoldMessenger.of(
                                    parentContext,
                                  ).showSnackBar(
                                    const SnackBar(
                                      content: Text('正确答案必须落在已填写选项范围内'),
                                    ),
                                  );
                                }
                                return;
                              }
                              submitAnswer = singleAnswer;
                            } else {
                              final String rawAnswer = multiAnswerController
                                  .text
                                  .trim()
                                  .toUpperCase()
                                  .replaceAll('，', ',');
                              if (rawAnswer.isEmpty) {
                                if (parentContext.mounted) {
                                  ScaffoldMessenger.of(
                                    parentContext,
                                  ).showSnackBar(
                                    const SnackBar(
                                      content: Text('请填写多选题正确答案，例如 A,C'),
                                    ),
                                  );
                                }
                                return;
                              }
                              final List<String> labels =
                                  rawAnswer
                                      .split(',')
                                      .map((String item) => item.trim())
                                      .where((String item) => item.isNotEmpty)
                                      .toSet()
                                      .toList()
                                    ..sort();
                              if (labels.isEmpty) {
                                if (parentContext.mounted) {
                                  ScaffoldMessenger.of(
                                    parentContext,
                                  ).showSnackBar(
                                    const SnackBar(content: Text('多选题答案格式错误')),
                                  );
                                }
                                return;
                              }
                              final int maxOptionIndex = options.length;
                              for (final String label in labels) {
                                final int index = const <String>[
                                  'A',
                                  'B',
                                  'C',
                                  'D',
                                ].indexOf(label);
                                if (index < 0 || index >= maxOptionIndex) {
                                  if (parentContext.mounted) {
                                    ScaffoldMessenger.of(
                                      parentContext,
                                    ).showSnackBar(
                                      const SnackBar(
                                        content: Text('多选题答案超出已填写选项范围'),
                                      ),
                                    );
                                  }
                                  return;
                                }
                              }
                              submitAnswer = labels.join(',');
                            }
                          } else if (type == '判断题') {
                            options = <String>['正确', '错误'];
                            submitAnswer = judgeAnswer;
                          } else if (type == '填空题') {
                            submitAnswer = fillAnswerController.text.trim();
                            if (submitAnswer.isEmpty) {
                              if (parentContext.mounted) {
                                ScaffoldMessenger.of(
                                  parentContext,
                                ).showSnackBar(
                                  const SnackBar(content: Text('填空题答案不能为空')),
                                );
                              }
                              return;
                            }
                          }

                          setDialogState(() {
                            submitting = true;
                          });

                          bool shouldCloseDialog = false;
                          try {
                            await ApiService.instance.createQuestion(
                              bankId: widget.id,
                              title: title,
                              type: type,
                              options: options,
                              answer: submitAnswer,
                              chapter: chapterController.text.trim(),
                            );
                            shouldCloseDialog = true;
                            if (dialogContext.mounted) {
                              Navigator.of(dialogContext).pop(true);
                            }
                          } catch (exception) {
                            if (parentContext.mounted) {
                              ScaffoldMessenger.of(parentContext).showSnackBar(
                                SnackBar(
                                  content: Text(
                                    exception.toString().replaceFirst(
                                      'ApiException: ',
                                      '',
                                    ),
                                  ),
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
                      : const Text('新增'),
                ),
              ],
            );
          },
        );
      },
    );

    titleController.dispose();
    chapterController.dispose();
    optionAController.dispose();
    optionBController.dispose();
    optionCController.dispose();
    optionDController.dispose();
    multiAnswerController.dispose();
    fillAnswerController.dispose();

    if (created == true) {
      await _reload();
    }
  }

  String _readQuestionTypeFromDynamic(dynamic question) {
    if (question is! Map) {
      return '';
    }
    return (question['type'] ?? '').toString().trim();
  }

  String _readQuestionChapterFromDynamic(dynamic question) {
    if (question is! Map) {
      return '';
    }
    return (question['chapter'] ?? '').toString().trim();
  }

  List<String> _extractTypeOptions(List<dynamic> questions) {
    final Set<String> result = <String>{};
    for (final dynamic question in questions) {
      final String type = _readQuestionTypeFromDynamic(question);
      if (type.isNotEmpty) {
        result.add(type);
      }
    }
    final List<String> sorted = result.toList()..sort();
    return sorted;
  }

  List<String> _extractChapterOptions(List<dynamic> questions) {
    final Set<String> result = <String>{};
    for (final dynamic question in questions) {
      final String chapter = _readQuestionChapterFromDynamic(question);
      if (chapter.isNotEmpty) {
        result.add(chapter);
      }
    }
    final List<String> sorted = result.toList()..sort();
    return sorted;
  }

  Future<void> _showPracticeModeDialog(List<dynamic> questions) async {
    final List<String> typeOptions = _extractTypeOptions(questions);
    final List<String> chapterOptions = _extractChapterOptions(questions);

    String mode = 'sequential';
    String? type;
    String? chapter;

    final bool? confirmed = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (BuildContext context) {
        return StatefulBuilder(
          builder: (BuildContext context, StateSetter setSheetState) {
            return SafeArea(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    const Text(
                      '选择刷题模式',
                      style: TextStyle(
                        fontSize: 20,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    const SizedBox(height: 12),
                    ...const <Map<String, String>>[
                      <String, String>{'value': 'sequential', 'label': '顺序刷题'},
                      <String, String>{'value': 'random', 'label': '随机刷题'},
                      <String, String>{'value': 'chapter', 'label': '按章节顺序'},
                      <String, String>{'value': 'type', 'label': '按类型刷题'},
                    ].map((Map<String, String> item) {
                      final String value = item['value']!;
                      final String label = item['label']!;
                      return RadioListTile<String>(
                        value: value,
                        groupValue: mode,
                        contentPadding: EdgeInsets.zero,
                        dense: true,
                        title: Text(label),
                        onChanged: (String? selected) {
                          if (selected == null) {
                            return;
                          }
                          setSheetState(() {
                            mode = selected;
                            if (mode != 'type') {
                              type = null;
                            }
                            if (mode != 'chapter') {
                              chapter = null;
                            }
                          });
                        },
                      );
                    }),
                    if (mode == 'type') ...<Widget>[
                      const SizedBox(height: 8),
                      DropdownButtonFormField<String>(
                        value: type,
                        decoration: const InputDecoration(labelText: '题型'),
                        hint: const Text('请选择题型'),
                        items: typeOptions
                            .map(
                              (String item) => DropdownMenuItem<String>(
                                value: item,
                                child: Text(item),
                              ),
                            )
                            .toList(),
                        onChanged: (String? value) {
                          setSheetState(() {
                            type = value;
                          });
                        },
                      ),
                    ],
                    if (mode == 'chapter') ...<Widget>[
                      const SizedBox(height: 8),
                      DropdownButtonFormField<String?>(
                        value: chapter,
                        decoration: const InputDecoration(labelText: '章节（可选）'),
                        hint: const Text('不选则按全部章节顺序'),
                        items: <DropdownMenuItem<String?>>[
                          const DropdownMenuItem<String?>(
                            value: null,
                            child: Text('全部章节'),
                          ),
                          ...chapterOptions.map(
                            (String item) => DropdownMenuItem<String?>(
                              value: item,
                              child: Text(item),
                            ),
                          ),
                        ],
                        onChanged: (String? value) {
                          setSheetState(() {
                            chapter = value;
                          });
                        },
                      ),
                    ],
                    const SizedBox(height: 16),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton(
                        onPressed: () => Navigator.of(context).pop(true),
                        child: const Text('开始练习'),
                      ),
                    ),
                  ],
                ),
              ),
            );
          },
        );
      },
    );

    if (confirmed != true) {
      return;
    }

    if (mode == 'type' && type == null && typeOptions.isNotEmpty) {
      type = typeOptions.first;
    }

    String normalizedMode = mode;
    if (mode == 'type') {
      final String typeText = (type ?? '').trim();
      if (typeText.contains('多选')) {
        normalizedMode = 'type-multi';
      } else if (typeText.contains('判断')) {
        normalizedMode = 'type-judge';
      } else if (typeText.contains('填空')) {
        normalizedMode = 'type-blank';
      } else {
        normalizedMode = 'type-single';
      }
    }

    final Map<String, String> query = <String, String>{'mode': normalizedMode};
    if (mode == 'chapter' && chapter != null && chapter!.trim().isNotEmpty) {
      query['chapter'] = chapter!.trim();
    }

    final Uri uri = Uri(path: '/practice/${widget.id}', queryParameters: query);
    if (!mounted) {
      return;
    }
    context.push(uri.toString());
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: const Color(0xFFF8F9FA),
      body: FutureBuilder<Map<String, dynamic>>(
        future: _future,
        builder:
            (
              BuildContext context,
              AsyncSnapshot<Map<String, dynamic>> snapshot,
            ) {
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

              final Map<String, dynamic> data = snapshot.data!;
              final List<dynamic> tags =
                  data['tags'] as List<dynamic>? ?? <dynamic>[];
              final List<dynamic> questions =
                  data['questions'] as List<dynamic>? ?? <dynamic>[];
              final int progress = _asInt(data['progress']);
              final int studied = _asInt(data['studiedCount']);
              final int total = _asInt(data['totalCount']);
              final bool isOwner = data['isOwner'] != false;
              final int wrongCount = questions
                  .where(
                    (dynamic q) =>
                        q is Map &&
                        (q['inWrongBook'] == true || q['correct'] == false),
                  )
                  .length;

              return RefreshIndicator(
                onRefresh: _reload,
                child: CustomScrollView(
                  physics: const AlwaysScrollableScrollPhysics(),
                  slivers: <Widget>[
                    SliverAppBar(
                      expandedHeight: 240.0,
                      floating: false,
                      pinned: true,
                      backgroundColor: const Color(0xFF0041D8),
                      actions: <Widget>[
                        if (isOwner) ...<Widget>[
                          IconButton(
                            onPressed: _showCreateQuestionDialog,
                            icon: const Icon(Icons.add),
                          ),
                          IconButton(
                            onPressed: _importQuestionsFromDocument,
                            icon: const Icon(Icons.upload_file_outlined),
                          ),
                          IconButton(
                            onPressed: _importQuestionsWithAI,
                            icon: const Icon(Icons.auto_awesome),
                            tooltip: 'AI 导入',
                          ),
                        ],
                        IconButton(
                          onPressed: _exportPdf,
                          icon: const Icon(Icons.picture_as_pdf_outlined),
                          tooltip: '导出试卷 PDF',
                        ),
                        IconButton(
                          onPressed: _showWrongQuestions,
                          icon: const Icon(Icons.error_outline),
                          tooltip: '错题本',
                        ),
                        IconButton(
                          onPressed: _reload,
                          icon: const Icon(Icons.refresh),
                        ),
                        if (isOwner)
                          IconButton(
                            onPressed: _deleteBank,
                            icon: const Icon(Icons.delete_outline),
                          ),
                      ],
                      flexibleSpace: FlexibleSpaceBar(
                        background: Container(
                          decoration: const BoxDecoration(
                            gradient: LinearGradient(
                              colors: <Color>[
                                Color(0xFF0041D8),
                                Color(0xFF2D5CF7),
                              ],
                              begin: Alignment.topLeft,
                              end: Alignment.bottomRight,
                            ),
                          ),
                          child: SafeArea(
                            child: Padding(
                              padding: const EdgeInsets.all(24.0),
                              child: Column(
                                mainAxisAlignment: MainAxisAlignment.end,
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: <Widget>[
                                  Wrap(
                                    spacing: 8,
                                    children: tags.take(3).map((dynamic tag) {
                                      return Container(
                                        padding: const EdgeInsets.symmetric(
                                          horizontal: 8,
                                          vertical: 4,
                                        ),
                                        decoration: BoxDecoration(
                                          color: Colors.white.withOpacity(0.2),
                                          borderRadius: BorderRadius.circular(
                                            8,
                                          ),
                                        ),
                                        child: Text(
                                          tag.toString(),
                                          style: const TextStyle(
                                            color: Colors.white,
                                            fontSize: 10,
                                            fontWeight: FontWeight.bold,
                                          ),
                                        ),
                                      );
                                    }).toList(),
                                  ),
                                  const SizedBox(height: 12),
                                  Text(
                                    (data['name'] ?? '').toString(),
                                    style: const TextStyle(
                                      color: Colors.white,
                                      fontSize: 24,
                                      fontWeight: FontWeight.bold,
                                    ),
                                  ),
                                  const SizedBox(height: 16),
                                  Row(
                                    mainAxisAlignment:
                                        MainAxisAlignment.spaceBetween,
                                    children: <Widget>[
                                      Text(
                                        '已学 $studied / $total 题',
                                        style: TextStyle(
                                          color: Colors.white.withOpacity(0.8),
                                          fontSize: 12,
                                        ),
                                      ),
                                      Text(
                                        '进度 $progress%',
                                        style: const TextStyle(
                                          color: Colors.white,
                                          fontSize: 14,
                                          fontWeight: FontWeight.bold,
                                        ),
                                      ),
                                    ],
                                  ),
                                  const SizedBox(height: 8),
                                  LinearProgressIndicator(
                                    value: progress / 100,
                                    backgroundColor: Colors.white.withOpacity(
                                      0.2,
                                    ),
                                    valueColor:
                                        const AlwaysStoppedAnimation<Color>(
                                          Colors.white,
                                        ),
                                    borderRadius: BorderRadius.circular(4),
                                    minHeight: 6,
                                  ),
                                ],
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                    SliverToBoxAdapter(
                      child: Padding(
                        padding: const EdgeInsets.all(20.0),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: <Widget>[
                            Row(
                              children: <Widget>[
                                Expanded(
                                  child: _buildActionCard(
                                    Icons.fact_check,
                                    '错题本',
                                    '待复习 $wrongCount 题',
                                    const Color(0xFFFFF3E0),
                                    const Color(0xFF7D4600),
                                    onTap: () => context.push(
                                      '/practice/${widget.id}?mode=wrong',
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 16),
                                Expanded(
                                  child: _buildActionCard(
                                    Icons.edit_note,
                                    '我的笔记',
                                    '查看刷题时记录的全部笔记',
                                    const Color(0xFFE8F5E9),
                                    const Color(0xFF006E28),
                                    onTap: _showQuestionNotes,
                                  ),
                                ),
                              ],
                            ),
                            if (isOwner) ...<Widget>[
                              const SizedBox(height: 12),
                              Align(
                                alignment: Alignment.centerRight,
                                child: TextButton.icon(
                                  onPressed: _deleteBank,
                                  icon: const Icon(Icons.delete_outline),
                                  label: const Text('删除题库'),
                                  style: TextButton.styleFrom(
                                    foregroundColor: const Color(0xFFBA1A1A),
                                  ),
                                ),
                              ),
                            ],
                            const SizedBox(height: 24),
                            const Text(
                              '题目列表',
                              style: TextStyle(
                                fontSize: 18,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                            const SizedBox(height: 16),
                            if (questions.isEmpty)
                              Text(
                                isOwner ? '暂无题目，点击右上角 + 新增题目' : '这个公开题库暂时还没有题目',
                              ),
                          ],
                        ),
                      ),
                    ),
                    if (questions.isNotEmpty)
                      SliverPadding(
                        padding: const EdgeInsets.symmetric(horizontal: 20.0),
                        sliver: SliverList(
                          delegate: SliverChildBuilderDelegate(
                            (BuildContext context, int index) {
                              final Map<String, dynamic> item =
                                  Map<String, dynamic>.from(
                                    questions[index] as Map,
                                  );
                              return Padding(
                                key: ValueKey<Object>(
                                  item['id'] ?? 'question-$index',
                                ),
                                padding: EdgeInsets.only(
                                  bottom: index == questions.length - 1
                                      ? 0
                                      : 12,
                                ),
                                child: _buildQuestionItem(
                                  (item['title'] ?? '').toString(),
                                  (item['type'] ?? '').toString(),
                                  chapter: (item['chapter'] ?? '').toString(),
                                  isCompleted: item['completed'] == true,
                                  isCorrect: item['correct'] as bool?,
                                ),
                              );
                            },
                            childCount: questions.length,
                            addAutomaticKeepAlives: false,
                          ),
                        ),
                      ),
                    const SliverToBoxAdapter(child: SizedBox(height: 80)),
                  ],
                ),
              );
            },
      ),
      bottomSheet: FutureBuilder<Map<String, dynamic>>(
        future: _future,
        builder:
            (
              BuildContext context,
              AsyncSnapshot<Map<String, dynamic>> snapshot,
            ) {
              final bool isOwner = snapshot.data?['isOwner'] != false;
              return Container(
                padding: const EdgeInsets.all(20),
                decoration: BoxDecoration(
                  color: Colors.white,
                  boxShadow: <BoxShadow>[
                    BoxShadow(
                      color: Colors.black.withOpacity(0.05),
                      blurRadius: 10,
                      offset: const Offset(0, -5),
                    ),
                  ],
                ),
                child: SafeArea(
                  child: Row(
                    children: <Widget>[
                      if (isOwner) ...<Widget>[
                        Expanded(
                          child: OutlinedButton(
                            onPressed: _showCreateQuestionDialog,
                            style: OutlinedButton.styleFrom(
                              padding: const EdgeInsets.symmetric(vertical: 16),
                              shape: RoundedRectangleBorder(
                                borderRadius: BorderRadius.circular(16),
                              ),
                              side: const BorderSide(color: Color(0xFF0041D8)),
                            ),
                            child: const Text(
                              '新增题目',
                              style: TextStyle(
                                color: Color(0xFF0041D8),
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ),
                        ),
                        const SizedBox(width: 16),
                      ],
                      Expanded(
                        flex: isOwner ? 2 : 1,
                        child: ElevatedButton(
                          onPressed: () async {
                            final Map<String, dynamic> data = await _future;
                            final List<dynamic> questions =
                                data['questions'] as List<dynamic>? ??
                                <dynamic>[];
                            if (!mounted) {
                              return;
                            }
                            await _showPracticeModeDialog(questions);
                          },
                          style: ElevatedButton.styleFrom(
                            backgroundColor: const Color(0xFF0041D8),
                            padding: const EdgeInsets.symmetric(vertical: 16),
                            shape: RoundedRectangleBorder(
                              borderRadius: BorderRadius.circular(16),
                            ),
                          ),
                          child: const Text(
                            '继续刷题',
                            style: TextStyle(
                              color: Colors.white,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              );
            },
      ),
    );
  }

  Widget _buildActionCard(
    IconData icon,
    String title,
    String subtitle,
    Color bgColor,
    Color textColor, {
    VoidCallback? onTap,
  }) {
    final Widget card = Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: bgColor,
        borderRadius: BorderRadius.circular(20),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(icon, color: textColor),
          const SizedBox(height: 12),
          Text(
            title,
            style: TextStyle(
              color: textColor,
              fontWeight: FontWeight.bold,
              fontSize: 16,
            ),
          ),
          Text(
            subtitle,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(color: textColor.withOpacity(0.8), fontSize: 12),
          ),
        ],
      ),
    );

    if (onTap == null) {
      return card;
    }

    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: onTap,
      child: card,
    );
  }

  Widget _buildQuestionItem(
    String title,
    String type, {
    String? chapter,
    required bool isCompleted,
    bool? isCorrect,
  }) {
    final String normalizedChapter = (chapter ?? '').trim();
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: const Color(0xFFE1E3E4).withOpacity(0.5)),
      ),
      child: Row(
        children: <Widget>[
          Container(
            width: 32,
            height: 32,
            decoration: BoxDecoration(
              color: isCompleted
                  ? (isCorrect == true
                        ? const Color(0xFFE8F5E9)
                        : const Color(0xFFFFEBEE))
                  : const Color(0xFFF3F4F5),
              shape: BoxShape.circle,
            ),
            child: Icon(
              isCompleted
                  ? (isCorrect == true ? Icons.check : Icons.close)
                  : Icons.play_arrow_rounded,
              size: 16,
              color: isCompleted
                  ? (isCorrect == true
                        ? const Color(0xFF006E28)
                        : const Color(0xFFBA1A1A))
                  : const Color(0xFF747687),
            ),
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  title,
                  style: const TextStyle(
                    fontWeight: FontWeight.bold,
                    fontSize: 14,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  type,
                  style: const TextStyle(
                    color: Color(0xFF747687),
                    fontSize: 12,
                  ),
                ),
                if (normalizedChapter.isNotEmpty) ...<Widget>[
                  const SizedBox(height: 2),
                  Text(
                    '章节：$normalizedChapter',
                    style: const TextStyle(
                      color: Color(0xFF0041D8),
                      fontSize: 12,
                    ),
                  ),
                ],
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
