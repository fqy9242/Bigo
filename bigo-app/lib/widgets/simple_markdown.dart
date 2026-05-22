import 'package:flutter/material.dart';

class SimpleMarkdown extends StatelessWidget {
  const SimpleMarkdown(this.data, {super.key, this.style});

  final String data;
  final TextStyle? style;

  @override
  Widget build(BuildContext context) {
    final TextStyle baseStyle =
        style ??
        Theme.of(context).textTheme.bodyMedium ??
        const TextStyle(fontSize: 14);
    final List<String> lines = data.trim().split(RegExp(r'\r?\n'));
    final List<Widget> children = <Widget>[];

    for (final String rawLine in lines) {
      final String line = rawLine.trimRight();
      if (line.trim().isEmpty) {
        children.add(const SizedBox(height: 8));
        continue;
      }

      final _MarkdownLine parsed = _parseLine(line);
      children.add(
        Padding(
          padding: EdgeInsets.only(bottom: parsed.bottomSpacing),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              if (parsed.prefix != null) ...<Widget>[
                Text(parsed.prefix!, style: parsed.style(baseStyle)),
                const SizedBox(width: 8),
              ],
              Expanded(
                child: Text.rich(
                  TextSpan(
                    style: parsed.style(baseStyle),
                    children: _inlineSpans(
                      parsed.text,
                      parsed.style(baseStyle),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      );
    }

    if (children.isEmpty) {
      return const SizedBox.shrink();
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: children,
    );
  }

  _MarkdownLine _parseLine(String line) {
    final RegExp heading = RegExp(r'^(#{1,3})\s+(.+)$');
    final RegExpMatch? headingMatch = heading.firstMatch(line);
    if (headingMatch != null) {
      final int level = headingMatch.group(1)!.length;
      return _MarkdownLine(
        text: headingMatch.group(2)!.trim(),
        kind: _MarkdownLineKind.heading,
        headingLevel: level,
        bottomSpacing: 10,
      );
    }

    final RegExp unordered = RegExp(r'^[-*]\s+(.+)$');
    final RegExpMatch? unorderedMatch = unordered.firstMatch(line);
    if (unorderedMatch != null) {
      return _MarkdownLine(
        text: unorderedMatch.group(1)!.trim(),
        prefix: '•',
        kind: _MarkdownLineKind.body,
      );
    }

    final RegExp ordered = RegExp(r'^(\d+)[.)、]\s+(.+)$');
    final RegExpMatch? orderedMatch = ordered.firstMatch(line);
    if (orderedMatch != null) {
      return _MarkdownLine(
        text: orderedMatch.group(2)!.trim(),
        prefix: '${orderedMatch.group(1)}.',
        kind: _MarkdownLineKind.body,
      );
    }

    return _MarkdownLine(text: line.trim(), kind: _MarkdownLineKind.body);
  }

  List<InlineSpan> _inlineSpans(String value, TextStyle baseStyle) {
    final List<InlineSpan> spans = <InlineSpan>[];
    final RegExp token = RegExp(r'(\*\*[^*]+\*\*|`[^`]+`)');
    int cursor = 0;

    for (final RegExpMatch match in token.allMatches(value)) {
      if (match.start > cursor) {
        spans.add(TextSpan(text: value.substring(cursor, match.start)));
      }

      final String raw = match.group(0)!;
      if (raw.startsWith('**')) {
        spans.add(
          TextSpan(
            text: raw.substring(2, raw.length - 2),
            style: const TextStyle(fontWeight: FontWeight.w700),
          ),
        );
      } else {
        spans.add(
          TextSpan(
            text: raw.substring(1, raw.length - 1),
            style: baseStyle.copyWith(
              fontFamily: 'monospace',
              backgroundColor: const Color(0xFFEFF3F8),
            ),
          ),
        );
      }
      cursor = match.end;
    }

    if (cursor < value.length) {
      spans.add(TextSpan(text: value.substring(cursor)));
    }

    return spans;
  }
}

enum _MarkdownLineKind { body, heading }

class _MarkdownLine {
  const _MarkdownLine({
    required this.text,
    required this.kind,
    this.prefix,
    this.headingLevel = 0,
    this.bottomSpacing = 6,
  });

  final String text;
  final _MarkdownLineKind kind;
  final String? prefix;
  final int headingLevel;
  final double bottomSpacing;

  TextStyle style(TextStyle baseStyle) {
    if (kind != _MarkdownLineKind.heading) {
      return baseStyle.copyWith(height: 1.5);
    }

    final double fontSize = switch (headingLevel) {
      1 => 20,
      2 => 17,
      _ => 15,
    };
    return baseStyle.copyWith(
      fontSize: fontSize,
      height: 1.35,
      fontWeight: FontWeight.w800,
      color: baseStyle.color ?? const Color(0xFF0F172A),
    );
  }
}
