package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bigo-backend-go/internal/model"
)

const (
	// The first Chrome render after a server restart may spend over a minute
	// warming the Linux font cache. Keep enough headroom for that cold start;
	// warm renders normally finish in a few seconds.
	dailyNoteExportRenderTimeout = 90 * time.Second
	dailyNoteImageWidth          = 1200
	dailyNoteImageMaxHeight      = 20000
)

var (
	dailyNoteExportSlots       = make(chan struct{}, 2)
	dailyNoteContentHeightExpr = regexp.MustCompile(`data-bigo-content-height="(\d+)"`)
)

func (s *DailyNoteService) ExportPDF(
	ctx context.Context,
	userID int64,
	noteID int64,
	recipient string,
) ([]byte, string, error) {
	note, err := s.ownedNote(userID, noteID)
	if err != nil {
		return nil, "", err
	}
	recipient = strings.TrimSpace(recipient)
	if !isValidEmail(recipient) {
		return nil, "", errors.New("请输入有效的接收邮箱")
	}

	release, err := acquireDailyNoteExportSlot(ctx)
	if err != nil {
		return nil, "", err
	}
	defer release()

	data, err := buildDailyNotePDF(ctx, *note)
	if err != nil {
		return nil, "", err
	}
	filename := dailyNoteExportFilename(*note, "pdf", time.Now())
	if err := DefaultReminderService.SendAttachment(
		recipient,
		"[Bigo] 每日笔记 - "+note.Title,
		fmt.Sprintf("你的 %s 每日笔记已导出为 PDF，文件见附件。", note.NoteDate.Format("2006-01-02")),
		filename,
		"application/pdf",
		data,
	); err != nil {
		return nil, "", fmt.Errorf("PDF 已生成，但发送邮件失败: %w", err)
	}
	return data, filename, nil
}

func (s *DailyNoteService) ExportImage(
	ctx context.Context,
	userID int64,
	noteID int64,
) ([]byte, string, error) {
	note, err := s.ownedNote(userID, noteID)
	if err != nil {
		return nil, "", err
	}
	release, err := acquireDailyNoteExportSlot(ctx)
	if err != nil {
		return nil, "", err
	}
	defer release()

	data, err := buildDailyNoteImage(ctx, *note)
	if err != nil {
		return nil, "", err
	}
	return data, dailyNoteExportFilename(*note, "png", time.Now()), nil
}

func acquireDailyNoteExportSlot(ctx context.Context) (func(), error) {
	select {
	case dailyNoteExportSlots <- struct{}{}:
		return func() { <-dailyNoteExportSlots }, nil
	case <-ctx.Done():
		return nil, errors.New("导出已取消")
	}
}

func buildDailyNotePDF(ctx context.Context, note model.DailyNote) ([]byte, error) {
	workspace, err := prepareDailyNoteExportWorkspace(note)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(workspace.tempDir)

	pdfPath := filepath.Join(workspace.tempDir, "daily-note.pdf")
	profileDir := filepath.Join(workspace.tempDir, "chrome-pdf-profile")
	renderContext, cancel := context.WithTimeout(ctx, dailyNoteExportRenderTimeout)
	defer cancel()
	args := append(
		dailyNoteChromeArguments(profileDir),
		"--no-pdf-header-footer",
		"--print-to-pdf="+pdfPath,
		paperFileURL(workspace.htmlPath),
	)
	command := exec.CommandContext(renderContext, workspace.chromePath, args...)
	configurePaperChromeProcess(command)
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Run(); err != nil {
		return nil, dailyNoteChromeError(renderContext, "生成 PDF", err, output.String())
	}
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("读取每日笔记 PDF 失败: %w", err)
	}
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return nil, errors.New("每日笔记 PDF 渲染结果无效")
	}
	if paperPDFContainsRenderFailure(data) {
		return nil, errors.New("PDF 中文字体加载失败，请检查服务器字体配置")
	}
	return data, nil
}

func buildDailyNoteImage(ctx context.Context, note model.DailyNote) ([]byte, error) {
	workspace, err := prepareDailyNoteExportWorkspace(note)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(workspace.tempDir)

	height, err := measureDailyNoteHTML(ctx, workspace)
	if err != nil {
		return nil, err
	}
	if height > dailyNoteImageMaxHeight {
		return nil, errors.New("笔记内容过长，无法导出为单张图片，请改用 PDF")
	}
	if height < 600 {
		height = 600
	}

	imagePath := filepath.Join(workspace.tempDir, "daily-note.png")
	profileDir := filepath.Join(workspace.tempDir, "chrome-image-profile")
	renderContext, cancel := context.WithTimeout(ctx, dailyNoteExportRenderTimeout)
	defer cancel()
	args := append(
		dailyNoteChromeArguments(profileDir),
		"--hide-scrollbars",
		"--force-device-scale-factor=1.5",
		fmt.Sprintf("--window-size=%d,%d", dailyNoteImageWidth, height),
		"--screenshot="+imagePath,
		paperFileURL(workspace.htmlPath),
	)
	command := exec.CommandContext(renderContext, workspace.chromePath, args...)
	configurePaperChromeProcess(command)
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Run(); err != nil {
		return nil, dailyNoteChromeError(renderContext, "生成图片", err, output.String())
	}
	data, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("读取每日笔记图片失败: %w", err)
	}
	pngSignature := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	if len(data) < len(pngSignature) || !bytes.Equal(data[:len(pngSignature)], pngSignature) {
		return nil, errors.New("每日笔记图片渲染结果无效")
	}
	return data, nil
}

type dailyNoteExportWorkspace struct {
	tempDir    string
	htmlPath   string
	chromePath string
}

func prepareDailyNoteExportWorkspace(note model.DailyNote) (dailyNoteExportWorkspace, error) {
	chromePath, err := resolvePaperChromePath()
	if err != nil {
		return dailyNoteExportWorkspace{}, err
	}
	fontPath, err := resolveHTMLPDFFontPath()
	if err != nil {
		return dailyNoteExportWorkspace{}, err
	}
	boldFontPath := resolveHTMLPDFBoldFontPath(fontPath)
	tempDir, err := os.MkdirTemp("", "bigo-daily-note-*")
	if err != nil {
		return dailyNoteExportWorkspace{}, fmt.Errorf("创建笔记导出临时目录失败: %w", err)
	}
	fail := func(cause error) (dailyNoteExportWorkspace, error) {
		_ = os.RemoveAll(tempDir)
		return dailyNoteExportWorkspace{}, cause
	}
	assetsDir := filepath.Join(tempDir, "assets")
	if err := writePaperPDFAssets(assetsDir); err != nil {
		return fail(err)
	}
	regularCopy := filepath.Join(assetsDir, "note-regular.ttf")
	boldCopy := filepath.Join(assetsDir, "note-bold.ttf")
	if err := copyPaperFile(fontPath, regularCopy); err != nil {
		return fail(fmt.Errorf("复制笔记字体失败: %w", err))
	}
	if err := copyPaperFile(boldFontPath, boldCopy); err != nil {
		return fail(fmt.Errorf("复制笔记粗体失败: %w", err))
	}
	document, err := buildDailyNoteHTMLDocument(
		note,
		paperFileURL(regularCopy),
		paperFileURL(boldCopy),
		paperFileURL(filepath.Join(assetsDir, "katex.min.css")),
		paperFileURL(filepath.Join(assetsDir, "katex.min.js")),
		paperFileURL(filepath.Join(assetsDir, "paper-renderer.js")),
	)
	if err != nil {
		return fail(err)
	}
	htmlPath := filepath.Join(tempDir, "daily-note.html")
	if err := os.WriteFile(htmlPath, []byte(document), 0o600); err != nil {
		return fail(fmt.Errorf("写入笔记导出页面失败: %w", err))
	}
	return dailyNoteExportWorkspace{tempDir: tempDir, htmlPath: htmlPath, chromePath: chromePath}, nil
}

func measureDailyNoteHTML(ctx context.Context, workspace dailyNoteExportWorkspace) (int, error) {
	profileDir := filepath.Join(workspace.tempDir, "chrome-measure-profile")
	renderContext, cancel := context.WithTimeout(ctx, dailyNoteExportRenderTimeout)
	defer cancel()
	args := append(
		dailyNoteChromeArguments(profileDir),
		fmt.Sprintf("--window-size=%d,%d", dailyNoteImageWidth, 1000),
		"--dump-dom",
		paperFileURL(workspace.htmlPath),
	)
	command := exec.CommandContext(renderContext, workspace.chromePath, args...)
	configurePaperChromeProcess(command)
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Run(); err != nil {
		return 0, dailyNoteChromeError(renderContext, "测量图片", err, output.String())
	}
	return parseDailyNoteContentHeight(output.String())
}

func parseDailyNoteContentHeight(document string) (int, error) {
	match := dailyNoteContentHeightExpr.FindStringSubmatch(document)
	if len(match) != 2 {
		if strings.Contains(document, paperFontLoadErrorMarker) {
			return 0, errors.New("导出图片时中文字体加载失败")
		}
		return 0, errors.New("无法确定笔记图片高度")
	}
	height, err := strconv.Atoi(match[1])
	if err != nil || height <= 0 {
		return 0, errors.New("笔记图片高度无效")
	}
	return height, nil
}

func dailyNoteChromeArguments(profileDir string) []string {
	return []string{
		"--headless",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--disable-background-networking",
		"--disable-breakpad",
		"--disable-component-update",
		"--disable-default-apps",
		"--disable-extensions",
		"--disable-sync",
		"--metrics-recording-only",
		"--no-first-run",
		"--renderer-process-limit=1",
		"--allow-file-access-from-files",
		"--run-all-compositor-stages-before-draw",
		"--virtual-time-budget=5000",
		"--user-data-dir=" + profileDir,
	}
}

func dailyNoteChromeError(ctx context.Context, action string, runErr error, output string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s超时", action)
	}
	message := strings.TrimSpace(output)
	if len(message) > 500 {
		message = message[:500]
	}
	return fmt.Errorf("Chrome %s失败: %w (%s)", action, runErr, message)
}

func buildDailyNoteHTMLDocument(
	note model.DailyNote,
	regularFontURL string,
	boldFontURL string,
	katexCSSURL string,
	katexJSURL string,
	rendererJSURL string,
) (string, error) {
	builder := &paperHTMLBuilder{}
	content := builder.markdown(localizePaperMarkdownImages(note.Content), "note-content")
	payload, err := json.Marshal(map[string]any{"values": builder.markdownValues})
	if err != nil {
		return "", fmt.Errorf("序列化笔记内容失败: %w", err)
	}
	title := strings.TrimSpace(note.Title)
	if title == "" {
		title = "每日笔记"
	}
	return fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>%s</title>
<meta name="bigo-paper-title" content="%s">
<link rel="stylesheet" href="%s">
<style>%s</style>
</head>
<body>
<main class="note-export" data-bigo-export-target>
  <header class="note-header">
    <p class="note-brand">BIGO · 每日笔记</p>
    <h1>%s</h1>
    <time>%s</time>
  </header>
  %s
</main>
<script id="paper-markdown-data" type="application/json">%s</script>
<script src="%s"></script>
<script src="%s"></script>
</body>
</html>`,
		html.EscapeString(paperFontLoadErrorMarker),
		html.EscapeString(title),
		html.EscapeString(katexCSSURL),
		dailyNoteHTMLStyles(regularFontURL, boldFontURL),
		html.EscapeString(title),
		html.EscapeString(note.NoteDate.Format("2006 年 01 月 02 日")),
		content,
		payload,
		html.EscapeString(katexJSURL),
		html.EscapeString(rendererJSURL),
	), nil
}

func dailyNoteHTMLStyles(regularFontURL, boldFontURL string) string {
	return fmt.Sprintf(`
@font-face{font-family:BigoPaper;src:url("%s") format("truetype");font-weight:400;font-style:normal;font-display:block}
@font-face{font-family:BigoPaper;src:url("%s") format("truetype");font-weight:700;font-style:normal;font-display:block}
@page{size:A4;margin:18mm 19mm 20mm}
*{box-sizing:border-box}html,body{margin:0;padding:0;background:#fff;color:#111;font-family:BigoPaper,"Noto Sans SC","Microsoft YaHei",sans-serif;font-size:11pt;line-height:1.75;-webkit-print-color-adjust:exact;print-color-adjust:exact}
.note-export{width:100%%;background:#fff}.note-header{margin:0 0 10mm;padding:0 0 5mm;border-bottom:.35mm solid #111}.note-brand{margin:0 0 5mm;font-size:8.5pt;letter-spacing:.12em;color:#444}.note-header h1{margin:0 0 2.5mm;font-size:22pt;line-height:1.35;font-weight:700}.note-header time{font-size:9pt;color:#555}
.markdown-body{overflow-wrap:anywhere}.markdown-body>:first-child{margin-top:0}.markdown-body>:last-child{margin-bottom:0}.markdown-body p{margin:0 0 3mm;white-space:normal}.markdown-body h1{font-size:18pt}.markdown-body h2{font-size:15pt}.markdown-body h3{font-size:13pt}.markdown-body h4,.markdown-body h5,.markdown-body h6{font-size:11.5pt}.markdown-body h1,.markdown-body h2,.markdown-body h3,.markdown-body h4,.markdown-body h5,.markdown-body h6{line-height:1.45;margin:7mm 0 3mm;break-after:avoid}.markdown-body ul,.markdown-body ol{margin:2mm 0 4mm;padding-left:8mm}.markdown-body li{margin:1mm 0}.markdown-body blockquote{margin:4mm 0;padding:2mm 4mm;border-left:.7mm solid #222;color:#333;background:#f5f5f5}.markdown-body pre{margin:4mm 0;padding:3.5mm;border:.25mm solid #bbb;background:#f7f7f7;white-space:pre-wrap;word-break:break-word;font-family:Consolas,"Courier New",monospace;font-size:9pt;line-height:1.55}.markdown-body code{font-family:Consolas,"Courier New",monospace;font-size:.92em;background:#f2f2f2;padding:.15em .35em;border-radius:.2em}.markdown-body pre code{padding:0;background:transparent}.markdown-body table{width:100%%;border-collapse:collapse;margin:4mm 0;font-size:9.5pt;break-inside:avoid}.markdown-body th,.markdown-body td{border:.25mm solid #777;padding:2mm 2.5mm;text-align:left;vertical-align:top}.markdown-body th{font-weight:700;background:#f4f4f4}.markdown-body img{display:block;max-width:100%%;max-height:160mm;width:auto;height:auto;object-fit:contain;margin:5mm auto}.markdown-body .katex{font-size:1.05em}.markdown-body .katex-display{margin:4mm 0;overflow:visible}.markdown-body hr{border:0;border-top:.3mm solid #777;margin:7mm 0}.markdown-body a{color:#111;text-decoration:underline}
@media screen{html,body{width:1200px;min-height:100%%}.note-export{width:1080px;margin:0 auto;padding:64px 76px 72px}}
@media print{.note-export{width:auto;margin:0;padding:0}.markdown-body pre,.markdown-body blockquote,.markdown-body table,.markdown-body img{break-inside:avoid;page-break-inside:avoid}}
`, html.EscapeString(regularFontURL), html.EscapeString(boldFontURL))
}

func dailyNoteExportFilename(note model.DailyNote, extension string, generatedAt time.Time) string {
	extension = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(extension)), ".")
	if extension != "pdf" && extension != "png" {
		extension = "bin"
	}
	return fmt.Sprintf(
		"daily-note-%s-%d-N%d.%s",
		note.NoteDate.Format("20060102"),
		generatedAt.UnixMilli(),
		note.ID,
		extension,
	)
}
