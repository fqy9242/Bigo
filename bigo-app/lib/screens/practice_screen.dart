import 'dart:async';
import 'dart:convert';
import 'dart:math' as math;

import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';

import '../core/api_service.dart';
import '../core/app_settings_store.dart';
import '../core/practice_sync_store.dart';
import '../widgets/simple_markdown.dart';
import 'ai_screen.dart';

class PracticeScreen extends StatefulWidget {
  const PracticeScreen({
    super.key,
    required this.bankId,
    this.mode = 'normal',
    this.type,
    this.chapter,
  });

  final String bankId;
  final String mode;
  final String? type;
  final String? chapter;

  @override
  State<PracticeScreen> createState() => _PracticeScreenState();
}

class _PracticeScreenState extends State<PracticeScreen>
    with SingleTickerProviderStateMixin {
  bool _loading = true;
  bool _submitting = false;
  String? _addingWrongBookQuestionKey;
  String? _error;
  Map<String, dynamic>? _bankDetail;
  final List<Map<String, dynamic>> _practiceQuestions =
      <Map<String, dynamic>>[];
  bool _allowCompletedPractice = false;
  int _currentIndex = 0;

  static const String _modeSequential = 'sequential';
  static const String _modeRandom = 'random';
  static const String _modeChapter = 'chapter';
  static const String _modeType = 'type';
  static const String _modeWrong = 'wrong';

  // Legacy mode values for backward compatibility.
  static const String _modeTypeSingle = 'type-single';
  static const String _modeTypeMulti = 'type-multi';
  static const String _modeTypeJudge = 'type-judge';
  static const String _modeTypeBlank = 'type-blank';

  late String _practiceMode;
  String? _typeFilter;
  String? _chapterFilter;
  int _randomSeed = DateTime.now().millisecondsSinceEpoch;

  final Set<String> _selectedOptions = <String>{};
  final Set<String> _correctOptions = <String>{};
  bool? _answerCorrect;
  bool _currentAnswered = false;
  bool _autoNextOnCorrect = true;
  bool _memorizeMode = false;
  String? _correctTextAnswer;
  String _resultMessage = '';
  String _resultAnalysis = '';
  int? _aiScore;
  String _aiFeedback = '';

  final Map<String, _AiExplainState> _aiExplainCache =
      <String, _AiExplainState>{};
  final Map<String, _PracticeAnswerState> _answerStateCache =
      <String, _PracticeAnswerState>{};
  final Map<String, List<int>> _optionOrderCache = <String, List<int>>{};
  final Set<String> _userRequestedAiExplainKeys = <String>{};
  Timer? _practiceSyncTimer;
  bool _syncingPractice = false;
  late final AnimationController _celebrationController;

  final TextEditingController _blankAnswerController = TextEditingController();
  final TextEditingController _openAnswerController = TextEditingController();

  @override
  void initState() {
    super.initState();
    _celebrationController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 2600),
    );
    _practiceMode = _normalizePracticeMode(widget.mode);
    _typeFilter = _trimToNull(widget.type);
    _chapterFilter = _trimToNull(widget.chapter);
    _loadPracticeSettings();
    unawaited(_restorePracticeSyncQueue());
    _practiceSyncTimer = Timer.periodic(const Duration(seconds: 8), (_) {
      unawaited(_flushPendingPracticeSync());
    });
    _loadBankDetail();
  }

  @override
  void dispose() {
    _practiceSyncTimer?.cancel();
    unawaited(_flushPendingPracticeSync());
    _celebrationController.dispose();
    _blankAnswerController.dispose();
    _openAnswerController.dispose();
    super.dispose();
  }

  Future<void> _loadPracticeSettings() async {
    await AppSettingsStore.instance.restore();
    if (!mounted) {
      return;
    }
    setState(() {
      _autoNextOnCorrect = AppSettingsStore.instance.autoNextOnCorrect;
      _memorizeMode = AppSettingsStore.instance.memorizeMode;
    });
  }

  Future<void> _restorePracticeSyncQueue() async {
    await PracticeSyncStore.instance.restore();
    await _flushPendingPracticeSync();
  }

  Future<void> _queuePracticeSync(PracticeSyncEntry entry) async {
    await PracticeSyncStore.instance.upsert(entry);
  }

  Future<void> _flushPendingPracticeSync() async {
    if (_syncingPractice) {
      return;
    }
    _syncingPractice = true;
    try {
      await PracticeSyncStore.instance.restore();
      final List<PracticeSyncEntry> pending =
          PracticeSyncStore.instance.entries;
      if (pending.isEmpty) {
        return;
      }

      for (final PracticeSyncEntry entry in pending) {
        try {
          await ApiService.instance.submitQuestion(
            bankId: entry.bankId,
            questionId: entry.questionId,
            selectedOption: entry.selectedOption,
            userAnswer: entry.userAnswer,
            durationSeconds: entry.durationSeconds,
          );
          await PracticeSyncStore.instance.remove(entry.key);
        } catch (_) {
          // 网络或服务端临时失败时保留队列，下个周期继续同步。
        }
      }
    } finally {
      _syncingPractice = false;
    }
  }

  void _applyPendingPracticeAnswers(List<Map<String, dynamic>> questions) {
    final Map<String, PracticeSyncEntry> pendingByQuestion =
        <String, PracticeSyncEntry>{
          for (final PracticeSyncEntry entry
              in PracticeSyncStore.instance.entries)
            if (entry.bankId == widget.bankId) entry.questionId: entry,
        };
    if (pendingByQuestion.isEmpty) {
      return;
    }

    for (final Map<String, dynamic> question in questions) {
      final String questionId = (question['id'] ?? '').toString();
      final PracticeSyncEntry? entry = pendingByQuestion[questionId];
      if (entry == null) {
        continue;
      }

      final String questionType = _readQuestionType(question);
      final List<String> originalOptions = _extractEffectiveOptions(
        question,
        questionType,
      );
      final Set<String> displayLabels = originalOptions.isEmpty
          ? const <String>{}
          : _originalLabelsToDisplayLabels(
              question,
              _parseOptionLabels(entry.selectedOption ?? ''),
            );
      final _LocalAnswerResult result = _evaluateLocalAnswer(
        question: question,
        selectedOption: _joinOptionLabels(displayLabels),
        userAnswer: entry.userAnswer,
      );

      question['completed'] = true;
      question['correct'] = result.correct;

      final String questionKey = _questionKey(question);
      if (questionKey.isEmpty) {
        continue;
      }
      final String userAnswer = (entry.userAnswer ?? '').trim();
      _answerStateCache[questionKey] = _PracticeAnswerState(
        selectedOptions: result.selectedDisplayOptions.toList()..sort(),
        correctOptions: result.correctDisplayOptions.toList()..sort(),
        currentAnswered: true,
        answerCorrect: result.correct,
        correctTextAnswer: result.correctTextAnswer,
        resultMessage: result.correct ? '回答正确' : '回答错误',
        resultAnalysis: result.analysis,
        blankAnswer: _isFillBlankType(questionType) ? userAnswer : '',
        openAnswer: originalOptions.isEmpty && !_isFillBlankType(questionType)
            ? userAnswer
            : '',
      );
    }
  }

  Future<void> _loadBankDetail() async {
    _saveCurrentAnswerState();
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final Map<String, dynamic> data = await ApiService.instance.getBankDetail(
        widget.bankId,
      );

      final List<Map<String, dynamic>> allQuestions =
          (data['questions'] as List<dynamic>? ?? <dynamic>[])
              .map((dynamic item) => Map<String, dynamic>.from(item as Map))
              .toList();
      final _PracticeSelection selection = _selectPracticeQuestions(
        allQuestions,
      );
      await PracticeSyncStore.instance.restore();
      _applyPendingPracticeAnswers(selection.questions);

      if (!mounted) {
        return;
      }
      setState(() {
        _bankDetail = data;
        _practiceQuestions
          ..clear()
          ..addAll(selection.questions);
        _prunePracticeState(selection.questions);
        _allowCompletedPractice = selection.allowCompletedPractice;
        _currentIndex = _resolveNextIndex(
          selection.questions,
          selection.allowCompletedPractice,
        );
        _restoreAnswerStateForCurrentQuestion();
        _syncAiExplainState();
      });
    } catch (exception) {
      if (!mounted) {
        return;
      }
      setState(() {
        _error = exception.toString().replaceFirst('ApiException: ', '');
      });
    } finally {
      if (mounted) {
        setState(() {
          _loading = false;
        });
      }
    }
  }

  _PracticeSelection _selectPracticeQuestions(
    List<Map<String, dynamic>> allQuestions,
  ) {
    if (_practiceMode == _modeWrong) {
      final List<Map<String, dynamic>> wrongQuestions = allQuestions
          .where(_isWrongBookQuestion)
          .toList();
      return _PracticeSelection(
        questions: _arrangeQuestionsForMode(wrongQuestions),
        allowCompletedPractice: true,
      );
    }

    final bool hasIncomplete = allQuestions.any(
      (Map<String, dynamic> item) => item['completed'] != true,
    );

    final List<Map<String, dynamic>> baseQuestions;
    final bool allowCompletedPractice;
    if (hasIncomplete) {
      baseQuestions = allQuestions;
      allowCompletedPractice = false;
    } else {
      final List<Map<String, dynamic>> wrongQuestions = allQuestions
          .where(_isWrongBookQuestion)
          .toList();
      if (wrongQuestions.isNotEmpty) {
        baseQuestions = wrongQuestions;
        allowCompletedPractice = true;
      } else {
        baseQuestions = allQuestions;
        allowCompletedPractice = false;
      }
    }

    return _PracticeSelection(
      questions: _arrangeQuestionsForMode(baseQuestions),
      allowCompletedPractice: allowCompletedPractice,
    );
  }

  bool _isWrongBookQuestion(Map<String, dynamic> question) {
    return question['inWrongBook'] == true || question['correct'] == false;
  }

  List<Map<String, dynamic>> _arrangeQuestionsForMode(
    List<Map<String, dynamic>> source,
  ) {
    final List<Map<String, dynamic>> arranged = source
        .map((Map<String, dynamic> item) => Map<String, dynamic>.from(item))
        .toList();

    if (_practiceMode == _modeType && _typeFilter != null) {
      arranged.retainWhere((Map<String, dynamic> item) {
        return _readQuestionType(item).trim() == _typeFilter;
      });
    } else if (_practiceMode == _modeTypeSingle ||
        _practiceMode == _modeTypeMulti ||
        _practiceMode == _modeTypeJudge ||
        _practiceMode == _modeTypeBlank) {
      arranged.retainWhere((Map<String, dynamic> item) {
        return _matchesTypeMode(_readQuestionType(item));
      });
    }

    if (_practiceMode == _modeChapter && _chapterFilter != null) {
      arranged.retainWhere((Map<String, dynamic> item) {
        return _normalizeChapter(item) == _chapterFilter;
      });
    }

    if (_practiceMode == _modeRandom) {
      arranged.sort((Map<String, dynamic> left, Map<String, dynamic> right) {
        final int leftScore = _questionStableRandomScore(left);
        final int rightScore = _questionStableRandomScore(right);
        if (leftScore != rightScore) {
          return leftScore.compareTo(rightScore);
        }
        return _questionSortNo(left).compareTo(_questionSortNo(right));
      });
      return arranged;
    }

    if (_practiceMode == _modeChapter) {
      arranged.sort((Map<String, dynamic> left, Map<String, dynamic> right) {
        final int chapterCompare = _normalizeChapter(
          left,
        ).compareTo(_normalizeChapter(right));
        if (chapterCompare != 0) {
          return chapterCompare;
        }
        return _questionSortNo(left).compareTo(_questionSortNo(right));
      });
      return arranged;
    }

    arranged.sort((Map<String, dynamic> left, Map<String, dynamic> right) {
      return _questionSortNo(left).compareTo(_questionSortNo(right));
    });
    return arranged;
  }

  bool _matchesTypeMode(String questionType) {
    if (_practiceMode == _modeTypeMulti) {
      return _isMultiChoiceType(questionType);
    }
    if (_practiceMode == _modeTypeJudge) {
      return _isJudgeType(questionType);
    }
    if (_practiceMode == _modeTypeBlank) {
      return _isFillBlankType(questionType);
    }
    if (_practiceMode == _modeTypeSingle) {
      return !_isMultiChoiceType(questionType) &&
          !_isJudgeType(questionType) &&
          !_isFillBlankType(questionType);
    }
    return true;
  }

  int _questionSortNo(Map<String, dynamic> item) {
    const List<String> keys = <String>['sort_no', 'sortNo', 'order_no'];
    for (final String key in keys) {
      final int value = _asInt(item[key]);
      if (value > 0) {
        return value;
      }
    }
    return 0;
  }

  String _normalizeChapter(Map<String, dynamic> item) {
    final String value = (item['chapter'] ?? '').toString().trim();
    return value.isEmpty ? '未分章' : value;
  }

  String _questionKey(Map<String, dynamic> item) {
    return (item['id'] ?? item['question_id'] ?? '').toString().trim();
  }

  int _questionStableRandomScore(Map<String, dynamic> item) {
    final String key = _questionKey(item);
    if (key.isEmpty) {
      return _questionSortNo(item) ^ _randomSeed;
    }
    return key.hashCode ^ _randomSeed;
  }

  int _stableStringHash(String value) {
    int hash = 0x811C9DC5;
    for (final int codeUnit in value.codeUnits) {
      hash ^= codeUnit;
      hash = (hash * 0x01000193) & 0x7fffffff;
    }
    return hash;
  }

  List<int> _optionOrderFor(Map<String, dynamic> question, int optionCount) {
    final String questionKey = _questionKey(question);
    final String cacheKey = '$questionKey:$optionCount';
    final List<int>? cached = _optionOrderCache[cacheKey];
    if (cached != null && cached.length == optionCount) {
      return cached;
    }

    final List<int> order = List<int>.generate(
      optionCount,
      (int index) => index,
    );
    if (optionCount > 1) {
      final int seed = _stableStringHash(
        '$questionKey:$_randomSeed:$optionCount',
      );
      order.shuffle(math.Random(seed));
      bool unchanged = true;
      for (int i = 0; i < order.length; i++) {
        if (order[i] != i) {
          unchanged = false;
          break;
        }
      }
      if (unchanged) {
        final int first = order.removeAt(0);
        order.add(first);
      }
    }

    _optionOrderCache[cacheKey] = order;
    return order;
  }

  List<String> _displayOptionsFor(
    Map<String, dynamic> question,
    String questionType,
  ) {
    final List<String> originalOptions = _extractEffectiveOptions(
      question,
      questionType,
    );
    final List<int> order = _optionOrderFor(question, originalOptions.length);
    return order.map((int index) => originalOptions[index]).toList();
  }

  String _displayLabelToOriginalLabel(
    Map<String, dynamic> question,
    String displayLabel,
  ) {
    final int displayIndex = _labelIndex(displayLabel);
    if (displayIndex < 0) {
      return displayLabel;
    }
    final List<int> order = _optionOrderFor(
      question,
      _extractEffectiveOptions(question, _readQuestionType(question)).length,
    );
    if (displayIndex >= order.length) {
      return displayLabel;
    }
    return _optionLabel(order[displayIndex]);
  }

  String _originalLabelToDisplayLabel(
    Map<String, dynamic> question,
    String originalLabel,
  ) {
    final int originalIndex = _labelIndex(originalLabel);
    if (originalIndex < 0) {
      return originalLabel;
    }
    final List<int> order = _optionOrderFor(
      question,
      _extractEffectiveOptions(question, _readQuestionType(question)).length,
    );
    final int displayIndex = order.indexOf(originalIndex);
    if (displayIndex < 0) {
      return originalLabel;
    }
    return _optionLabel(displayIndex);
  }

  Set<String> _displayLabelsToOriginalLabels(
    Map<String, dynamic> question,
    Set<String> labels,
  ) {
    return labels
        .map((String label) => _displayLabelToOriginalLabel(question, label))
        .toSet();
  }

  Set<String> _originalLabelsToDisplayLabels(
    Map<String, dynamic> question,
    Set<String> labels,
  ) {
    return labels
        .map((String label) => _originalLabelToDisplayLabel(question, label))
        .toSet();
  }

  String _normalizePracticeMode(String rawMode) {
    final String normalized = rawMode.trim().toLowerCase();
    switch (normalized) {
      case _modeWrong:
      case _modeRandom:
      case _modeChapter:
      case _modeType:
      case _modeSequential:
        return normalized;
      case _modeTypeSingle:
      case _modeTypeMulti:
      case _modeTypeJudge:
      case _modeTypeBlank:
        return normalized;
      case 'normal':
      default:
        return _modeSequential;
    }
  }

  String _modeLabel(String mode) {
    switch (mode) {
      case _modeRandom:
        return '随机刷题';
      case _modeChapter:
        return '按章节顺序';
      case _modeType:
        return '按类型刷题';
      case _modeTypeSingle:
      case _modeTypeMulti:
      case _modeTypeJudge:
      case _modeTypeBlank:
        return '按类型刷题';
      case _modeWrong:
        return '错题本';
      case _modeSequential:
      default:
        return '顺序刷题';
    }
  }

  String? _trimToNull(String? value) {
    final String normalized = (value ?? '').trim();
    return normalized.isEmpty ? null : normalized;
  }

  List<String> _availableTypes() {
    final List<dynamic> rawList =
        _bankDetail?['questions'] as List<dynamic>? ?? <dynamic>[];
    final Set<String> result = <String>{};
    for (final dynamic item in rawList) {
      if (item is! Map) {
        continue;
      }
      final String type = _readQuestionType(Map<String, dynamic>.from(item));
      if (type.isNotEmpty) {
        result.add(type);
      }
    }
    final List<String> list = result.toList()..sort();
    return list;
  }

  List<String> _availableChapters() {
    final List<dynamic> rawList =
        _bankDetail?['questions'] as List<dynamic>? ?? <dynamic>[];
    final Set<String> result = <String>{};
    for (final dynamic item in rawList) {
      if (item is! Map) {
        continue;
      }
      result.add(_normalizeChapter(Map<String, dynamic>.from(item)));
    }
    final List<String> list = result.toList()..sort();
    return list;
  }

  String _modeDetailText() {
    if (_practiceMode == _modeType && _typeFilter != null) {
      return _typeFilter!;
    }
    if (_practiceMode == _modeChapter && _chapterFilter != null) {
      return _chapterFilter!;
    }
    return '';
  }

  void _resetAnswerState() {
    _selectedOptions.clear();
    _correctOptions.clear();
    _answerCorrect = null;
    _currentAnswered = false;
    _correctTextAnswer = null;
    _resultMessage = '';
    _resultAnalysis = '';
    _aiScore = null;
    _aiFeedback = '';
    _blankAnswerController.clear();
    _openAnswerController.clear();
  }

  void _prunePracticeState(List<Map<String, dynamic>> questions) {
    final Set<String> validKeys = questions
        .map(_questionKey)
        .where((String key) => key.isNotEmpty)
        .toSet();
    _answerStateCache.removeWhere(
      (String key, _PracticeAnswerState value) => !validKeys.contains(key),
    );
    _aiExplainCache.removeWhere(
      (String key, _AiExplainState value) => !validKeys.contains(key),
    );
    _userRequestedAiExplainKeys.removeWhere(
      (String key) => !validKeys.contains(key),
    );
    _optionOrderCache.removeWhere((String key, List<int> value) {
      final String questionKey = key.split(':').first;
      return !validKeys.contains(questionKey);
    });
  }

  void _saveCurrentAnswerState() {
    final String questionKey = _currentQuestionKey();
    if (questionKey.isEmpty) {
      return;
    }

    final List<String> selectedOptions = _selectedOptions.toList()..sort();
    final List<String> correctOptions = _correctOptions.toList()..sort();
    _answerStateCache[questionKey] = _PracticeAnswerState(
      selectedOptions: selectedOptions,
      correctOptions: correctOptions,
      answerCorrect: _answerCorrect,
      currentAnswered: _currentAnswered,
      correctTextAnswer: _correctTextAnswer,
      resultMessage: _resultMessage,
      resultAnalysis: _resultAnalysis,
      aiScore: _aiScore,
      aiFeedback: _aiFeedback,
      blankAnswer: _blankAnswerController.text,
      openAnswer: _openAnswerController.text,
    );
  }

  void _restoreAnswerStateForCurrentQuestion() {
    _resetAnswerState();
    final String questionKey = _currentQuestionKey();
    if (questionKey.isEmpty) {
      return;
    }

    final _PracticeAnswerState? saved = _answerStateCache[questionKey];
    if (saved == null) {
      return;
    }

    _selectedOptions.addAll(saved.selectedOptions);
    _correctOptions.addAll(saved.correctOptions);
    _answerCorrect = saved.answerCorrect;
    _currentAnswered = saved.currentAnswered;
    _correctTextAnswer = saved.correctTextAnswer;
    _resultMessage = saved.resultMessage;
    _resultAnalysis = saved.resultAnalysis;
    _aiScore = saved.aiScore;
    _aiFeedback = saved.aiFeedback;
    _setControllerText(_blankAnswerController, saved.blankAnswer);
    _setControllerText(_openAnswerController, saved.openAnswer);
  }

  void _setControllerText(TextEditingController controller, String text) {
    controller.value = TextEditingValue(
      text: text,
      selection: TextSelection.collapsed(offset: text.length),
    );
  }

  void _switchToQuestion(int targetIndex) {
    if (targetIndex < 0 ||
        targetIndex >= _practiceQuestions.length ||
        targetIndex == _currentIndex) {
      return;
    }

    _saveCurrentAnswerState();
    _currentIndex = targetIndex;
    _restoreAnswerStateForCurrentQuestion();
    _syncAiExplainState();
  }

  String _currentQuestionKey() {
    if (_currentIndex < 0 || _currentIndex >= _practiceQuestions.length) {
      return '';
    }
    return _questionKey(_practiceQuestions[_currentIndex]);
  }

  bool _shouldExposeStoredAiExplanation(String questionKey) {
    return _currentAnswered ||
        _userRequestedAiExplainKeys.contains(questionKey);
  }

  bool _shouldShowAiExplainSection(Map<String, dynamic> question) {
    final String questionKey = _questionKey(question);
    if (questionKey.isEmpty) {
      return false;
    }
    final _AiExplainState? state = _aiExplainCache[questionKey];
    return _currentAnswered ||
        _userRequestedAiExplainKeys.contains(questionKey) ||
        state?.loading == true ||
        state?.error?.isNotEmpty == true;
  }

  void _syncAiExplainState() {
    final String currentKey = _currentQuestionKey();
    for (final String key in _aiExplainCache.keys.toList()) {
      if (key != currentKey && _aiExplainCache[key]?.content == null) {
        _aiExplainCache.remove(key);
      }
    }
    if (currentKey.isEmpty ||
        _currentIndex < 0 ||
        _currentIndex >= _practiceQuestions.length) {
      return;
    }
    if (!_shouldExposeStoredAiExplanation(currentKey)) {
      return;
    }
    final String cachedContent =
        (_practiceQuestions[_currentIndex]['aiExplanation'] ?? '')
            .toString()
            .trim();
    if (cachedContent.isNotEmpty &&
        _aiExplainCache[currentKey]?.content == null) {
      _aiExplainCache[currentKey] = _AiExplainState(
        loading: false,
        content: cachedContent,
      );
    }
  }

  int _resolveNextIndex(
    List<Map<String, dynamic>> questions,
    bool allowCompletedPractice,
  ) {
    if (questions.isEmpty) {
      return 0;
    }
    if (!allowCompletedPractice) {
      final int nextIndex = questions.indexWhere(
        (Map<String, dynamic> item) => item['completed'] != true,
      );
      if (nextIndex >= 0) {
        return nextIndex;
      }
    }
    return 0;
  }

  _LocalAnswerResult _evaluateLocalAnswer({
    required Map<String, dynamic> question,
    String? selectedOption,
    String? userAnswer,
  }) {
    final String questionType = _readQuestionType(question);
    final List<String> originalOptions = _extractEffectiveOptions(
      question,
      questionType,
    );
    final String analysis = _composeQuestionAnalysis(question);

    if (originalOptions.isNotEmpty) {
      final Set<String> selectedDisplay = _parseOptionLabels(
        selectedOption ?? '',
      );
      final Set<String> selectedOriginal = _displayLabelsToOriginalLabels(
        question,
        selectedDisplay,
      );
      final Set<String> correctOriginal = _labelsFromAnswerText(
        _readQuestionAnswer(question),
        originalOptions,
      );
      final Set<String> correctDisplay = _originalLabelsToDisplayLabels(
        question,
        correctOriginal,
      );
      final String normalizedSelected = _normalizeChoiceAnswer(
        _joinOptionLabels(selectedOriginal),
      );
      final String normalizedCorrect = _normalizeChoiceAnswer(
        _joinOptionLabels(correctOriginal),
      );

      return _LocalAnswerResult(
        correct:
            normalizedCorrect.isNotEmpty &&
            normalizedSelected == normalizedCorrect,
        selectedDisplayOptions: selectedDisplay,
        correctDisplayOptions: correctDisplay,
        correctTextAnswer: null,
        analysis: analysis,
        syncSelectedOption: _joinOptionLabels(selectedOriginal),
        syncUserAnswer: null,
      );
    }

    final String answerText = _composeReferenceAnswer(question);
    final String normalizedUserAnswer = _normalizeTextAnswer(userAnswer ?? '');
    final String normalizedCorrectAnswer = _normalizeTextAnswer(answerText);

    return _LocalAnswerResult(
      correct:
          normalizedCorrectAnswer.isNotEmpty &&
          normalizedUserAnswer == normalizedCorrectAnswer,
      selectedDisplayOptions: const <String>{},
      correctDisplayOptions: const <String>{},
      correctTextAnswer: answerText,
      analysis: analysis,
      syncSelectedOption: null,
      syncUserAnswer: (userAnswer ?? '').trim(),
    );
  }

  String _readQuestionAnswer(Map<String, dynamic> question) {
    const List<String> candidates = <String>[
      'answer',
      'correctAnswer',
      'correct_answer',
      'rightAnswer',
      'right_answer',
      'standardAnswer',
      'standard_answer',
    ];
    for (final String key in candidates) {
      final String value = (question[key] ?? '').toString().trim();
      if (value.isNotEmpty) {
        return value;
      }
    }
    return '';
  }

  String _composeReferenceAnswer(Map<String, dynamic> question) {
    final List<String> parts = <String>[];
    final String answer = _readQuestionAnswer(question);
    if (answer.isNotEmpty) {
      parts.add(answer);
    }

    final dynamic rawSubQuestions =
        question['subQuestions'] ??
        question['sub_questions'] ??
        question['children'];
    if (rawSubQuestions is List) {
      for (int index = 0; index < rawSubQuestions.length; index++) {
        final dynamic rawItem = rawSubQuestions[index];
        if (rawItem is! Map) {
          continue;
        }
        final Map<String, dynamic> item = Map<String, dynamic>.from(rawItem);
        final String subAnswer = _readQuestionAnswer(item);
        if (subAnswer.isEmpty) {
          continue;
        }
        parts.add('小问 ${index + 1} 参考答案：$subAnswer');
      }
    }

    return parts.join('\n\n');
  }

  String _composeQuestionAnalysis(Map<String, dynamic> question) {
    final List<String> parts = <String>[];
    final String analysis = _readQuestionAnalysis(question);
    if (analysis.isNotEmpty) {
      parts.add(analysis);
    }

    final dynamic rawSubQuestions =
        question['subQuestions'] ??
        question['sub_questions'] ??
        question['children'];
    if (rawSubQuestions is List) {
      for (int index = 0; index < rawSubQuestions.length; index++) {
        final dynamic rawItem = rawSubQuestions[index];
        if (rawItem is! Map) {
          continue;
        }
        final Map<String, dynamic> item = Map<String, dynamic>.from(rawItem);
        final String subAnalysis = _readQuestionAnalysis(item);
        if (subAnalysis.isEmpty) {
          continue;
        }
        parts.add('### 小问 ${index + 1} 解析\n$subAnalysis');
      }
    }

    return parts.join('\n\n');
  }

  Set<String> _labelsFromAnswerText(String answer, List<String> options) {
    final Set<String> directLabels = _parseOptionLabels(answer);
    final Set<String> boundedLabels = directLabels.where((String label) {
      final int index = _labelIndex(label);
      return index >= 0 && index < options.length;
    }).toSet();
    if (boundedLabels.isNotEmpty) {
      return boundedLabels;
    }

    final List<String> answerParts = answer
        .split(RegExp(r'[,，、;；\n\r]+'))
        .map((String item) => item.trim())
        .where((String item) => item.isNotEmpty)
        .toList();
    final List<String> candidates = answerParts.isEmpty
        ? <String>[answer.trim()]
        : answerParts;

    final Set<String> result = <String>{};
    for (final String candidate in candidates) {
      final String normalizedCandidate = _normalizeOptionText(candidate);
      if (normalizedCandidate.isEmpty) {
        continue;
      }
      for (int index = 0; index < options.length; index++) {
        if (_normalizeOptionText(options[index]) == normalizedCandidate) {
          result.add(_optionLabel(index));
        }
      }
    }
    return result;
  }

  String _normalizeChoiceAnswer(String value) {
    final List<String> labels = _parseOptionLabels(value).toList()
      ..sort((String left, String right) => left.compareTo(right));
    return labels.join(',');
  }

  String _normalizeTextAnswer(String value) {
    return value.trim().replaceAll(RegExp(r'\s+'), ' ').toLowerCase();
  }

  String _normalizeOptionText(String value) {
    final String trimmed = value.trim().replaceFirst(
      RegExp(r'^[A-Z]\s*[.．、)）:：]\s*'),
      '',
    );
    final String compact = trimmed.replaceAll(RegExp(r'\s+'), '').toLowerCase();
    switch (compact) {
      case '对':
      case '正确':
      case 'true':
      case 't':
      case 'yes':
      case 'y':
        return 'true';
      case '错':
      case '错误':
      case 'false':
      case 'f':
      case 'no':
      case 'n':
        return 'false';
      default:
        return compact;
    }
  }

  Future<void> _submitResult({
    String? selectedOption,
    String? userAnswer,
    bool refreshAfterSubmit = true,
  }) async {
    if (_submitting) {
      return;
    }

    if (_practiceQuestions.isEmpty ||
        _currentIndex >= _practiceQuestions.length) {
      return;
    }

    final Map<String, dynamic> current = _practiceQuestions[_currentIndex];
    final String questionId = (current['id'] ?? '').toString();
    if (questionId.isEmpty) {
      return;
    }

    final bool hasOption = (selectedOption ?? '').trim().isNotEmpty;
    final bool hasUserAnswer = (userAnswer ?? '').trim().isNotEmpty;
    if (!hasOption && !hasUserAnswer) {
      return;
    }

    setState(() {
      _submitting = true;
    });

    try {
      final _LocalAnswerResult result = _evaluateLocalAnswer(
        question: current,
        selectedOption: selectedOption,
        userAnswer: userAnswer,
      );

      setState(() {
        _selectedOptions
          ..clear()
          ..addAll(result.selectedDisplayOptions);
        _correctOptions
          ..clear()
          ..addAll(result.correctDisplayOptions);
        _correctTextAnswer = result.correctTextAnswer;
        _answerCorrect = result.correct;
        _currentAnswered = true;
        _resultMessage = result.correct ? '回答正确' : '回答错误';
        _resultAnalysis = result.analysis;
        _aiScore = null;
        _aiFeedback = '';
        current['completed'] = true;
        current['correct'] = result.correct;
        _saveCurrentAnswerState();
        _syncAiExplainState();
      });

      final String syncSelectedOption = (result.syncSelectedOption ?? '')
          .trim();
      final String syncUserAnswer = (result.syncUserAnswer ?? '').trim();
      if (syncSelectedOption.isNotEmpty || syncUserAnswer.isNotEmpty) {
        await _queuePracticeSync(
          PracticeSyncEntry(
            bankId: widget.bankId,
            questionId: questionId,
            selectedOption: syncSelectedOption.isEmpty
                ? null
                : syncSelectedOption,
            userAnswer: syncUserAnswer.isEmpty ? null : syncUserAnswer,
          ),
        );
      }

      if (_autoNextOnCorrect && result.correct) {
        await Future<void>.delayed(const Duration(milliseconds: 350));
        if (mounted) {
          await _goNextQuestion();
        }
        return;
      }

      if (refreshAfterSubmit) {
        unawaited(_flushPendingPracticeSync());
      }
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
    } finally {
      if (mounted) {
        setState(() {
          _submitting = false;
        });
      }
    }
  }

  Future<void> _submitSingleChoiceOption(String optionLabel) async {
    if (_submitting || _currentAnswered) {
      return;
    }
    setState(() {
      _selectedOptions
        ..clear()
        ..add(optionLabel);
      _saveCurrentAnswerState();
    });
    await _submitResult(selectedOption: optionLabel, refreshAfterSubmit: false);
  }

  void _toggleMultiOption(String optionLabel) {
    if (_submitting || _currentAnswered) {
      return;
    }
    setState(() {
      if (_selectedOptions.contains(optionLabel)) {
        _selectedOptions.remove(optionLabel);
      } else {
        _selectedOptions.add(optionLabel);
      }
      _saveCurrentAnswerState();
    });
  }

  void _selectAllMultiOptions(int optionCount) {
    if (_submitting || _currentAnswered || _memorizeMode || optionCount <= 0) {
      return;
    }
    setState(() {
      _selectedOptions
        ..clear()
        ..addAll(
          List<String>.generate(
            optionCount,
            (int index) => _optionLabel(index),
          ),
        );
      _saveCurrentAnswerState();
    });
  }

  Future<void> _submitMultiOptions() async {
    if (_submitting || _currentAnswered) {
      return;
    }
    if (_selectedOptions.isEmpty) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('请先选择至少一个选项')));
      return;
    }
    await _submitResult(
      selectedOption: _joinOptionLabels(_selectedOptions),
      refreshAfterSubmit: false,
    );
  }

  Future<void> _submitFillBlankAnswer() async {
    if (_submitting || _currentAnswered) {
      return;
    }
    final String answer = _blankAnswerController.text.trim();
    if (answer.isEmpty) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('请先填写答案')));
      return;
    }
    await _submitResult(userAnswer: answer, refreshAfterSubmit: false);
  }

  Future<void> _submitOpenAnswer() async {
    if (_submitting || _currentAnswered) {
      return;
    }
    final String answer = _openAnswerController.text.trim();
    if (answer.isEmpty) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('请先填写作答内容')));
      return;
    }
    await _submitResult(userAnswer: answer, refreshAfterSubmit: false);
  }

  Future<void> _goNextQuestion() async {
    if (_practiceQuestions.isEmpty) {
      return;
    }

    int targetIndex = -1;
    if (_currentIndex < _practiceQuestions.length - 1) {
      targetIndex = _currentIndex + 1;
    } else {
      targetIndex = _practiceQuestions.indexWhere(
        (Map<String, dynamic> item) => item['completed'] != true,
      );
    }

    if (targetIndex >= 0 && targetIndex != _currentIndex) {
      setState(() {
        _switchToQuestion(targetIndex);
      });
      return;
    }

    await _flushPendingPracticeSync();
    await _loadBankDetail();
  }

  void _goPreviousQuestion() {
    if (_currentIndex <= 0) {
      return;
    }
    setState(() {
      _switchToQuestion(_currentIndex - 1);
    });
  }

  void _handleQuestionSwipe(DragEndDetails details) {
    if (_submitting || _practiceQuestions.isEmpty) {
      return;
    }

    final double velocity = details.primaryVelocity ?? 0;
    const double minSwipeVelocity = 420;
    if (velocity <= -minSwipeVelocity) {
      unawaited(_goNextQuestion());
      return;
    }
    if (velocity >= minSwipeVelocity) {
      _goPreviousQuestion();
    }
  }

  Future<void> _showModeSelector() async {
    final List<String> typeOptions = _availableTypes();
    final List<String> chapterOptions = _availableChapters();

    String draftMode = _practiceMode;
    String? draftType = _typeFilter;
    String? draftChapter = _chapterFilter;

    final bool? confirmed = await showModalBottomSheet<bool>(
      context: context,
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
                    ...<String>[
                      _modeSequential,
                      _modeRandom,
                      _modeChapter,
                      _modeType,
                      _modeWrong,
                    ].map((String mode) {
                      return RadioListTile<String>(
                        value: mode,
                        groupValue: draftMode,
                        contentPadding: EdgeInsets.zero,
                        dense: true,
                        title: Text(_modeLabel(mode)),
                        onChanged: (String? value) {
                          if (value == null) {
                            return;
                          }
                          setSheetState(() {
                            draftMode = value;
                            if (value != _modeType) {
                              draftType = null;
                            }
                            if (value != _modeChapter) {
                              draftChapter = null;
                            }
                          });
                        },
                      );
                    }),
                    if (draftMode == _modeType) ...<Widget>[
                      const SizedBox(height: 8),
                      DropdownButtonFormField<String>(
                        value: draftType,
                        decoration: const InputDecoration(labelText: '题型'),
                        hint: const Text('请选择题型'),
                        items: typeOptions
                            .map(
                              (String type) => DropdownMenuItem<String>(
                                value: type,
                                child: Text(type),
                              ),
                            )
                            .toList(),
                        onChanged: (String? value) {
                          setSheetState(() {
                            draftType = value;
                          });
                        },
                      ),
                    ],
                    if (draftMode == _modeChapter) ...<Widget>[
                      const SizedBox(height: 8),
                      DropdownButtonFormField<String?>(
                        value: draftChapter,
                        decoration: const InputDecoration(labelText: '章节（可选）'),
                        hint: const Text('不选则按全部章节顺序'),
                        items: <DropdownMenuItem<String?>>[
                          const DropdownMenuItem<String?>(
                            value: null,
                            child: Text('全部章节'),
                          ),
                          ...chapterOptions.map((String chapter) {
                            return DropdownMenuItem<String?>(
                              value: chapter,
                              child: Text(chapter),
                            );
                          }),
                        ],
                        onChanged: (String? value) {
                          setSheetState(() {
                            draftChapter = value;
                          });
                        },
                      ),
                    ],
                    const SizedBox(height: 16),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton(
                        onPressed: () => Navigator.of(context).pop(true),
                        child: const Text('应用模式'),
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
    if (confirmed != true || !mounted) {
      return;
    }

    if (draftMode == _modeType && draftType == null && typeOptions.isNotEmpty) {
      draftType = typeOptions.first;
    }

    setState(() {
      _practiceMode = draftMode;
      _typeFilter = draftMode == _modeType ? draftType : null;
      _chapterFilter = draftMode == _modeChapter ? draftChapter : null;
    });
    await _loadBankDetail();
  }

  String _buildAiPrompt(
    Map<String, dynamic> question,
    String questionType,
    List<String> options,
  ) {
    final String title = _readQuestionTitle(question);
    final String chapter = _normalizeChapter(question);
    final String analysis = _readQuestionAnalysis(question);
    final String knownAnswer = _currentAnswered
        ? _buildCorrectAnswerText(questionType, options)
        : '';

    final StringBuffer prompt = StringBuffer();
    prompt.writeln('请对下面这道题给出简明解析，适合考生快速复盘。');
    prompt.writeln('题型：$questionType');
    prompt.writeln('章节：$chapter');
    prompt.writeln('题目：$title');
    if (options.isNotEmpty) {
      for (int i = 0; i < options.length; i++) {
        prompt.writeln('${_optionLabel(i)}. ${options[i]}');
      }
    }
    if (knownAnswer.isNotEmpty) {
      prompt.writeln('已知正确答案：$knownAnswer');
    }
    if (analysis.isNotEmpty) {
      prompt.writeln('已有解析：$analysis');
    }
    prompt.writeln('请按“结论-推理步骤-易错点”输出。');
    return prompt.toString();
  }

  String _currentNoteContent(Map<String, dynamic> question) {
    final dynamic note = question['note'];
    if (note is Map) {
      return (note['content'] ?? '').toString().trim();
    }
    return '';
  }

  void _setQuestionNote(
    Map<String, dynamic> question,
    Map<String, dynamic> note,
  ) {
    final String content = (note['content'] ?? '').toString().trim();
    question['note'] = content.isEmpty ? null : note;
  }

  Future<void> _addQuestionToWrongBook(Map<String, dynamic> question) async {
    final String questionId = _questionKey(question);
    if (questionId.isEmpty ||
        _isWrongBookQuestion(question) ||
        _addingWrongBookQuestionKey != null) {
      return;
    }

    setState(() {
      _addingWrongBookQuestionKey = questionId;
    });
    try {
      final Map<String, dynamic> result = await ApiService.instance
          .addQuestionToWrongBook(
            bankId: widget.bankId,
            questionId: questionId,
          );
      if (!mounted || result['inWrongBook'] != true) {
        return;
      }
      setState(() {
        question['inWrongBook'] = true;
        final List<dynamic> allQuestions =
            _bankDetail?['questions'] as List<dynamic>? ?? <dynamic>[];
        for (final dynamic item in allQuestions) {
          if (item is Map && (item['id'] ?? '').toString() == questionId) {
            item['inWrongBook'] = true;
          }
        }
      });
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('已加入错题本')));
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
    } finally {
      if (mounted) {
        setState(() {
          _addingWrongBookQuestionKey = null;
        });
      }
    }
  }

  Future<void> _showNoteEditor(Map<String, dynamic> question) async {
    final String questionId = _questionKey(question);
    if (questionId.isEmpty) {
      return;
    }

    final TextEditingController controller = TextEditingController(
      text: _currentNoteContent(question),
    );
    bool saving = false;

    final Map<String, dynamic>? saved = await showDialog<Map<String, dynamic>?>(
      context: context,
      builder: (BuildContext dialogContext) {
        return StatefulBuilder(
          builder: (BuildContext context, StateSetter setDialogState) {
            Future<void> save(String content) async {
              setDialogState(() {
                saving = true;
              });
              try {
                final Map<String, dynamic> note = await ApiService.instance
                    .saveQuestionNote(
                      bankId: widget.bankId,
                      questionId: questionId,
                      content: content,
                    );
                if (dialogContext.mounted) {
                  Navigator.of(dialogContext).pop(note);
                }
              } catch (exception) {
                if (mounted) {
                  ScaffoldMessenger.of(this.context).showSnackBar(
                    SnackBar(
                      content: Text(
                        exception.toString().replaceFirst('ApiException: ', ''),
                      ),
                    ),
                  );
                }
                if (dialogContext.mounted) {
                  setDialogState(() {
                    saving = false;
                  });
                }
              }
            }

            Future<void> insertImage() async {
              try {
                final FilePickerResult? result = await FilePicker.platform
                    .pickFiles(type: FileType.image, withData: true);
                if (result == null || result.files.isEmpty) {
                  return;
                }
                final PlatformFile file = result.files.first;
                final List<int> bytes = file.bytes ?? <int>[];
                if (bytes.isEmpty) {
                  return;
                }
                setDialogState(() {
                  saving = true;
                });
                final Map<String, dynamic> uploadResult = await ApiService
                    .instance
                    .uploadImage(fileBytes: bytes, fileName: file.name);
                final String url = (uploadResult['url'] ?? '').toString();
                if (url.isEmpty) {
                  throw ApiException('上传失败，未返回 URL');
                }
                final String markdown = '\n![]($url)\n';
                final TextEditingValue oldValue = controller.value;
                final int cursorPos = oldValue.selection.baseOffset;
                final String oldText = oldValue.text;
                final String newText = cursorPos < 0
                    ? oldText + markdown
                    : oldText.substring(0, cursorPos) +
                          markdown +
                          oldText.substring(cursorPos);
                controller.value = TextEditingValue(
                  text: newText,
                  selection: TextSelection.collapsed(
                    offset: cursorPos < 0
                        ? newText.length
                        : cursorPos + markdown.length,
                  ),
                );
                setDialogState(() {
                  saving = false;
                });
              } catch (e) {
                if (mounted) {
                  ScaffoldMessenger.of(this.context).showSnackBar(
                    SnackBar(
                      content: Text(
                        e.toString().replaceFirst('ApiException: ', ''),
                      ),
                    ),
                  );
                }
                setDialogState(() {
                  saving = false;
                });
              }
            }

            return AlertDialog(
              title: const Text('题目笔记'),
              content: SizedBox(
                width: 420,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    Row(
                      children: <Widget>[
                        TextButton.icon(
                          onPressed: saving ? null : insertImage,
                          icon: const Icon(Icons.image_outlined, size: 18),
                          label: const Text('插入图片'),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: controller,
                      minLines: 8,
                      maxLines: 14,
                      enabled: !saving,
                      decoration: const InputDecoration(
                        hintText: '记录这道题的思路、易错点或复盘，支持 Markdown',
                        border: OutlineInputBorder(),
                      ),
                    ),
                  ],
                ),
              ),
              actions: <Widget>[
                TextButton(
                  onPressed: saving
                      ? null
                      : () => Navigator.of(dialogContext).pop(null),
                  child: const Text('取消'),
                ),
                if (_currentNoteContent(question).isNotEmpty)
                  TextButton(
                    onPressed: saving ? null : () => save(''),
                    child: const Text(
                      '删除',
                      style: TextStyle(color: Color(0xFFBA1A1A)),
                    ),
                  ),
                FilledButton(
                  onPressed: saving ? null : () => save(controller.text.trim()),
                  child: saving
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Text('保存'),
                ),
              ],
            );
          },
        );
      },
    );

    controller.dispose();
    if (saved == null || !mounted) {
      return;
    }

    setState(() {
      _setQuestionNote(question, saved);
    });
  }

  Future<void> _showAllNotesSheet() async {
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (BuildContext sheetContext) {
        return SafeArea(
          child: SizedBox(
            height: MediaQuery.of(sheetContext).size.height * 0.75,
            child: FutureBuilder<List<dynamic>>(
              future: ApiService.instance.listQuestionNotes(
                bankId: widget.bankId,
              ),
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
                                  return InkWell(
                                    onTap: () {
                                      final String questionId = _noteQuestionId(
                                        note,
                                      );
                                      final int targetIndex = _practiceQuestions
                                          .indexWhere((
                                            Map<String, dynamic> item,
                                          ) {
                                            return _questionKey(item) ==
                                                questionId;
                                          });
                                      Navigator.of(sheetContext).pop();
                                      if (targetIndex >= 0) {
                                        setState(() {
                                          _switchToQuestion(targetIndex);
                                        });
                                      }
                                    },
                                    borderRadius: BorderRadius.circular(14),
                                    child: Container(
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
                                            _noteTitle(note),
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

  String _noteTitle(Map<String, dynamic> note) {
    final String title = (note['questionTitle'] ?? '').toString().trim();
    if (title.isEmpty) {
      return '未命名题目';
    }
    return title.length > 48 ? '${title.substring(0, 48)}...' : title;
  }

  String _noteQuestionId(Map<String, dynamic> note) {
    return (note['questionId'] ?? note['question_id'] ?? '').toString();
  }

  String _noteUpdatedAt(Map<String, dynamic> note) {
    return (note['updatedAt'] ?? note['updated_at'] ?? '').toString();
  }

  void _openAiWithCurrentQuestion() {
    if (_practiceQuestions.isEmpty ||
        _currentIndex >= _practiceQuestions.length) {
      return;
    }

    final Map<String, dynamic> question = _practiceQuestions[_currentIndex];
    final String questionType = _readQuestionType(question);
    final List<String> options = _displayOptionsFor(question, questionType);
    final int? bankId = int.tryParse(widget.bankId);

    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (BuildContext context) {
          return AiScreen(
            initialContext: _buildAiPrompt(question, questionType, options),
            contextTitle: '已附带当前题目作为上下文',
            contextBankId: bankId,
          );
        },
      ),
    );
  }

  Future<void> _requestAiExplanation(
    Map<String, dynamic> question,
    String questionType,
    List<String> options,
  ) async {
    final String questionKey = _questionKey(question);
    if (questionKey.isEmpty) {
      return;
    }

    final _AiExplainState previous =
        _aiExplainCache[questionKey] ?? const _AiExplainState(loading: false);
    if (previous.loading) {
      return;
    }

    final String storedContent =
        (previous.content ?? question['aiExplanation'] ?? '').toString().trim();
    if (storedContent.isNotEmpty) {
      setState(() {
        _userRequestedAiExplainKeys.add(questionKey);
        _aiExplainCache[questionKey] = _AiExplainState(
          loading: false,
          content: storedContent,
        );
      });
      return;
    }

    setState(() {
      _userRequestedAiExplainKeys.add(questionKey);
      _aiExplainCache[questionKey] = _AiExplainState(
        loading: true,
        content: previous.content,
      );
    });

    try {
      final Map<String, dynamic> result = await ApiService.instance
          .generateQuestionAIExplanation(
            bankId: widget.bankId,
            questionId: questionKey,
          );

      String content = (result['content'] ?? '').toString().trim();
      if (content.isEmpty) {
        content = '暂无 AI 解析，请稍后重试。';
      }

      if (!mounted) {
        return;
      }
      setState(() {
        _aiExplainCache[questionKey] = _AiExplainState(
          loading: false,
          content: content,
        );
        question['aiExplanation'] = content;
      });
    } catch (exception) {
      if (!mounted) {
        return;
      }
      setState(() {
        _aiExplainCache[questionKey] = _AiExplainState(
          loading: false,
          content: previous.content,
          error: exception.toString().replaceFirst('ApiException: ', ''),
        );
      });
    }
  }

  Widget _buildAiExplainPromptButton(
    Map<String, dynamic> question,
    String questionType,
    List<String> options,
  ) {
    final String questionKey = _questionKey(question);
    final _AiExplainState state =
        _aiExplainCache[questionKey] ?? const _AiExplainState(loading: false);

    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Align(
        alignment: Alignment.centerRight,
        child: TextButton.icon(
          onPressed: state.loading
              ? null
              : () => _requestAiExplanation(question, questionType, options),
          icon: state.loading
              ? const SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Icon(Icons.auto_awesome, size: 18),
          label: Text(state.loading ? '生成中...' : '生成AI解析'),
        ),
      ),
    );
  }

  Widget _buildAiExplainSection(
    Map<String, dynamic> question,
    String questionType,
    List<String> options,
  ) {
    final String questionKey = _questionKey(question);
    final _AiExplainState state =
        _aiExplainCache[questionKey] ?? const _AiExplainState(loading: false);

    return Container(
      width: double.infinity,
      margin: const EdgeInsets.only(top: 14),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: const Color(0xFFF3F7FF),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              const Expanded(
                child: Text(
                  'AI解析',
                  style: TextStyle(fontWeight: FontWeight.bold),
                ),
              ),
              TextButton(
                onPressed: state.loading || state.content?.isNotEmpty == true
                    ? null
                    : () => _requestAiExplanation(
                        question,
                        questionType,
                        options,
                      ),
                child: Text(state.loading ? '生成中...' : '生成解析'),
              ),
            ],
          ),
          if (state.loading)
            const Padding(
              padding: EdgeInsets.only(top: 6),
              child: LinearProgressIndicator(minHeight: 4),
            ),
          if (state.error?.isNotEmpty == true) ...<Widget>[
            const SizedBox(height: 8),
            Text(
              state.error!,
              style: const TextStyle(color: Color(0xFFBA1A1A), fontSize: 12),
            ),
          ],
          const SizedBox(height: 8),
          SimpleMarkdown(
            (state.content?.trim().isNotEmpty == true)
                ? state.content!.trim()
                : '点击“生成解析”获取 AI 讲解。',
            style: const TextStyle(color: Color(0xFF0F172A), height: 1.5),
          ),
        ],
      ),
    );
  }

  Future<void> _showAnswerSheet() async {
    if (_practiceQuestions.isEmpty) {
      return;
    }
    final _PracticeStats stats = _buildPracticeStats(_practiceQuestions);

    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (BuildContext context) {
        return SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                const Text(
                  '答题卡',
                  style: TextStyle(fontSize: 20, fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 8),
                Text('当前第 ${_currentIndex + 1} 题 / 共 ${stats.total} 题'),
                const SizedBox(height: 12),
                Wrap(
                  spacing: 12,
                  runSpacing: 8,
                  children: <Widget>[
                    _buildStatChip(
                      '剩余 ${stats.remaining}',
                      const Color(0xFF747687),
                    ),
                    _buildStatChip(
                      '正确 ${stats.correct}',
                      const Color(0xFF006E28),
                    ),
                    _buildStatChip(
                      '错误 ${stats.wrong}',
                      const Color(0xFFBA1A1A),
                    ),
                    _buildStatChip(
                      '正确率 ${stats.accuracy.toStringAsFixed(1)}%',
                      const Color(0xFF0041D8),
                    ),
                  ],
                ),
                const SizedBox(height: 14),
                SizedBox(
                  height: 190,
                  child: GridView.builder(
                    itemCount: _practiceQuestions.length,
                    gridDelegate:
                        const SliverGridDelegateWithFixedCrossAxisCount(
                          crossAxisCount: 6,
                          mainAxisSpacing: 8,
                          crossAxisSpacing: 8,
                        ),
                    itemBuilder: (BuildContext context, int index) {
                      final Map<String, dynamic> item =
                          _practiceQuestions[index];
                      final bool isCurrent = index == _currentIndex;
                      final bool? correct = item['correct'] as bool?;
                      Color bgColor = const Color(0xFFF3F4F5);
                      Color textColor = const Color(0xFF747687);
                      if (correct == true) {
                        bgColor = const Color(0xFFE8F5E9);
                        textColor = const Color(0xFF006E28);
                      } else if (correct == false) {
                        bgColor = const Color(0xFFFFEBEE);
                        textColor = const Color(0xFFBA1A1A);
                      }

                      return InkWell(
                        borderRadius: BorderRadius.circular(10),
                        onTap: () {
                          setState(() {
                            _switchToQuestion(index);
                          });
                          Navigator.of(context).pop();
                        },
                        child: Container(
                          alignment: Alignment.center,
                          decoration: BoxDecoration(
                            color: bgColor,
                            borderRadius: BorderRadius.circular(10),
                            border: Border.all(
                              color: isCurrent
                                  ? const Color(0xFF0041D8)
                                  : Colors.transparent,
                              width: 2,
                            ),
                          ),
                          child: Text(
                            '${index + 1}',
                            style: TextStyle(
                              color: textColor,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      );
                    },
                  ),
                ),
                const SizedBox(height: 12),
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton(
                    onPressed: () async {
                      Navigator.of(context).pop();
                      await _confirmAndResetPractice();
                    },
                    style: OutlinedButton.styleFrom(
                      side: const BorderSide(color: Color(0xFFBA1A1A)),
                    ),
                    child: const Text(
                      '清空答题状态',
                      style: TextStyle(color: Color(0xFFBA1A1A)),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _buildStatChip(String text, Color color) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        color: color.withOpacity(0.1),
        borderRadius: BorderRadius.circular(16),
      ),
      child: Text(
        text,
        style: TextStyle(
          color: color,
          fontWeight: FontWeight.bold,
          fontSize: 12,
        ),
      ),
    );
  }

  Future<void> _confirmAndResetPractice() async {
    final bool? confirmed = await showDialog<bool>(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          title: const Text('从头再来'),
          content: const Text('将清空当前题库的作答状态，是否继续？'),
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
              child: const Text('清空'),
            ),
          ],
        );
      },
    );
    if (confirmed != true) {
      return;
    }

    try {
      await ApiService.instance.resetPractice(widget.bankId);
      if (!mounted) {
        return;
      }
      setState(() {
        _answerStateCache.clear();
        _aiExplainCache.clear();
        _userRequestedAiExplainKeys.clear();
        _optionOrderCache.clear();
        _randomSeed = DateTime.now().millisecondsSinceEpoch;
        _practiceQuestions.clear();
        _currentIndex = 0;
        _resetAnswerState();
      });
      await _loadBankDetail();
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

  _PracticeStats _buildPracticeStats(List<Map<String, dynamic>> questions) {
    final int total = questions.length;
    final int completed = questions.where((Map<String, dynamic> item) {
      return item['completed'] == true;
    }).length;
    final int correct = questions.where((Map<String, dynamic> item) {
      return item['correct'] == true;
    }).length;
    final int wrong = questions.where((Map<String, dynamic> item) {
      return item['correct'] == false;
    }).length;
    final int remaining = (total - completed).clamp(0, total);
    final double accuracy = completed == 0 ? 0 : (correct * 100.0 / completed);
    final int score = total == 0 ? 0 : (correct * 100 / total).round();

    return _PracticeStats(
      total: total,
      completed: completed,
      correct: correct,
      wrong: wrong,
      remaining: remaining,
      accuracy: accuracy,
      score: score,
    );
  }

  @override
  Widget build(BuildContext context) {
    final bool hasQuestions = _practiceQuestions.isNotEmpty;
    final bool allCompleted =
        hasQuestions &&
        !_allowCompletedPractice &&
        _practiceQuestions.every(
          (Map<String, dynamic> item) => item['completed'] == true,
        );
    if (allCompleted && !_celebrationController.isAnimating) {
      _celebrationController.repeat();
    } else if (!allCompleted && _celebrationController.isAnimating) {
      _celebrationController.stop();
    }
    final Map<String, dynamic>? current =
        hasQuestions &&
            _currentIndex < _practiceQuestions.length &&
            _currentIndex >= 0
        ? _practiceQuestions[_currentIndex]
        : null;
    final String questionType = current == null
        ? ''
        : _readQuestionType(current);
    final List<String> options = current == null
        ? <String>[]
        : _displayOptionsFor(current, questionType);

    return Scaffold(
      backgroundColor: const Color(0xFFF8F9FA),
      appBar: AppBar(
        title: Text(
          _practiceMode == _modeWrong
              ? '${(_bankDetail?['name'] ?? '刷题练习').toString()} - 错题本'
              : (_bankDetail?['name'] ?? '刷题练习').toString(),
        ),
        actions: <Widget>[
          IconButton(
            onPressed: _showModeSelector,
            icon: const Icon(Icons.tune),
            tooltip: '刷题模式',
          ),
          IconButton(
            onPressed: _showAnswerSheet,
            icon: const Icon(Icons.dashboard_outlined),
            tooltip: '答题卡',
          ),
          IconButton(
            onPressed: _showAllNotesSheet,
            icon: const Icon(Icons.edit_note),
            tooltip: '我的笔记',
          ),
          IconButton(
            onPressed: _loadBankDetail,
            icon: const Icon(Icons.refresh),
          ),
        ],
      ),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : _error != null
          ? Center(
              child: TextButton(
                onPressed: _loadBankDetail,
                child: Text('$_error，点击重试'),
              ),
            )
          : RefreshIndicator(
              onRefresh: _loadBankDetail,
              child: SingleChildScrollView(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    _buildSummaryCard(),
                    const SizedBox(height: 20),
                    if (!hasQuestions)
                      _buildEmptyState()
                    else if (allCompleted)
                      _buildCompletedState(_practiceQuestions)
                    else if (current != null)
                      GestureDetector(
                        behavior: HitTestBehavior.translucent,
                        onHorizontalDragEnd: _handleQuestionSwipe,
                        child: _buildQuestionCard(
                          question: current,
                          total: _practiceQuestions.length,
                          questionType: questionType,
                          options: options,
                        ),
                      )
                    else
                      const Text('暂无可练习题目'),
                  ],
                ),
              ),
            ),
      floatingActionButton: hasQuestions && current != null
          ? FloatingActionButton(
              onPressed: _openAiWithCurrentQuestion,
              backgroundColor: const Color(0xFF0041D8),
              child: const Icon(Icons.psychology, color: Colors.white),
            )
          : null,
    );
  }

  Widget _buildSummaryCard() {
    final _PracticeStats stats = _buildPracticeStats(_practiceQuestions);
    final int fallbackProgress = _asInt(_bankDetail?['progress']);
    final int fallbackStudied = _asInt(_bankDetail?['studiedCount']);
    final int fallbackTotal = _asInt(_bankDetail?['totalCount']);
    final int total = stats.total > 0 ? stats.total : fallbackTotal;
    final int studied = stats.total > 0 ? stats.completed : fallbackStudied;
    final int progress = total == 0
        ? fallbackProgress
        : ((studied / total) * 100).round().clamp(0, 100);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(20),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            '进度 $progress%',
            style: const TextStyle(fontSize: 20, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 8),
          Text('已完成 $studied / $total 题'),
          const SizedBox(height: 4),
          Text(
            _modeDetailText().isEmpty
                ? '当前模式：${_modeLabel(_practiceMode)}'
                : '当前模式：${_modeLabel(_practiceMode)}（${_modeDetailText()}）',
            style: const TextStyle(color: Color(0xFF5F6368), fontSize: 12),
          ),
          const SizedBox(height: 10),
          LinearProgressIndicator(
            value: total == 0 ? 0 : (studied / total).clamp(0, 1),
            minHeight: 8,
            borderRadius: BorderRadius.circular(4),
          ),
        ],
      ),
    );
  }

  Widget _buildEmptyState() {
    final String text = _practiceMode == _modeWrong
        ? '当前没有错题，可返回继续正常刷题。'
        : '这个题库还没有题目，请先在题库详情页新增题目。';

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(text),
    );
  }

  Widget _buildCompletedState(List<Map<String, dynamic>> questions) {
    final _PracticeStats stats = _buildPracticeStats(questions);
    final String accuracy = stats.accuracy.toStringAsFixed(1);

    return ClipRRect(
      borderRadius: BorderRadius.circular(24),
      child: Stack(
        children: <Widget>[
          Positioned.fill(
            child: AnimatedBuilder(
              animation: _celebrationController,
              builder: (BuildContext context, Widget? child) {
                return CustomPaint(
                  painter: _CelebrationPainter(
                    progress: _celebrationController.value,
                    score: stats.score,
                  ),
                );
              },
            ),
          ),
          Container(
            width: double.infinity,
            padding: const EdgeInsets.all(26),
            decoration: const BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: <Color>[Color(0xFF0041D8), Color(0xFF2F67FF)],
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.center,
              children: <Widget>[
                Align(
                  alignment: Alignment.centerLeft,
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 6,
                    ),
                    decoration: BoxDecoration(
                      color: Colors.white.withValues(alpha: 0.16),
                      borderRadius: BorderRadius.circular(999),
                    ),
                    child: const Text(
                      '本轮已完成',
                      style: TextStyle(
                        color: Colors.white,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ),
                const SizedBox(height: 18),
                const Text(
                  '本次得分',
                  style: TextStyle(color: Colors.white70, fontSize: 15),
                ),
                const SizedBox(height: 4),
                Text(
                  '${stats.score}',
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 82,
                    height: 0.95,
                    fontWeight: FontWeight.w900,
                  ),
                ),
                const Text(
                  '分',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 20,
                    fontWeight: FontWeight.bold,
                  ),
                ),
                const SizedBox(height: 22),
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 14,
                  ),
                  decoration: BoxDecoration(
                    color: Colors.white.withValues(alpha: 0.14),
                    borderRadius: BorderRadius.circular(18),
                    border: Border.all(
                      color: Colors.white.withValues(alpha: 0.18),
                    ),
                  ),
                  child: Row(
                    children: <Widget>[
                      _buildCompletedMetric('正确', '${stats.correct}'),
                      _buildCompletedMetric('错误', '${stats.wrong}'),
                      _buildCompletedMetric('正确率', '$accuracy%'),
                    ],
                  ),
                ),
                const SizedBox(height: 20),
                Row(
                  children: <Widget>[
                    Expanded(
                      child: OutlinedButton(
                        onPressed: _confirmAndResetPractice,
                        style: OutlinedButton.styleFrom(
                          foregroundColor: Colors.white,
                          side: const BorderSide(color: Colors.white70),
                        ),
                        child: const Text('从头再来'),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: ElevatedButton(
                        onPressed: _loadBankDetail,
                        style: ElevatedButton.styleFrom(
                          foregroundColor: const Color(0xFF0041D8),
                          backgroundColor: Colors.white,
                        ),
                        child: const Text('刷新状态'),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildCompletedMetric(String label, String value) {
    return Expanded(
      child: Column(
        children: <Widget>[
          Text(
            value,
            style: const TextStyle(
              color: Colors.white,
              fontSize: 20,
              fontWeight: FontWeight.w800,
            ),
          ),
          const SizedBox(height: 4),
          Text(label, style: const TextStyle(color: Colors.white70)),
        ],
      ),
    );
  }

  Widget _buildQuestionCard({
    required Map<String, dynamic> question,
    required int total,
    required String questionType,
    required List<String> options,
  }) {
    final String title = _readQuestionTitle(question);
    final bool isChoiceQuestion = options.isNotEmpty;
    final bool isMultiChoice = _isMultiChoiceType(questionType);
    final bool isFillBlank = _isFillBlankType(questionType);
    final String noteContent = _currentNoteContent(question);
    final String questionKey = _questionKey(question);
    final bool isInWrongBook = _isWrongBookQuestion(question);
    final bool isAddingToWrongBook = _addingWrongBookQuestionKey == questionKey;
    final bool memorizeReveal = _memorizeMode && !_currentAnswered;
    final Set<String> memorizeCorrectOptions = memorizeReveal
        ? _revealedCorrectOptionsFor(question)
        : const <String>{};

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(20),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            '第 ${_currentIndex + 1} / $total 题',
            style: const TextStyle(
              color: Color(0xFF747687),
              fontWeight: FontWeight.bold,
            ),
          ),
          const SizedBox(height: 12),
          Text(
            title.isEmpty ? '（题目内容为空）' : title,
            style: const TextStyle(fontSize: 22, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 8),
          Row(
            children: <Widget>[
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: 4,
                ),
                decoration: BoxDecoration(
                  color: const Color(0xFFE3F2FD),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Text(
                  questionType,
                  style: const TextStyle(color: Color(0xFF0041D8)),
                ),
              ),
              const Spacer(),
              IconButton(
                onPressed: isInWrongBook || _addingWrongBookQuestionKey != null
                    ? null
                    : () => _addQuestionToWrongBook(question),
                tooltip: isInWrongBook ? '已在错题本' : '加入错题本',
                color: const Color(0xFFF59E0B),
                icon: isAddingToWrongBook
                    ? const SizedBox(
                        width: 18,
                        height: 18,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : Icon(
                        isInWrongBook
                            ? Icons.bookmark
                            : Icons.bookmark_add_outlined,
                        size: 20,
                      ),
              ),
              TextButton.icon(
                onPressed: () => _showNoteEditor(question),
                icon: const Icon(Icons.edit_note, size: 18),
                label: Text(noteContent.isEmpty ? '添加笔记' : '编辑笔记'),
              ),
            ],
          ),
          if (isChoiceQuestion) ...<Widget>[
            const SizedBox(height: 20),
            Text(
              isMultiChoice ? '请选择一个或多个答案' : '请选择一个答案',
              style: const TextStyle(
                color: Color(0xFF747687),
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 10),
            ...List<Widget>.generate(options.length, (int index) {
              final String optionLabel = _optionLabel(index);
              final _OptionStyle style = _buildOptionStyle(
                optionLabel,
                revealAnswers: memorizeReveal,
                revealedCorrectOptions: memorizeCorrectOptions,
              );

              return Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: OutlinedButton(
                  onPressed: (_submitting || _currentAnswered || _memorizeMode)
                      ? null
                      : () {
                          if (isMultiChoice) {
                            _toggleMultiOption(optionLabel);
                          } else {
                            _submitSingleChoiceOption(optionLabel);
                          }
                        },
                  style: OutlinedButton.styleFrom(
                    padding: const EdgeInsets.all(12),
                    alignment: Alignment.centerLeft,
                    backgroundColor: style.backgroundColor,
                    side: BorderSide(color: style.borderColor),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                  ),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Container(
                        width: 22,
                        height: 22,
                        decoration: BoxDecoration(
                          color: style.labelBackgroundColor,
                          shape: BoxShape.circle,
                        ),
                        child: Center(
                          child: Text(
                            optionLabel,
                            style: TextStyle(
                              color: style.labelTextColor,
                              fontSize: 12,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          options[index],
                          style: TextStyle(
                            color: style.textColor,
                            fontSize: 14,
                            fontWeight: style.fontWeight,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              );
            }),
            if (isMultiChoice &&
                !_currentAnswered &&
                !_memorizeMode) ...<Widget>[
              const SizedBox(height: 6),
              Row(
                children: <Widget>[
                  Expanded(
                    child: OutlinedButton(
                      onPressed: _submitting
                          ? null
                          : () => _selectAllMultiOptions(options.length),
                      child: const Text('全选'),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: ElevatedButton(
                      onPressed: _submitting ? null : _submitMultiOptions,
                      child: const Text('提交答案'),
                    ),
                  ),
                ],
              ),
            ],
          ],
          if (isFillBlank) ...<Widget>[
            const SizedBox(height: 20),
            const Text(
              '请输入答案',
              style: TextStyle(
                color: Color(0xFF747687),
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _blankAnswerController,
              enabled: !_currentAnswered && !_submitting && !_memorizeMode,
              decoration: const InputDecoration(
                hintText: '输入你的答案',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            SizedBox(
              width: double.infinity,
              child: ElevatedButton(
                onPressed: (_submitting || _currentAnswered || _memorizeMode)
                    ? null
                    : _submitFillBlankAnswer,
                child: const Text('提交答案'),
              ),
            ),
          ],
          if (!isChoiceQuestion && !isFillBlank) ...<Widget>[
            const SizedBox(height: 20),
            const Text(
              '请输入你的作答',
              style: TextStyle(
                color: Color(0xFF747687),
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _openAnswerController,
              enabled: !_currentAnswered && !_submitting && !_memorizeMode,
              minLines: 4,
              maxLines: 10,
              decoration: const InputDecoration(
                hintText: '在此输入你的解答',
                border: OutlineInputBorder(),
                alignLabelWithHint: true,
              ),
            ),
            const SizedBox(height: 12),
            if (!_currentAnswered && !_memorizeMode)
              SizedBox(
                width: double.infinity,
                child: ElevatedButton(
                  onPressed: _submitting ? null : _submitOpenAnswer,
                  child: _submitting
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Text('提交答案'),
                ),
              ),
          ],
          if (_currentAnswered || _memorizeMode) ...<Widget>[
            const SizedBox(height: 14),
            _buildResultPanel(
              question: question,
              questionType: questionType,
              options: options,
              memorizeReveal: memorizeReveal,
            ),
          ],
          _buildNoteSection(question),
          if (_shouldShowAiExplainSection(question))
            _buildAiExplainSection(question, questionType, options)
          else
            _buildAiExplainPromptButton(question, questionType, options),
          const SizedBox(height: 12),
          Row(
            children: <Widget>[
              Switch(
                value: _memorizeMode,
                onChanged: (bool value) {
                  setState(() {
                    _memorizeMode = value;
                  });
                  AppSettingsStore.instance.updateMemorizeMode(value);
                },
              ),
              const Text('背题模式'),
            ],
          ),
          Row(
            children: <Widget>[
              Checkbox(
                value: _autoNextOnCorrect,
                onChanged: (bool? value) {
                  final bool nextValue = value ?? false;
                  setState(() {
                    _autoNextOnCorrect = nextValue;
                  });
                  AppSettingsStore.instance.updateAutoNextOnCorrect(nextValue);
                },
              ),
              const Text('答对后自动下一题'),
            ],
          ),
          Row(
            children: <Widget>[
              Expanded(
                child: OutlinedButton.icon(
                  onPressed: _submitting || _currentIndex <= 0
                      ? null
                      : _goPreviousQuestion,
                  icon: const Icon(Icons.arrow_back),
                  label: const Text('上一题'),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: FilledButton.icon(
                  onPressed: _submitting ? null : _goNextQuestion,
                  icon: const Icon(Icons.arrow_forward),
                  label: const Text('下一题'),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildResultPanel({
    required Map<String, dynamic> question,
    required String questionType,
    required List<String> options,
    bool memorizeReveal = false,
  }) {
    final bool isCorrect = _answerCorrect == true;
    final String answerText = memorizeReveal
        ? _buildRevealedAnswerText(question, questionType, options)
        : _buildCorrectAnswerText(questionType, options);
    final String rawAnalysis = memorizeReveal
        ? _composeQuestionAnalysis(question)
        : _resultAnalysis;
    final String analysisText = rawAnalysis.trim().isEmpty
        ? '暂无解析'
        : rawAnalysis.trim();
    final Color backgroundColor = memorizeReveal
        ? const Color(0xFFE8F0FF)
        : isCorrect
        ? const Color(0xFFE8F5E9)
        : const Color(0xFFFFEBEE);
    final Color titleColor = memorizeReveal
        ? const Color(0xFF0041D8)
        : isCorrect
        ? const Color(0xFF006E28)
        : const Color(0xFFBA1A1A);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: backgroundColor,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            memorizeReveal ? '背题模式：已显示答案' : _resultMessage,
            style: TextStyle(
              color: titleColor,
              fontWeight: FontWeight.bold,
              fontSize: 16,
            ),
          ),
          if (_aiScore != null) ...<Widget>[
            const SizedBox(height: 6),
            Text(
              'AI 评分：$_aiScore 分',
              style: const TextStyle(fontWeight: FontWeight.w700),
            ),
          ],
          if (_aiFeedback.trim().isNotEmpty) ...<Widget>[
            const SizedBox(height: 6),
            Text('AI 点评：${_aiFeedback.trim()}'),
          ],
          if (answerText.isNotEmpty) ...<Widget>[
            const SizedBox(height: 6),
            Text(
              '参考答案：$answerText',
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
          ],
          const SizedBox(height: 6),
          const Text('解析：', style: TextStyle(fontWeight: FontWeight.w600)),
          const SizedBox(height: 4),
          SimpleMarkdown(
            analysisText,
            style: const TextStyle(color: Color(0xFF0F172A), height: 1.5),
          ),
        ],
      ),
    );
  }

  Set<String> _revealedCorrectOptionsFor(Map<String, dynamic> question) {
    final String questionType = _readQuestionType(question);
    final List<String> originalOptions = _extractEffectiveOptions(
      question,
      questionType,
    );
    if (originalOptions.isEmpty) {
      return <String>{};
    }
    return _originalLabelsToDisplayLabels(
      question,
      _labelsFromAnswerText(_readQuestionAnswer(question), originalOptions),
    );
  }

  String _buildRevealedAnswerText(
    Map<String, dynamic> question,
    String questionType,
    List<String> options,
  ) {
    if (options.isEmpty) {
      return _composeReferenceAnswer(question);
    }

    final Set<String> labels = _revealedCorrectOptionsFor(question);
    if (labels.isEmpty) {
      return _readQuestionAnswer(question);
    }
    final List<String> orderedLabels = labels.toList()..sort();
    return orderedLabels
        .map(
          (String label) => _labelWithOptionText(label, options, questionType),
        )
        .join('；');
  }

  Widget _buildNoteSection(Map<String, dynamic> question) {
    final String noteContent = _currentNoteContent(question);

    return Container(
      width: double.infinity,
      margin: const EdgeInsets.only(top: 14),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: const Color(0xFFFFFBEB),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: const Color(0xFFFACC15).withOpacity(0.35)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              const Expanded(
                child: Text(
                  '我的笔记',
                  style: TextStyle(fontWeight: FontWeight.bold),
                ),
              ),
              TextButton(
                onPressed: () => _showNoteEditor(question),
                child: Text(noteContent.isEmpty ? '添加' : '编辑'),
              ),
            ],
          ),
          const SizedBox(height: 8),
          if (noteContent.isEmpty)
            const Text('暂无笔记', style: TextStyle(color: Color(0xFF747687)))
          else
            SimpleMarkdown(
              noteContent,
              style: const TextStyle(color: Color(0xFF0F172A), height: 1.5),
            ),
        ],
      ),
    );
  }

  String _buildCorrectAnswerText(String questionType, List<String> options) {
    // 填空 / 开放题：直接展示后端返回的参考答案文本
    if ((_correctTextAnswer ?? '').trim().isNotEmpty) {
      return (_correctTextAnswer ?? '').trim();
    }
    if (_correctOptions.isEmpty) {
      return '';
    }
    final List<String> labels = _correctOptions.toList()..sort();
    final List<String> textList = <String>[];
    for (final String label in labels) {
      textList.add(_labelWithOptionText(label, options, questionType));
    }
    return textList.join('；');
  }

  String _labelWithOptionText(
    String label,
    List<String> options,
    String questionType,
  ) {
    final int index = _labelIndex(label);
    if (index < 0 || index >= options.length) {
      return label;
    }
    if (_isJudgeType(questionType)) {
      return options[index];
    }
    return '$label. ${options[index]}';
  }

  _OptionStyle _buildOptionStyle(
    String optionLabel, {
    bool revealAnswers = false,
    Set<String>? revealedCorrectOptions,
  }) {
    final Set<String> visibleCorrectOptions = revealAnswers
        ? (revealedCorrectOptions ?? _correctOptions)
        : _correctOptions;
    final bool isSelected = _selectedOptions.contains(optionLabel);
    final bool isCorrectOption =
        (_currentAnswered || revealAnswers) &&
        visibleCorrectOptions.contains(optionLabel);
    final bool isWrongSelected =
        _currentAnswered &&
        isSelected &&
        !visibleCorrectOptions.contains(optionLabel);

    if (isCorrectOption) {
      return const _OptionStyle(
        borderColor: Color(0xFF006E28),
        backgroundColor: Color(0xFFE8F5E9),
        labelBackgroundColor: Color(0xFF006E28),
        labelTextColor: Colors.white,
        textColor: Color(0xFF006E28),
        fontWeight: FontWeight.bold,
      );
    }
    if (isWrongSelected) {
      return const _OptionStyle(
        borderColor: Color(0xFFBA1A1A),
        backgroundColor: Color(0xFFFFEBEE),
        labelBackgroundColor: Color(0xFFBA1A1A),
        labelTextColor: Colors.white,
        textColor: Color(0xFFBA1A1A),
        fontWeight: FontWeight.bold,
      );
    }
    if (isSelected) {
      return const _OptionStyle(
        borderColor: Color(0xFF0041D8),
        backgroundColor: Color(0xFFE8F0FF),
        labelBackgroundColor: Color(0xFF0041D8),
        labelTextColor: Colors.white,
        textColor: Color(0xFF0F172A),
        fontWeight: FontWeight.w600,
      );
    }
    return const _OptionStyle(
      borderColor: Color(0xFFE1E3E4),
      backgroundColor: Colors.white,
      labelBackgroundColor: Color(0xFFF3F4F5),
      labelTextColor: Color(0xFF747687),
      textColor: Color(0xFF212121),
      fontWeight: FontWeight.normal,
    );
  }

  String _readQuestionTitle(Map<String, dynamic> question) {
    const List<String> candidates = <String>[
      'title',
      'question_title',
      'content',
      'stem',
      'question',
    ];
    for (final String key in candidates) {
      final String value = (question[key] ?? '').toString().trim();
      if (value.isNotEmpty) {
        return value;
      }
    }
    return '';
  }

  String _readQuestionType(Map<String, dynamic> question) {
    const List<String> candidates = <String>['type', 'question_type'];
    for (final String key in candidates) {
      final String value = (question[key] ?? '').toString().trim();
      if (value.isNotEmpty) {
        return value;
      }
    }
    return '';
  }

  String _readQuestionAnalysis(Map<String, dynamic> question) {
    const List<String> candidates = <String>[
      'analysis',
      'explanation',
      'answer_analysis',
      'parse',
      '解析',
    ];
    for (final String key in candidates) {
      final String value = (question[key] ?? '').toString().trim();
      if (value.isNotEmpty) {
        return value;
      }
    }
    return '';
  }

  List<String> _extractOptions(Map<String, dynamic> question) {
    final dynamic rawOptions =
        question['options'] ??
        question['question_options'] ??
        question['option_list'] ??
        question['question_options_json'];
    if (rawOptions is List) {
      return rawOptions
          .map((dynamic item) => item.toString().trim())
          .where((String item) => item.isNotEmpty)
          .toList();
    }
    if (rawOptions is String) {
      final String text = rawOptions.trim();
      if (text.isEmpty) {
        return <String>[];
      }
      try {
        final dynamic decoded = jsonDecode(text);
        if (decoded is List) {
          return decoded
              .map((dynamic item) => item.toString().trim())
              .where((String item) => item.isNotEmpty)
              .toList();
        }
      } catch (_) {
        return <String>[];
      }
    }

    final List<String> optionFields = <String>[
      'option_a',
      'optionA',
      'a',
      'option_b',
      'optionB',
      'b',
      'option_c',
      'optionC',
      'c',
      'option_d',
      'optionD',
      'd',
    ];
    final List<String> fromFields = <String>[];
    for (final String key in optionFields) {
      final String value = (question[key] ?? '').toString().trim();
      if (value.isNotEmpty) {
        fromFields.add(value);
      }
    }
    return fromFields;
  }

  List<String> _extractEffectiveOptions(
    Map<String, dynamic> question,
    String questionType,
  ) {
    final List<String> rawOptions = _extractOptions(question);
    if (rawOptions.isNotEmpty) {
      return rawOptions;
    }
    if (_isJudgeType(questionType)) {
      return const <String>['正确', '错误'];
    }
    return <String>[];
  }

  bool _isMultiChoiceType(String questionType) {
    final String normalized = questionType.toLowerCase();
    return questionType.contains('多选') || normalized.contains('multi');
  }

  bool _isJudgeType(String questionType) {
    final String normalized = questionType.toLowerCase();
    return questionType.contains('判断') ||
        normalized.contains('judge') ||
        normalized.contains('true/false') ||
        normalized.contains('truefalse');
  }

  bool _isFillBlankType(String questionType) {
    final String normalized = questionType.toLowerCase();
    return questionType.contains('填空') ||
        normalized.contains('blank') ||
        normalized.contains('fill');
  }

  Set<String> _parseOptionLabels(String rawAnswer) {
    final String normalized = rawAnswer.trim().toUpperCase();
    if (normalized.isEmpty) {
      return <String>{};
    }
    if (RegExp(r'^[A-Z]+$').hasMatch(normalized)) {
      return normalized.split('').toSet();
    }
    final List<String> parts = normalized
        .split(RegExp(r'[,，、\s]+'))
        .map((String item) => item.trim())
        .where((String item) => item.isNotEmpty)
        .toList();
    final Set<String> result = <String>{};
    for (final String item in parts) {
      if (item.length == 1 &&
          item.codeUnitAt(0) >= 65 &&
          item.codeUnitAt(0) <= 90) {
        result.add(item);
      }
    }
    return result;
  }

  String _joinOptionLabels(Set<String> labels) {
    final List<String> ordered = labels.toList()
      ..sort((String left, String right) => left.compareTo(right));
    return ordered.join(',');
  }

  String _optionLabel(int index) {
    if (index < 0 || index >= 26) {
      return '${index + 1}';
    }
    final int code = 'A'.codeUnitAt(0) + index;
    return String.fromCharCode(code);
  }

  int _labelIndex(String label) {
    final String normalized = label.trim().toUpperCase();
    if (normalized.length != 1) {
      return -1;
    }
    final int code = normalized.codeUnitAt(0);
    if (code < 65 || code > 90) {
      return -1;
    }
    return code - 65;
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

class _PracticeSelection {
  _PracticeSelection({
    required this.questions,
    required this.allowCompletedPractice,
  });

  final List<Map<String, dynamic>> questions;
  final bool allowCompletedPractice;
}

class _PracticeStats {
  _PracticeStats({
    required this.total,
    required this.completed,
    required this.correct,
    required this.wrong,
    required this.remaining,
    required this.accuracy,
    required this.score,
  });

  final int total;
  final int completed;
  final int correct;
  final int wrong;
  final int remaining;
  final double accuracy;
  final int score;
}

class _LocalAnswerResult {
  const _LocalAnswerResult({
    required this.correct,
    required this.selectedDisplayOptions,
    required this.correctDisplayOptions,
    required this.correctTextAnswer,
    required this.analysis,
    required this.syncSelectedOption,
    required this.syncUserAnswer,
  });

  final bool correct;
  final Set<String> selectedDisplayOptions;
  final Set<String> correctDisplayOptions;
  final String? correctTextAnswer;
  final String analysis;
  final String? syncSelectedOption;
  final String? syncUserAnswer;
}

class _AiExplainState {
  const _AiExplainState({required this.loading, this.content, this.error});

  final bool loading;
  final String? content;
  final String? error;
}

class _PracticeAnswerState {
  const _PracticeAnswerState({
    required this.selectedOptions,
    required this.correctOptions,
    required this.currentAnswered,
    this.answerCorrect,
    this.correctTextAnswer,
    this.resultMessage = '',
    this.resultAnalysis = '',
    this.aiScore,
    this.aiFeedback = '',
    this.blankAnswer = '',
    this.openAnswer = '',
  });

  final List<String> selectedOptions;
  final List<String> correctOptions;
  final bool currentAnswered;
  final bool? answerCorrect;
  final String? correctTextAnswer;
  final String resultMessage;
  final String resultAnalysis;
  final int? aiScore;
  final String aiFeedback;
  final String blankAnswer;
  final String openAnswer;
}

class _CelebrationPainter extends CustomPainter {
  _CelebrationPainter({required this.progress, required this.score});

  final double progress;
  final int score;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final List<Color> colors = <Color>[
      const Color(0xFFFFC857),
      const Color(0xFF2DD4BF),
      const Color(0xFFFF6B6B),
      const Color(0xFFFFFFFF),
      const Color(0xFFB8D4FF),
    ];
    final Paint paint = Paint()..strokeCap = StrokeCap.round;
    final double baseRadius = math.min(size.width, size.height);
    final List<Offset> centers = <Offset>[
      Offset(size.width * 0.18, size.height * 0.20),
      Offset(size.width * 0.82, size.height * 0.22),
      Offset(size.width * 0.28, size.height * 0.68),
      Offset(size.width * 0.76, size.height * 0.72),
    ];

    for (int i = 0; i < centers.length; i++) {
      final double phase = (progress + i * 0.23) % 1.0;
      final double radius = 18 + phase * baseRadius * 0.30;
      final double opacity = math.sin(phase * math.pi).clamp(0.0, 1.0);

      for (int ray = 0; ray < 12; ray++) {
        final double angle = ray * math.pi * 2 / 12 + i * 0.38;
        final Offset start =
            centers[i] +
            Offset(
              math.cos(angle) * radius * 0.42,
              math.sin(angle) * radius * 0.42,
            );
        final Offset end =
            centers[i] +
            Offset(math.cos(angle) * radius, math.sin(angle) * radius);
        paint
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2.2
          ..color = colors[(ray + i) % colors.length].withValues(
            alpha: opacity * 0.72,
          );
        canvas.drawLine(start, end, paint);
        paint.style = PaintingStyle.fill;
        canvas.drawCircle(end, 2.3, paint);
      }
    }

    final double fallOffset = progress * (size.height + 48);
    final int confettiWidth = math.max(1, size.width.round());
    for (int i = 0; i < 38; i++) {
      final double x = ((i * 47 + score * 5) % confettiWidth).toDouble();
      final double y = (fallOffset + i * 29) % (size.height + 48) - 24;
      final double angle = progress * math.pi * 2 + i * 0.41;
      paint
        ..style = PaintingStyle.fill
        ..color = colors[i % colors.length].withValues(alpha: 0.55);
      canvas.save();
      canvas.translate(x, y);
      canvas.rotate(angle);
      canvas.drawRRect(
        RRect.fromRectAndRadius(
          Rect.fromCenter(center: Offset.zero, width: 5, height: 12),
          const Radius.circular(1.5),
        ),
        paint,
      );
      canvas.restore();
    }
  }

  @override
  bool shouldRepaint(covariant _CelebrationPainter oldDelegate) {
    return oldDelegate.progress != progress || oldDelegate.score != score;
  }
}

class _OptionStyle {
  const _OptionStyle({
    required this.borderColor,
    required this.backgroundColor,
    required this.labelBackgroundColor,
    required this.labelTextColor,
    required this.textColor,
    required this.fontWeight,
  });

  final Color borderColor;
  final Color backgroundColor;
  final Color labelBackgroundColor;
  final Color labelTextColor;
  final Color textColor;
  final FontWeight fontWeight;
}
