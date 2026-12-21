package service

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var objectiveAnswerPrefix = regexp.MustCompile(`(?i)^(?:正确答案|参考答案|答案|选项|选择|选|answer|ans)\s*[:：=]?\s*`)
var objectiveOptionLabel = regexp.MustCompile(`(?s)^([A-H])(?:[.．,，、:：)）\]】]|\s+)(.+)$`)
var objectiveSeparatedOptionLabels = regexp.MustCompile(`[;；\n,，]\s*[(（\[【]?([A-H])(?:[.．、:：)）\]】]|\s+)`)

// Only explicit option labels are compared. Option text is not part of the
// label, and arbitrary prose must never be scanned for letters A-H.
func objectiveAnswerKey(value, questionType string) string {
	value = strings.TrimSpace(stripPaperText(value))
	value = strings.Map(func(r rune) rune {
		if r >= 'Ａ' && r <= 'Ｚ' || r >= 'ａ' && r <= 'ｚ' {
			return r - 0xfee0
		}
		if r == '　' {
			return ' '
		}
		return r
	}, value)
	value = strings.TrimSpace(objectiveAnswerPrefix.ReplaceAllString(value, ""))
	value = strings.Trim(value, "*`_ \t\r\n")
	if normalizeQuestionType(questionType) == "judge" {
		switch strings.ToLower(strings.Trim(value, "()（）[]【】。.")) {
		// The practice client submits the original A/B option label for
		// true/false questions, including imported English T/F questions.
		case "a", "正确", "对", "是", "true", "t", "√", "✓", "1":
			return "true"
		case "b", "错误", "错", "否", "false", "f", "×", "✗", "0":
			return "false"
		}
	}
	value = strings.ToUpper(value)
	labels := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune(",，、;；/|+&和及()（）[]【】", r) {
			return -1
		}
		return r
	}, value)
	valid := labels != ""
	for _, r := range labels {
		if r < 'A' || r > 'H' {
			valid = false
		}
	}
	if !valid {
		// D. 4, D、4 and (D) 4 all identify option D, not a new
		// answer consisting of both the letter and the option's content.
		option := strings.TrimLeft(value, "(（[【 ")
		match := objectiveOptionLabel.FindStringSubmatch(option)
		if match == nil {
			return ""
		}
		labels = match[1]
		// A reference can contain several explicitly labelled options, e.g.
		// "A. first; C. third". Never silently collapse these to the first
		// option, including when an invalid multi-answer is given to a single.
		for _, additional := range objectiveSeparatedOptionLabels.FindAllStringSubmatch(option, -1) {
			labels += additional[1]
		}
	}
	seen := map[rune]bool{}
	for _, label := range labels {
		seen[label] = true
	}
	if normalizeQuestionType(questionType) == "single" && len(seen) != 1 {
		return ""
	}
	ordered := make([]string, 0, len(seen))
	for label := range seen {
		ordered = append(ordered, string(label))
	}
	sort.Strings(ordered)
	return strings.Join(ordered, ",")
}

func objectivePaperAnswerMatches(recognized, reference, questionType string) bool {
	answer := objectiveAnswerKey(recognized, questionType)
	return answer != "" && answer == objectiveAnswerKey(reference, questionType)
}
