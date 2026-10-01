package service

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPaperRendererContainsNestedListSupport(t *testing.T) {
	data, err := paperPDFAssets.ReadFile("pdf_assets/paper-renderer.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, expected := range []string{
		"function parseListItem(line)",
		"function renderListItems(items)",
		"function renderListLevel(items, startIndex, indent)",
		"items[startIndex].start !== 1",
		"Boolean(parseListItem(lines[index]))",
	} {
		if !strings.Contains(script, expected) {
			t.Fatalf("expected paper renderer to contain %q", expected)
		}
	}
}

func TestPaperRendererRendersNestedAndMixedMarkdownLists(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is unavailable; nested-list renderer source checks still ran")
	}

	data, err := paperPDFAssets.ReadFile("pdf_assets/paper-renderer.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	bootstrapIndex := strings.LastIndex(script, "  loadRequiredPaperFonts()")
	if bootstrapIndex < 0 || !strings.HasSuffix(strings.TrimSpace(script), "})()") {
		t.Fatal("paper renderer bootstrap was not found")
	}
	script = script[:bootstrapIndex] + "  globalThis.__bigoRenderMarkdown = renderMarkdown\n})()\n"

	inputs := []string{
		"- 一级\n  - 二级\n    1. 三级\n  - 二级之二\n- 一级之二",
		"3. 第三项\n   - 无序子项\n     5) 第五级\n   - 另一子项\n4. 第四项",
		"1. 有序顶层\n   - 无序子项\n2. 第二项\n- 新的无序顶层",
	}
	encodedInputs, err := json.Marshal(inputs)
	if err != nil {
		t.Fatal(err)
	}
	script += "process.stdout.write(JSON.stringify(" + string(encodedInputs) + ".map(globalThis.__bigoRenderMarkdown)))\n"

	scriptPath := filepath.Join(t.TempDir(), "paper-renderer-list-test.js")
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(nodePath, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("execute paper renderer list regression: %v\n%s", err, output)
	}

	var actual []string
	if err := json.Unmarshal(output, &actual); err != nil {
		t.Fatalf("decode renderer output: %v\n%s", err, output)
	}
	expected := []string{
		"<ul><li>一级<ul><li>二级<ol><li>三级</li></ol></li><li>二级之二</li></ul></li><li>一级之二</li></ul>",
		"<ol start=\"3\"><li>第三项<ul><li>无序子项<ol start=\"5\"><li>第五级</li></ol></li><li>另一子项</li></ul></li><li>第四项</li></ol>",
		"<ol><li>有序顶层<ul><li>无序子项</li></ul></li><li>第二项</li></ol><ul><li>新的无序顶层</li></ul>",
	}
	if len(actual) != len(expected) {
		t.Fatalf("expected %d render results, got %d", len(expected), len(actual))
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("case %d: expected %q, got %q", index, expected[index], actual[index])
		}
	}
}
