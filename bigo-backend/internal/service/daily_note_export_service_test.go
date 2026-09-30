package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
)

func TestBuildDailyNoteExportsVisualQA(t *testing.T) {
	outputDir := strings.TrimSpace(os.Getenv("BIGO_DAILY_NOTE_QA_DIR"))
	if outputDir == "" {
		t.Skip("set BIGO_DAILY_NOTE_QA_DIR to generate visual QA artifacts")
	}
	note := model.DailyNote{
		ID:       17,
		NoteDate: time.Date(2026, 9, 30, 0, 0, 0, 0, time.Local),
		Title:    "操作系统学习复盘",
		Content: `# 今日结论

分页系统的核心是把连续的虚拟地址映射为离散的物理页框。

## 公式

平均访存时间可写为 $T = (1-p)t + p\sqrt{t^2 + m}$。

## 要点

- 页表负责地址映射
- TLB 用于降低查询开销
- 缺页时由操作系统完成页面调入

| 项目 | 作用 |
| --- | --- |
| 页表 | 保存映射关系 |
| TLB | 缓存热点页表项 |

> 明天复习：比较请求分页与基本分页的差异。
` + "\n```go\nfunc translate(address uint64) uint64 {\n    return address\n}\n```",
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pdf, err := buildDailyNotePDF(context.Background(), note)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "daily-note-export.pdf"), pdf, 0o644); err != nil {
		t.Fatal(err)
	}
	image, err := buildDailyNoteImage(context.Background(), note)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "daily-note-export.png"), image, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildDailyNoteHTMLDocumentKeepsMarkdownAndMath(t *testing.T) {
	note := model.DailyNote{
		ID:       17,
		NoteDate: time.Date(2026, 9, 30, 0, 0, 0, 0, time.Local),
		Title:    "线性代数复盘",
		Content:  "# 二次型\n\n计算 $\\sqrt{x^2+1}$。",
	}
	document, err := buildDailyNoteHTMLDocument(
		note,
		"file:///regular.ttf",
		"file:///bold.ttf",
		"file:///katex.min.css",
		"file:///katex.min.js",
		"file:///paper-renderer.js",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`data-bigo-export-target`,
		`data-markdown-index="0"`,
		`线性代数复盘`,
		`\\sqrt{x^2+1}`,
		`paper-renderer.js`,
	} {
		if !strings.Contains(document, expected) {
			t.Fatalf("expected exported note HTML to contain %q", expected)
		}
	}
}

func TestParseDailyNoteContentHeight(t *testing.T) {
	height, err := parseDailyNoteContentHeight(`<html data-bigo-content-height="2480"></html>`)
	if err != nil {
		t.Fatal(err)
	}
	if height != 2480 {
		t.Fatalf("unexpected height %d", height)
	}
	if _, err := parseDailyNoteContentHeight(`<html></html>`); err == nil {
		t.Fatal("expected missing height marker to fail")
	}
}

func TestDailyNoteExportFilenameIsUniqueAndTraceable(t *testing.T) {
	note := model.DailyNote{
		ID:       17,
		NoteDate: time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
	}
	generatedAt := time.UnixMilli(1790756400123)
	filename := dailyNoteExportFilename(note, "pdf", generatedAt)
	if filename != "daily-note-20260930-1790756400123-N17.pdf" {
		t.Fatalf("unexpected filename %q", filename)
	}
}
