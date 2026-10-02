package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTruncateYoudaoInputUsesUnicodeCharacters(t *testing.T) {
	short := "计算机"
	if got := truncateYoudaoInput(short); got != short {
		t.Fatalf("short input changed: %q", got)
	}
	long := "一二三四五六七八九十ABCDEFGHIJK一二三四五六七八九十"
	want := "一二三四五六七八九十31一二三四五六七八九十"
	if got := truncateYoudaoInput(long); got != want {
		t.Fatalf("unexpected signed input: got %q want %q", got, want)
	}
}

func TestTranslateYoudaoBuildsSignedRequestAndParsesDictionary(t *testing.T) {
	const (
		appKey = "test-app"
		secret = "test-secret"
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if got := r.Form.Get("from"); got != "en" {
			t.Fatalf("unexpected source language %q", got)
		}
		if got := r.Form.Get("to"); got != "zh-CHS" {
			t.Fatalf("unexpected target language %q", got)
		}
		wantSign := youdaoSign(appKey, secret, r.Form.Get("q"), r.Form.Get("salt"), r.Form.Get("curtime"))
		if got := r.Form.Get("sign"); got != wantSign {
			t.Fatalf("invalid sign: got %q want %q", got, wantSign)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errorCode":   "0",
			"query":       "study",
			"translation": []string{"学习"},
			"l":           "en2zh-CHS",
			"basic": map[string]any{
				"us-phonetic": "ˈstʌdi",
				"uk-phonetic": "ˈstʌdi",
				"explains":    []string{"n. 学习；研究", "v. 学习；研究"},
			},
		})
	}))
	defer server.Close()

	service := NewTranslationService()
	service.endpoint = server.URL
	result, err := service.translateYoudao(context.Background(), appKey, secret, "study", "en", "zh-CHS")
	if err != nil {
		t.Fatalf("translate: %v", err)
	}
	if len(result.Translations) != 1 || result.Translations[0] != "学习" {
		t.Fatalf("unexpected translation: %#v", result.Translations)
	}
	if result.SourceLanguage != "en" || result.USPhonetic == "" || len(result.Explains) != 2 {
		t.Fatalf("dictionary details missing: %#v", result)
	}
}

func TestTranslateYoudaoReturnsArraysForPlainTextTranslation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errorCode":"0","translation":["这是一个句子"],"l":"en2zh-CHS"}`))
	}))
	defer server.Close()

	service := NewTranslationService()
	service.endpoint = server.URL
	result, err := service.translateYoudao(
		context.Background(),
		"test-app",
		"test-secret",
		"This is a sentence.",
		"en",
		"zh-CHS",
	)
	if err != nil {
		t.Fatalf("translate plain text: %v", err)
	}
	if result.Translations == nil || result.Explains == nil {
		t.Fatalf("translation collections must be JSON arrays: %#v", result)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if string(encoded) == "" || containsJSONNullCollection(string(encoded)) {
		t.Fatalf("translation response contains a null collection: %s", encoded)
	}
}

func containsJSONNullCollection(value string) bool {
	return strings.Contains(value, `"translations":null`) || strings.Contains(value, `"explains":null`)
}

func TestNormalizeTranslationTarget(t *testing.T) {
	tests := []struct {
		text   string
		target string
		want   string
	}{
		{text: "hello", target: "auto", want: "zh-CHS"},
		{text: "学习", target: "", want: "en"},
		{text: "bonjour", target: "en", want: "en"},
	}
	for _, test := range tests {
		got, err := normalizeTranslationTarget(test.text, test.target)
		if err != nil || got != test.want {
			t.Fatalf("normalize %q/%q: got %q err=%v", test.text, test.target, got, err)
		}
	}
}

func TestInferAutomaticTranslationSource(t *testing.T) {
	if got := inferAutomaticTranslationSource("contain"); got != "en" {
		t.Fatalf("english source: got %q", got)
	}
	if got := inferAutomaticTranslationSource("学习"); got != "zh-CHS" {
		t.Fatalf("chinese source: got %q", got)
	}
}

func TestLookupYoudaoDictionaryReturnsMultipleMeanings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if got := r.Form.Get("langType"); got != "en" {
			t.Fatalf("unexpected source language %q", got)
		}
		if got := r.Form.Get("dicts"); got != "ec" {
			t.Fatalf("unexpected dictionary %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"errorCode":"0",
			"result":[{"ec":{"basic":{
				"ukPhonetic":"kənˈstreɪn",
				"usPhonetic":"kənˈstreɪn",
				"explains":["v. 限制，约束；强迫，迫使", "vt. 抑制；管束"]
			}}}]
		}`))
	}))
	defer server.Close()

	service := NewTranslationService()
	service.dictionaryEndpoint = server.URL
	details, err := service.lookupYoudaoDictionary(
		context.Background(),
		"test-app",
		"test-secret",
		"constrain",
		"en",
		"zh-CHS",
	)
	if err != nil {
		t.Fatalf("lookup dictionary: %v", err)
	}
	if details.UKPhonetic == "" || details.USPhonetic == "" {
		t.Fatalf("phonetics missing: %#v", details)
	}
	if len(details.Explains) != 2 {
		t.Fatalf("multiple meanings missing: %#v", details.Explains)
	}
}

func TestLookupYoudaoSuggestionUsesOnlyExactEntry(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("q"); got != "constrain" {
			t.Fatalf("unexpected query %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data":{"entries":[
				{"entry":"constraint","explain":"n. 限制，束缚"},
				{"entry":"constrain","explain":"v. 限制，约束；强迫，迫使；vt. 抑制；管束"}
			]}
		}`))
	}))
	defer server.Close()

	service := NewTranslationService()
	service.suggestionEndpoint = server.URL
	details, err := service.lookupYoudaoSuggestion(context.Background(), "constrain")
	if err != nil {
		t.Fatalf("lookup suggestion: %v", err)
	}
	if len(details.Explains) != 2 {
		t.Fatalf("expected meanings grouped by part of speech, got %#v", details.Explains)
	}
	if details.Explains[0] != "v. 限制，约束；强迫，迫使" || details.Explains[1] != "vt. 抑制；管束" {
		t.Fatalf("unexpected explanations: %#v", details.Explains)
	}
}
