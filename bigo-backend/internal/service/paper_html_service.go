package service

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"bigo-backend-go/internal/model/dto"
)

//go:embed pdf_assets/* pdf_assets/fonts/*
var paperPDFAssets embed.FS

const (
	paperHTMLRenderTimeout    = 45 * time.Second
	paperChromeVersionTimeout = 3 * time.Second
	paperFontLoadErrorMarker  = "BIGO_PDF_FONT_LOAD_FAILED"
)

type paperHTMLPDFRenderer func(
	bankName string,
	chapterName string,
	questions []dto.BankQuestionVO,
	options paperBuildOptions,
) ([]byte, error)

func buildPaperPDF(bankName string, chapterName string, questions []dto.BankQuestionVO, options paperBuildOptions) ([]byte, error) {
	return buildPaperPDFWithHTMLRenderer(bankName, chapterName, questions, options, buildPaperHTMLPDF)
}

func buildPaperPDFWithHTMLRenderer(
	bankName string,
	chapterName string,
	questions []dto.BankQuestionVO,
	options paperBuildOptions,
	renderHTML paperHTMLPDFRenderer,
) ([]byte, error) {
	data, htmlErr := renderHTML(bankName, chapterName, questions, options)
	if htmlErr == nil {
		return data, nil
	}
	if paperQuestionsRequireHTMLRenderer(questions) {
		return nil, fmt.Errorf("HTML 试卷渲染失败，含 Markdown/LaTeX 的试卷不能降级输出: %w", htmlErr)
	}
	data, fallbackErr := buildPaperGofpdf(bankName, chapterName, questions, options)
	if fallbackErr != nil {
		return nil, fmt.Errorf("HTML 试卷渲染失败: %v；备用渲染失败: %w", htmlErr, fallbackErr)
	}
	return data, nil
}
func paperQuestionsRequireHTMLRenderer(questions []dto.BankQuestionVO) bool {
	for _, question := range questions {
		values := []string{question.Title, question.Answer, question.Analysis}
		for _, option := range question.Options {
			values = append(values, option)
		}
		for _, subQuestion := range question.SubQuestions {
			values = append(values, subQuestion.Title, subQuestion.Answer, subQuestion.Analysis)
		}
		for _, value := range values {
			if strings.ContainsAny(value, "$`|") ||
				strings.Contains(value, `\begin{`) ||
				strings.Contains(value, `\frac`) ||
				strings.Contains(value, "**") ||
				strings.Contains(value, "![") {
				return true
			}
		}
	}
	return false
}

func buildPaperHTMLPDF(bankName string, chapterName string, questions []dto.BankQuestionVO, options paperBuildOptions) ([]byte, error) {
	chromePath, err := resolvePaperChromePath()
	if err != nil {
		return nil, err
	}
	fontPath, err := resolveHTMLPDFFontPath()
	if err != nil {
		return nil, err
	}
	boldFontPath := resolveHTMLPDFBoldFontPath(fontPath)
	questions = localizePaperQuestionImages(questions)

	tempDir, err := os.MkdirTemp("", "bigo-paper-*")
	if err != nil {
		return nil, fmt.Errorf("创建 PDF 临时目录失败: %w", err)
	}
	defer os.RemoveAll(tempDir)

	assetsDir := filepath.Join(tempDir, "assets")
	if err := writePaperPDFAssets(assetsDir); err != nil {
		return nil, err
	}
	regularCopy := filepath.Join(assetsDir, "paper-regular.ttf")
	boldCopy := filepath.Join(assetsDir, "paper-bold.ttf")
	if err := copyPaperFile(fontPath, regularCopy); err != nil {
		return nil, fmt.Errorf("复制 PDF 字体失败: %w", err)
	}
	if err := copyPaperFile(boldFontPath, boldCopy); err != nil {
		return nil, fmt.Errorf("复制 PDF 粗体失败: %w", err)
	}

	document, err := buildPaperHTMLDocument(
		bankName,
		chapterName,
		questions,
		options,
		time.Now(),
		paperFileURL(filepath.Join(assetsDir, "paper-regular.ttf")),
		paperFileURL(filepath.Join(assetsDir, "paper-bold.ttf")),
		paperFileURL(filepath.Join(assetsDir, "katex.min.css")),
		paperFileURL(filepath.Join(assetsDir, "katex.min.js")),
		paperFileURL(filepath.Join(assetsDir, "paper-renderer.js")),
	)
	if err != nil {
		return nil, err
	}
	htmlPath := filepath.Join(tempDir, "paper.html")
	if err := os.WriteFile(htmlPath, []byte(document), 0o600); err != nil {
		return nil, fmt.Errorf("写入 PDF 页面失败: %w", err)
	}
	pdfPath := filepath.Join(tempDir, "paper.pdf")
	profileDir := filepath.Join(tempDir, "chrome-profile")

	ctx, cancel := context.WithTimeout(context.Background(), paperHTMLRenderTimeout)
	defer cancel()
	command := exec.CommandContext(
		ctx,
		chromePath,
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
		"--no-pdf-header-footer",
		"--user-data-dir="+profileDir,
		"--print-to-pdf="+pdfPath,
		paperFileURL(htmlPath),
	)
	configurePaperChromeProcess(command)
	chromeLogPath := filepath.Join(tempDir, "chrome.log")
	chromeLog, err := os.OpenFile(chromeLogPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("创建 Chrome 渲染日志失败: %w", err)
	}
	command.Stdout = chromeLog
	command.Stderr = chromeLog
	runErr := command.Run()
	closeErr := chromeLog.Close()
	if runErr != nil {
		if ctx.Err() != nil {
			return nil, errors.New("HTML 试卷渲染超时")
		}
		output, _ := os.ReadFile(chromeLogPath)
		message := strings.TrimSpace(string(output))
		if len(message) > 500 {
			message = message[:500]
		}
		return nil, fmt.Errorf("Chrome 生成 PDF 失败: %w (%s)", runErr, message)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("关闭 Chrome 渲染日志失败: %w", closeErr)
	}
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("读取 HTML 试卷 PDF 失败: %w", err)
	}
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return nil, errors.New("HTML 试卷渲染结果不是有效 PDF")
	}
	if paperPDFContainsRenderFailure(data) {
		return nil, errors.New("PDF 中文字体加载失败，请检查 BIGO_PDF_FONT/BIGO_PDF_BOLD_FONT 是否为可嵌入的中文 TrueType 字体")
	}
	return data, nil
}

func resolveHTMLPDFFontPath() (string, error) {
	for _, candidate := range pdfFontCandidates() {
		if isHTMLPDFTrueTypeFont(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("未找到兼容 Chrome PDF 的中文字体，请设置 BIGO_PDF_FONT 指向可嵌入的 TrueType TTF 字体")
}

func resolveHTMLPDFBoldFontPath(regularFontPath string) string {
	for _, candidate := range pdfBoldFontCandidates(regularFontPath) {
		if isHTMLPDFTrueTypeFont(candidate) {
			return candidate
		}
	}
	return regularFontPath
}

func isHTMLPDFTrueTypeFont(path string) bool {
	if !isGofpdfTrueTypeFont(path) {
		return false
	}
	// Linux Chrome 153 silently discarded preview/print-only fonts during
	// headless PDF generation. Requiring installable embedding on Linux avoids
	// producing a successful-looking PDF whose Chinese glyphs are all tofu.
	return runtime.GOOS != "linux" || isInstallableTrueTypeFont(path)
}

func paperPDFContainsRenderFailure(data []byte) bool {
	return bytes.Contains(data, []byte(paperFontLoadErrorMarker))
}

func resolvePaperChromePath() (string, error) {
	candidates := []string{}
	if configured := strings.TrimSpace(os.Getenv("BIGO_PDF_CHROME")); configured != "" {
		candidates = append(candidates, configured)
	}
	for _, executable := range []string{"chrome-headless-shell", "google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome", "msedge"} {
		if resolved, err := exec.LookPath(executable); err == nil {
			candidates = append(candidates, resolved)
		}
	}
	candidates = append(candidates,
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	)
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && paperChromeExecutableSupported(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("未找到可用的 Chrome/Chromium，无法启用 Markdown 与 LaTeX PDF 渲染")
}

func paperChromeExecutableSupported(candidate string) bool {
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return false
	}
	name := strings.ToLower(filepath.Base(resolved))
	if !strings.Contains(name, "chrome") && !strings.Contains(name, "chromium") && !strings.Contains(name, "msedge") {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), paperChromeVersionTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, resolved, "--version").CombinedOutput()
	return err == nil && isSupportedPaperChromeVersion(string(output))
}

func isSupportedPaperChromeVersion(version string) bool {
	value := strings.ToLower(strings.TrimSpace(version))
	return strings.Contains(value, "chrome") || strings.Contains(value, "chromium") || strings.Contains(value, "edge")
}

func writePaperPDFAssets(targetDir string) error {
	return fs.WalkDir(paperPDFAssets, "pdf_assets", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel("pdf_assets", path)
		if err != nil || relative == "." {
			return err
		}
		target := filepath.Join(targetDir, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		data, err := paperPDFAssets.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
}

func copyPaperFile(source, target string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o600)
}

func paperFileURL(filename string) string {
	absolute, err := filepath.Abs(filename)
	if err != nil {
		absolute = filename
	}
	path := filepath.ToSlash(absolute)
	if filepath.VolumeName(absolute) != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func localizePaperQuestionImages(questions []dto.BankQuestionVO) []dto.BankQuestionVO {
	localized := make([]dto.BankQuestionVO, len(questions))
	for index, question := range questions {
		localized[index] = question
		localized[index].Title = localizePaperMarkdownImages(question.Title)
		localized[index].Answer = localizePaperMarkdownImages(question.Answer)
		localized[index].Analysis = localizePaperMarkdownImages(question.Analysis)
		localized[index].Options = append([]string(nil), question.Options...)
		for optionIndex := range localized[index].Options {
			localized[index].Options[optionIndex] = localizePaperMarkdownImages(localized[index].Options[optionIndex])
		}
		localized[index].SubQuestions = append([]dto.OpenSubQuestionVO(nil), question.SubQuestions...)
		for subIndex := range localized[index].SubQuestions {
			subQuestion := &localized[index].SubQuestions[subIndex]
			subQuestion.Title = localizePaperMarkdownImages(subQuestion.Title)
			subQuestion.Answer = localizePaperMarkdownImages(subQuestion.Answer)
			subQuestion.Analysis = localizePaperMarkdownImages(subQuestion.Analysis)
		}
	}
	return localized
}

func localizePaperMarkdownImages(value string) string {
	matches := paperMarkdownImagePattern.FindAllStringSubmatchIndex(value, -1)
	if len(matches) == 0 {
		return value
	}
	var builder strings.Builder
	cursor := 0
	for _, match := range matches {
		builder.WriteString(value[cursor:match[4]])
		source := strings.TrimSpace(value[match[4]:match[5]])
		if data, _, _, err := loadPaperImage(source); err == nil {
			builder.WriteString("data:image/png;base64,")
			builder.WriteString(base64.StdEncoding.EncodeToString(data))
		} else {
			builder.WriteString(source)
		}
		builder.WriteString(value[match[5]:match[1]])
		cursor = match[1]
	}
	builder.WriteString(value[cursor:])
	return builder.String()
}

type paperHTMLBuilder struct {
	body           strings.Builder
	markdownValues []string
}

func (builder *paperHTMLBuilder) markdown(value, className string) string {
	index := len(builder.markdownValues)
	builder.markdownValues = append(builder.markdownValues, strings.TrimSpace(value))
	return fmt.Sprintf(
		`<div class="markdown-body %s" data-markdown-index="%d"></div>`,
		html.EscapeString(className),
		index,
	)
}

func buildPaperHTMLDocument(
	bankName string,
	chapterName string,
	questions []dto.BankQuestionVO,
	options paperBuildOptions,
	generatedAt time.Time,
	regularFontURL string,
	boldFontURL string,
	katexCSSURL string,
	katexJSURL string,
	rendererJSURL string,
) (string, error) {
	title := strings.TrimSpace(bankName)
	if title == "" {
		title = "试卷"
	}
	builder := &paperHTMLBuilder{}
	barcodeDataURI, err := buildPaperBarcodeDataURI(options.PaperCode)
	if err != nil {
		return "", err
	}
	qrDataURI, err := buildPaperReviewQRDataURI(options.PaperCode)
	if err != nil {
		return "", err
	}
	builder.writeCover(
		title,
		chapterName,
		len(questions),
		generatedAt,
		options,
		barcodeDataURI,
		qrDataURI,
		buildPaperReviewURL(options.PaperCode),
	)

	questionIndex := 1
	for sectionIndex, section := range buildPaperQuestionSections(questions) {
		builder.writeSection(sectionIndex+1, section, options.QuestionScores)
		for _, question := range section.Questions {
			builder.writeQuestion(questionIndex, question, options)
			questionIndex++
		}
	}

	if options.IncludeAnswerSheet {
		builder.writeAnswers(title, questions, options)
	}

	payload, err := json.Marshal(map[string]any{"values": builder.markdownValues})
	if err != nil {
		return "", fmt.Errorf("序列化 PDF 内容失败: %w", err)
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
<main class="paper">%s</main>
<script id="paper-markdown-data" type="application/json">%s</script>
<script src="%s"></script>
<script src="%s"></script>
</body>
</html>`,
		html.EscapeString(paperFontLoadErrorMarker),
		html.EscapeString(title),
		html.EscapeString(katexCSSURL),
		paperHTMLStyles(regularFontURL, boldFontURL),
		builder.body.String(),
		payload,
		html.EscapeString(katexJSURL),
		html.EscapeString(rendererJSURL),
	), nil
}

func (builder *paperHTMLBuilder) writeCover(
	title string,
	chapterName string,
	questionCount int,
	generatedAt time.Time,
	options paperBuildOptions,
	barcodeDataURI string,
	qrDataURI string,
	reviewURL string,
) {
	meta := make([]string, 0, 4)
	if chapter := strings.TrimSpace(chapterName); chapter != "" {
		meta = append(meta, "范围："+chapter)
	}
	meta = append(meta, fmt.Sprintf("共 %d 题", questionCount))
	if options.HasConfiguredScores {
		meta = append(meta, "满分 "+formatPaperScore(options.TotalScore)+" 分")
	}
	meta = append(meta, "生成日期 "+generatedAt.Format("2006-01-02"))

	builder.body.WriteString(`<header class="paper-header">`)
	if qrDataURI != "" {
		builder.body.WriteString(`<a class="paper-review-entry" href="` + html.EscapeString(reviewURL) + `">`)
		builder.body.WriteString(`<img class="paper-review-qr" src="` + html.EscapeString(qrDataURI) + `" alt="扫码查分或提交 AI 阅卷">`)
		builder.body.WriteString(`<span>扫码阅卷 / 查分</span></a>`)
	}
	builder.body.WriteString(`<h1>` + html.EscapeString(title) + `</h1>`)
	builder.body.WriteString(`<p class="paper-meta">` + html.EscapeString(strings.Join(meta, "　　")) + `</p>`)
	if code := strings.TrimSpace(options.PaperCode); code != "" {
		builder.body.WriteString(`<div class="paper-identity">`)
		if barcodeDataURI != "" {
			builder.body.WriteString(`<img class="paper-barcode" src="` + html.EscapeString(barcodeDataURI) + `" alt="试卷条形码">`)
		}
		builder.body.WriteString(`<p class="paper-code">试卷编号：` + html.EscapeString(code) + `</p>`)
		builder.body.WriteString(`</div>`)
	}
	builder.body.WriteString(`</header>`)
}

func (builder *paperHTMLBuilder) writeSection(index int, section paperQuestionSection, scores map[int64]float64) {
	sectionScore := 0.0
	for _, question := range section.Questions {
		sectionScore += scores[question.ID]
	}
	label := fmt.Sprintf("%s、%s（共 %d 题）", chineseSectionNumber(index), section.Label, len(section.Questions))
	if sectionScore > 0 {
		label = fmt.Sprintf("%s、%s（共 %d 题，共 %s 分）", chineseSectionNumber(index), section.Label, len(section.Questions), formatPaperScore(sectionScore))
	}
	builder.body.WriteString(`<h2 class="question-section-title">` + html.EscapeString(label) + `</h2>`)
}

func (builder *paperHTMLBuilder) writeQuestion(index int, question dto.BankQuestionVO, options paperBuildOptions) {
	defer builder.body.WriteString(`</article>`)
	builder.body.WriteString(`<article class="question">`)
	score := options.QuestionScores[question.ID]
	prefix := fmt.Sprintf("%d.", index)
	if score > 0 {
		prefix = fmt.Sprintf("%d.（%s 分）", index, formatPaperScore(score))
	}
	title := strings.TrimSpace(question.Title)
	_, inline := paperInlineAnswer(question, options.IncludeInlineAnswers)
	if answer, ok := paperInlineAnswer(question, options.IncludeInlineAnswers); ok {
		title += "（" + answer + "）"
	}
	builder.body.WriteString(`<div class="question-heading"><strong class="question-number">` + html.EscapeString(prefix) + `</strong>`)
	builder.body.WriteString(builder.markdown(title, "question-title"))
	builder.body.WriteString(`</div>`)

	cleanOptions := cleanOptionList(question.Options)
	if len(cleanOptions) > 0 {
		className := "options"
		if paperHTMLOptionsUseTwoColumns(cleanOptions) {
			className += " options-two-columns"
		}
		builder.body.WriteString(`<div class="` + className + `">`)
		for optionIndex, option := range cleanOptions {
			builder.body.WriteString(`<div class="option"><b>` + string(rune('A'+optionIndex)) + `.</b>`)
			builder.body.WriteString(builder.markdown(option, "option-content"))
			builder.body.WriteString(`</div>`)
		}
		builder.body.WriteString(`</div>`)
	}

	questionType := normalizeQuestionType(question.Type)
	if questionType == "open" && len(question.SubQuestions) > 0 {
		height := paperOpenSubAnswerHeight(score, len(question.SubQuestions))
		for subIndex, subQuestion := range question.SubQuestions {
			builder.body.WriteString(`<div class="sub-question"><div class="sub-heading"><b>（` + fmt.Sprintf("%d", subIndex+1) + `）</b>`)
			builder.body.WriteString(builder.markdown(subQuestion.Title, "sub-title"))
			builder.body.WriteString(`</div>`)
			if options.IncludeInlineAnswers && strings.TrimSpace(subQuestion.Answer) != "" {
				builder.body.WriteString(`<div class="inline-answer"><b>参考答案：</b>` + builder.markdown(subQuestion.Answer, "answer-content") + `</div>`)
			} else {
				builder.writeAnswerSpace(height)
			}
			builder.body.WriteString(`</div>`)
		}
		return
	}

	if options.IncludeInlineAnswers && !inline && strings.TrimSpace(question.Answer) != "" {
		builder.body.WriteString(`<div class="inline-answer"><b>参考答案：</b>` + builder.markdown(question.Answer, "answer-content") + `</div>`)
	} else if !options.IncludeInlineAnswers {
		switch questionType {
		case "open":
			builder.writeAnswerSpace(paperOpenAnswerHeight(score))
		case "blank":
			builder.writeAnswerSpace(12)
		}
	}
}

func (builder *paperHTMLBuilder) writeAnswerSpace(heightMM float64) {
	builder.body.WriteString(fmt.Sprintf(`<div class="answer-space" style="height:%.0fmm" aria-label="答题留白"></div>`, heightMM))
}

func (builder *paperHTMLBuilder) writeAnswers(title string, questions []dto.BankQuestionVO, options paperBuildOptions) {
	builder.body.WriteString(`<section class="answer-sheet"><header><h1>参考答案与解析</h1><p>` + html.EscapeString(title))
	if code := strings.TrimSpace(options.PaperCode); code != "" {
		builder.body.WriteString(`　　试卷编号：` + html.EscapeString(code))
	}
	builder.body.WriteString(`</p></header>`)
	answerIndex := 1
	for sectionIndex, section := range buildPaperQuestionSections(questions) {
		builder.body.WriteString(`<h2>` + html.EscapeString(chineseSectionNumber(sectionIndex+1)+"、"+section.Label) + `</h2>`)
		for _, question := range section.Questions {
			builder.body.WriteString(`<article class="answer-item"><div class="answer-row"><b>` + fmt.Sprintf("%d. 答案：", answerIndex) + `</b>`)
			builder.body.WriteString(builder.markdown(firstNonEmpty(question.Answer, "-"), "answer-content"))
			builder.body.WriteString(`</div>`)
			if strings.TrimSpace(question.Analysis) != "" {
				builder.body.WriteString(`<div class="answer-row"><b>解析：</b>` + builder.markdown(question.Analysis, "analysis-content") + `</div>`)
			}
			for subIndex, subQuestion := range question.SubQuestions {
				builder.body.WriteString(`<div class="answer-row sub-answer"><b>小问 ` + fmt.Sprintf("%d", subIndex+1) + ` 答案：</b>`)
				builder.body.WriteString(builder.markdown(firstNonEmpty(subQuestion.Answer, "-"), "answer-content"))
				builder.body.WriteString(`</div>`)
				if strings.TrimSpace(subQuestion.Analysis) != "" {
					builder.body.WriteString(`<div class="answer-row sub-answer"><b>解析：</b>` + builder.markdown(subQuestion.Analysis, "analysis-content") + `</div>`)
				}
			}
			builder.body.WriteString(`</article>`)
			answerIndex++
		}
	}
	builder.body.WriteString(`</section>`)
}

func paperHTMLOptionsUseTwoColumns(options []string) bool {
	if len(options) < 2 {
		return false
	}
	for _, option := range options {
		plain := stripPaperText(option)
		if len([]rune(plain)) > 28 || strings.Contains(option, "\n") || paperMarkdownImagePattern.MatchString(option) {
			return false
		}
	}
	return true
}

func paperHTMLStyles(regularFontURL, boldFontURL string) string {
	return fmt.Sprintf(`
@font-face{font-family:BigoPaper;src:url("%s") format("truetype");font-weight:400;font-style:normal;font-display:block}
@font-face{font-family:BigoPaper;src:url("%s") format("truetype");font-weight:700;font-style:normal;font-display:block}
@page{size:A4;margin:17mm 18mm 18mm}@page{@bottom-center{content:"第 " counter(page) " 页";font-family:BigoPaper;font-size:8pt;color:#333}}
*{box-sizing:border-box}html,body{margin:0;padding:0;background:#fff;color:#000;font-family:BigoPaper,"Noto Sans SC","Alibaba PuHuiTi","Microsoft YaHei",sans-serif;font-size:10.5pt;line-height:1.65;-webkit-print-color-adjust:exact;print-color-adjust:exact}
.paper{width:100%%}.paper-header{position:relative;padding:19mm 0 5mm;text-align:center;margin:0 0 9mm;border-bottom:.35mm solid #000}.paper-header h1,.answer-sheet h1{font-size:18pt;line-height:1.35;margin:0 0 3mm;font-weight:700}.paper-meta,.answer-sheet header p{font-size:9pt;margin:1mm 0}.paper-review-entry{position:absolute;top:0;left:0;display:block;width:18mm;color:#000;text-align:center;text-decoration:none}.paper-review-qr{display:block;width:16mm;height:16mm;margin:0 auto;image-rendering:auto}.paper-review-entry span{display:block;margin-top:.3mm;font-size:5.8pt;line-height:1.15;white-space:nowrap}.paper-identity{position:absolute;top:0;right:0;width:50mm;margin:0}.paper-barcode{display:block;width:50mm;height:9mm;object-fit:fill}.paper-code{font-size:6.5pt;line-height:1.15;letter-spacing:.08mm;margin:.4mm 0 0;white-space:nowrap}
.question-section-title,.answer-sheet>h2{font-size:12pt;margin:7mm 0 4mm;padding:0 0 1.5mm;border-bottom:.3mm solid #000;break-after:avoid;page-break-after:avoid}.question{margin:0 0 5mm;break-inside:avoid;page-break-inside:avoid}.question-heading,.sub-heading,.option,.inline-answer,.answer-row{display:flex;align-items:flex-start;gap:2mm}.question-number{flex:none;line-height:1.65}.question-title,.sub-title,.option-content,.answer-content,.analysis-content{min-width:0;flex:1}.options{margin:2mm 0 1mm 8mm;display:grid;grid-template-columns:1fr;column-gap:10mm;row-gap:1mm}.options-two-columns{grid-template-columns:1fr 1fr}.option b{flex:none}.sub-question{margin:2mm 0 0 8mm;break-inside:avoid;page-break-inside:avoid}.inline-answer{margin:2mm 0 0 8mm;font-size:9.5pt}.answer-space{width:100%%;border:0;background:transparent}.answer-sheet{break-before:page;page-break-before:always}.answer-sheet header{text-align:center;border-bottom:.35mm solid #000;padding-bottom:3mm;margin-bottom:6mm}.answer-item{padding:0 0 3mm;margin:0 0 3mm;border-bottom:.2mm solid #888;break-inside:avoid;page-break-inside:avoid}.answer-row{margin:1mm 0}.sub-answer{margin-left:7mm}
.markdown-body{overflow-wrap:anywhere}.markdown-body>:first-child{margin-top:0}.markdown-body>:last-child{margin-bottom:0}.markdown-body p{margin:0 0 1.5mm;white-space:normal}.markdown-body h1,.markdown-body h2,.markdown-body h3,.markdown-body h4,.markdown-body h5,.markdown-body h6{font-size:inherit;line-height:1.5;margin:2mm 0 1mm}.markdown-body ul,.markdown-body ol{margin:1mm 0;padding-left:7mm}.markdown-body blockquote{margin:2mm 0;padding-left:4mm;border-left:.5mm solid #000}.markdown-body pre{margin:2mm 0;padding:2.5mm;border:.25mm solid #666;white-space:pre-wrap;font-family:monospace;font-size:8.8pt}.markdown-body code{font-family:monospace;font-size:.92em}.markdown-body table{width:100%%;border-collapse:collapse;margin:2mm 0;font-size:9pt}.markdown-body th,.markdown-body td{border:.25mm solid #000;padding:1.5mm 2mm;text-align:left;vertical-align:top}.markdown-body img{display:block;max-width:100%%;max-height:105mm;width:auto;height:auto;object-fit:contain;margin:3mm auto}.markdown-body .katex{font-size:1.04em}.markdown-body .katex-display{margin:2.5mm 0;overflow:visible}.markdown-body hr{border:0;border-top:.25mm solid #000;margin:3mm 0}
`, html.EscapeString(regularFontURL), html.EscapeString(boldFontURL))
}
