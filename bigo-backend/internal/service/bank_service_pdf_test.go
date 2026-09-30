package service

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"flag"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model/dto"
	"github.com/jung-kurt/gofpdf"
)

var paperQAOutputPath = flag.String("bigo-pdf-qa-output", "", "optional PDF path for visual QA")

func TestBuildPaperPDFDoesNotRetryHTMLTimeout(t *testing.T) {
	calls := 0
	renderer := func(
		bankName string,
		chapterName string,
		questions []dto.BankQuestionVO,
		options paperBuildOptions,
	) ([]byte, error) {
		calls++
		return nil, errors.New("HTML 试卷渲染超时")
	}

	_, err := buildPaperPDFWithHTMLRenderer(
		"定期复盘错题复习卷",
		"",
		[]dto.BankQuestionVO{{ID: 1, Type: "open", Title: "求 $x+y$"}},
		paperBuildOptions{},
		renderer,
	)
	if err == nil {
		t.Fatal("expected HTML render timeout")
	}
	if calls != 1 {
		t.Fatalf("expected timeout not to be retried, calls=%d", calls)
	}
}

func TestBuildPaperHTMLDocumentHydratesMarkdownLatexAndKeepsBlankAnswerSpace(t *testing.T) {
	t.Setenv("BIGO_WEB_PUBLIC_URL", "")
	document, err := buildPaperHTMLDocument(
		"数据结构复习卷",
		"树与图",
		[]dto.BankQuestionVO{{
			ID:       1,
			Type:     "open",
			Title:    "## 算法题\n请分析复杂度 $O(n\\log n)$，并求解：\\begin{cases}x+y=2 \\\\ x-y=0\\end{cases}",
			Answer:   "**答案：** $x=1,y=1$",
			Analysis: "| 步骤 | 说明 |\n| --- | --- |\n| 1 | 化简 |",
		}},
		paperBuildOptions{IncludeAnswerSheet: true, PaperCode: "BG0123456789ABCDEF"},
		time.Date(2026, 9, 14, 8, 0, 0, 0, time.Local),
		"file:///paper-regular.ttf",
		"file:///paper-bold.ttf",
		"file:///katex.min.css",
		"file:///katex.min.js",
		"file:///paper-renderer.js",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`data-markdown-index="0"`,
		`id="paper-markdown-data"`,
		`O(n\\log n)`,
		`\\begin{cases}`,
		`height:56mm`,
		`参考答案与解析`,
		`file:///katex.min.js`,
		`class="paper-barcode"`,
		`class="paper-review-qr"`,
		`扫码阅卷 / 查分`,
		`https://bigo.codeflux.top/#/user-papers/code/BG0123456789ABCDEF`,
		`data:image/png;base64,`,
		`试卷编号：BG0123456789ABCDEF`,
		`.paper-header{position:relative;padding:19mm 0 5mm`,
		`.paper-review-entry{position:absolute;top:0;left:0`,
		`.paper-review-qr{display:block;width:16mm;height:16mm`,
		`.paper-identity{position:absolute;top:0;right:0;width:50mm`,
		`.paper-barcode{display:block;width:50mm;height:9mm`,
		`font-display:block`,
		`"Noto Sans SC","Alibaba PuHuiTi","Microsoft YaHei"`,
		`<title>BIGO_PDF_FONT_LOAD_FAILED</title>`,
		`<meta name="bigo-paper-title" content="数据结构复习卷">`,
	} {
		if !strings.Contains(document, expected) {
			t.Fatalf("expected HTML paper to contain %q", expected)
		}
	}
	if strings.Contains(document, "答题留白</div>") {
		t.Fatal("answer area should be visually blank")
	}
	if strings.Contains(document, "candidate-fields") || strings.Contains(document, "姓名：") || strings.Contains(document, "得分：") {
		t.Fatal("paper cover should not contain offline candidate fields")
	}
}

func TestPaperRendererRejectsMissingChineseWebFont(t *testing.T) {
	data, err := paperPDFAssets.ReadFile("pdf_assets/paper-renderer.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, expected := range []string{
		`document.fonts.load('400 16px BigoPaper', sample)`,
		`document.fonts.load('700 16px BigoPaper', sample)`,
		`hasDistinctChineseGlyphs(400)`,
		`hasDistinctChineseGlyphs(700)`,
		`for (const glyph of ['永', '题', '复', '习'])`,
		`document.title = title`,
		`.then(() => document.fonts.ready)`,
		paperFontLoadErrorMarker,
		`.catch(markRenderFailure)`,
		`escapeHTML(protectedMath.source).replace(/\n/g, '<br>')`,
	} {
		if !strings.Contains(script, expected) {
			t.Fatalf("expected paper renderer to contain %q", expected)
		}
	}
	if strings.Contains(script, `renderInline(paragraph.join('\n')).replace(/\n/g, '<br>')`) {
		t.Fatal("paper renderer must not replace line breaks after restoring KaTeX SVG markup")
	}
}

func TestPaperPDFContainsRenderFailureMarker(t *testing.T) {
	if !paperPDFContainsRenderFailure([]byte("%PDF-1.7\n" + paperFontLoadErrorMarker)) {
		t.Fatal("expected font load failure marker to reject the PDF")
	}
}

func TestBuildPaperReviewQRUsesConfigurableScanURL(t *testing.T) {
	t.Setenv("BIGO_WEB_PUBLIC_URL", "https://study.example.com/")
	const paperCode = "bg0123456789abcdef"
	if got, want := buildPaperReviewURL(paperCode), "https://study.example.com/#/user-papers/code/BG0123456789ABCDEF"; got != want {
		t.Fatalf("unexpected review URL: got %q want %q", got, want)
	}
	data, err := buildPaperReviewQRPNG(paperCode)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != paperQRPixelSize || decoded.Bounds().Dy() != paperQRPixelSize {
		t.Fatalf("unexpected QR dimensions: %v", decoded.Bounds())
	}
	if color.GrayModel.Convert(decoded.At(0, 0)).(color.Gray).Y != 255 {
		t.Fatal("expected a white QR quiet zone")
	}
	darkPixelFound := false
	for y := paperQRQuietZone; y < paperQRPixelSize-paperQRQuietZone && !darkPixelFound; y++ {
		for x := paperQRQuietZone; x < paperQRPixelSize-paperQRQuietZone; x++ {
			if color.GrayModel.Convert(decoded.At(x, y)).(color.Gray).Y < 128 {
				darkPixelFound = true
				break
			}
		}
	}
	if !darkPixelFound {
		t.Fatal("expected dark QR modules")
	}
}

func TestBuildPaperBarcodePNGUsesPrintableCode128Image(t *testing.T) {
	data, err := buildPaperBarcodePNG("bg0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != paperBarcodePixelWidth || decoded.Bounds().Dy() != paperBarcodePixelHeight {
		t.Fatalf("unexpected barcode dimensions: %v", decoded.Bounds())
	}
	leftDark, rightDark := false, false
	for x := 0; x < decoded.Bounds().Dx()/2; x++ {
		if color.GrayModel.Convert(decoded.At(x, decoded.Bounds().Dy()/2)).(color.Gray).Y < 128 {
			leftDark = true
			break
		}
	}
	for x := decoded.Bounds().Dx() / 2; x < decoded.Bounds().Dx(); x++ {
		if color.GrayModel.Convert(decoded.At(x, decoded.Bounds().Dy()/2)).(color.Gray).Y < 128 {
			rightDark = true
			break
		}
	}
	if !leftDark || !rightDark {
		t.Fatal("expected barcode bars across the generated image")
	}
}

func TestBuildPaperHTMLPDFRendersNestedDelimitedCases(t *testing.T) {
	if _, err := resolvePaperChromePath(); err != nil {
		t.Skip(err)
	}
	data, err := buildPaperHTMLPDF(
		"定期复盘错题复习卷",
		"",
		[]dto.BankQuestionVO{{
			ID:      48,
			Type:    "open",
			Title:   `(2) 求方程 $\begin{cases}2yy''=y'^2+y^2, \\ y(0)=1,y'(0)=-1\end{cases}$ 的特解，并计算 $\sqrt{x^2+1}$。`,
			Options: []string{},
		}},
		paperBuildOptions{PaperCode: "BGTESTNESTEDMATH"},
	)
	if err != nil {
		t.Fatal(err)
	}
	outputPath := strings.TrimSpace(os.Getenv("BIGO_PDF_QA_OUTPUT"))
	if outputPath == "" {
		outputPath = strings.TrimSpace(*paperQAOutputPath)
	}
	if outputPath != "" {
		if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(outputPath, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	text, err := extractPDFText(data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "BIGOMATH") || strings.Contains(text, `\begin{cases}`) {
		t.Fatalf("expected rendered math without placeholders or raw LaTeX, got %q", text)
	}
}

func TestPaperExportFilenameIncludesTimestampAndPaperCode(t *testing.T) {
	generatedAt := time.Date(2026, 9, 14, 20, 47, 1, 0, time.Local)
	if actual := paperExportFilename("wrong-book-review", "BG5E2EB2B4C611017B", generatedAt); actual != "wrong-book-review-20260914-204701-BG5E2EB2B4C611017B.pdf" {
		t.Fatalf("unexpected unique paper filename: %q", actual)
	}
}

func TestPaperHTMLOptionsUseTwoColumnsOnlyForShortText(t *testing.T) {
	if !paperHTMLOptionsUseTwoColumns([]string{"$O(n)$", "$O(n^2)$"}) {
		t.Fatal("expected short Markdown/LaTeX options to use two columns")
	}
	if paperHTMLOptionsUseTwoColumns([]string{"![图](https://example.com/a.png)", "普通选项"}) {
		t.Fatal("expected image options to use one column")
	}
}

func TestCleanOptionListRemovesParenthesizedLabels(t *testing.T) {
	actual := cleanOptionList([]string{"(A) $f(x)$", "（B） 中文选项", "C. 普通选项", "D、另一项"})
	expected := []string{"$f(x)$", "中文选项", "普通选项", "另一项"}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected option labels to be normalized, got %#v", actual)
	}
}

func TestPaperChromeVersionRecognizesOnlySupportedBrowsers(t *testing.T) {
	for _, version := range []string{"Google Chrome 140.0.0", "Chromium 140.0.0", "Microsoft Edge 140.0.0"} {
		if !isSupportedPaperChromeVersion(version) {
			t.Fatalf("expected supported browser version %q", version)
		}
	}
	if isSupportedPaperChromeVersion("true (GNU coreutils) 9.4") {
		t.Fatal("a /bin/true shim must not be accepted as Chrome")
	}
}

func TestPaperAnswerAreaReservesBlankSpaceWithoutGuideLines(t *testing.T) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetCompression(false)
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddPage()
	startY := pdf.GetY()

	writePaperAnswerArea(pdf, 56)

	if pdf.GetY() < startY+56 {
		t.Fatalf("expected blank answer space to retain its height, start %.2f end %.2f", startY, pdf.GetY())
	}
	var output bytes.Buffer
	if err := pdf.Output(&output); err != nil {
		t.Fatal(err)
	}
	lineCommand := regexp.MustCompile(`(?m)\d+(?:\.\d+)? \d+(?:\.\d+)? m \d+(?:\.\d+)? \d+(?:\.\d+)? l S`)
	if lineCommand.Match(output.Bytes()) {
		t.Fatal("expected the printable answer area to remain blank without guide lines")
	}
}

func TestBuildPaperPDFConverts16BitPNG(t *testing.T) {
	gray := image.NewGray16(image.Rect(0, 0, 2, 2))
	gray.SetGray16(0, 0, color.Gray16{Y: 0xffff})
	gray.SetGray16(1, 0, color.Gray16{Y: 0x8000})

	rgba := image.NewNRGBA64(image.Rect(0, 0, 2, 2))
	rgba.SetNRGBA64(0, 0, color.NRGBA64{R: 0xffff, G: 0x8000, B: 0x4000, A: 0xffff})
	rgba.SetNRGBA64(1, 0, color.NRGBA64{R: 0x2000, G: 0xffff, B: 0x6000, A: 0x8000})

	for _, fixture := range []struct {
		name  string
		image image.Image
	}{
		{name: "gray16", image: gray},
		{name: "nrgba64", image: rgba},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			var imageData bytes.Buffer
			if err := png.Encode(&imageData, fixture.image); err != nil {
				t.Fatalf("encode 16-bit PNG fixture: %v", err)
			}
			normalized, _, _, err := normalizePaperImage(imageData.Bytes())
			if err != nil {
				t.Fatalf("normalize 16-bit PNG fixture: %v", err)
			}
			if bitDepth := normalized[24]; bitDepth != 8 {
				t.Fatalf("expected normalized PNG bit depth 8, got %d", bitDepth)
			}
			dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(imageData.Bytes())

			data, err := buildPaperPDF("16 位题图", "测试章节", []dto.BankQuestionVO{{
				ID:    1,
				Type:  "open",
				Title: "请观察题图。\n\n![16 位 PNG](" + dataURI + ")",
			}}, paperBuildOptions{})
			if err != nil {
				t.Fatalf("expected 16-bit PNG to be converted for PDF export: %v", err)
			}
			if !bytes.Contains(data, []byte("/Subtype /Image")) {
				t.Fatal("expected converted PNG to be embedded in exported PDF")
			}
		})
	}
}

func TestNormalizePaperImageAppliesJPEGEXIFOrientation(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	source.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, source, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	data := jpegWithEXIFOrientation(encoded.Bytes(), 6)

	_, width, height, err := normalizePaperImage(data)
	if err != nil {
		t.Fatal(err)
	}
	if width != 20 || height != 40 {
		t.Fatalf("expected EXIF-oriented dimensions 20x40, got %dx%d", width, height)
	}
}

func TestNormalizePaperImageRotatesExtremelyTallQuestionCrop(t *testing.T) {
	source := image.NewGray(image.Rect(0, 0, 40, 240))
	for index := range source.Pix {
		source.Pix[index] = 255
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}

	_, width, height, err := normalizePaperImage(encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if width != 240 || height != 40 {
		t.Fatalf("expected suspicious sideways crop to rotate to 240x40, got %dx%d", width, height)
	}
}

func TestNormalizePaperImageKeepsOrdinaryPortraitImage(t *testing.T) {
	source := image.NewGray(image.Rect(0, 0, 120, 180))
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}

	_, width, height, err := normalizePaperImage(encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if width != 120 || height != 180 {
		t.Fatalf("expected ordinary portrait image to keep 120x180, got %dx%d", width, height)
	}
}

func jpegWithEXIFOrientation(data []byte, orientation byte) []byte {
	tiff := []byte{
		'I', 'I', 0x2a, 0x00, 0x08, 0x00, 0x00, 0x00,
		0x01, 0x00,
		0x12, 0x01, 0x03, 0x00, 0x01, 0x00, 0x00, 0x00,
		orientation, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
	}
	segment := append([]byte("Exif\x00\x00"), tiff...)
	length := len(segment) + 2
	app1 := append([]byte{0xff, 0xe1, byte(length >> 8), byte(length)}, segment...)
	result := make([]byte, 0, len(data)+len(app1))
	result = append(result, data[:2]...)
	result = append(result, app1...)
	result = append(result, data[2:]...)
	return result
}

func TestBuildPaperPDFEmbedsMarkdownImages(t *testing.T) {
	const onePixelPNG = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

	data, err := buildPaperPDF("图片试卷", "网络层", []dto.BankQuestionVO{{
		ID:      1,
		Type:    "single",
		Title:   "请根据拓扑图回答。\n\n![网络拓扑图](" + onePixelPNG + ")",
		Options: []string{"选项一", "选项二"},
		Answer:  "A",
	}}, paperBuildOptions{})
	if err != nil {
		t.Fatalf("expected PDF to build: %v", err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatal("expected Markdown image to be embedded in exported PDF")
	}
}

func TestPaperOpenAnswerHeightLeavesPrintableWritingSpace(t *testing.T) {
	tests := []struct {
		name     string
		score    float64
		expected float64
	}{
		{name: "unscored", score: 0, expected: 56},
		{name: "five points", score: 5, expected: 42},
		{name: "ten points", score: 10, expected: 49},
		{name: "fifteen points", score: 15, expected: 77},
		{name: "capped", score: 30, expected: 112},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := paperOpenAnswerHeight(test.score); actual != test.expected {
				t.Fatalf("expected %.0fmm, got %.0fmm", test.expected, actual)
			}
		})
	}
}

func TestPaperOpenSubAnswerHeightAccountsForSubQuestionCount(t *testing.T) {
	if actual := paperOpenSubAnswerHeight(0, 3); actual != 35 {
		t.Fatalf("expected default sub-question height 35mm, got %.0fmm", actual)
	}
	if actual := paperOpenSubAnswerHeight(15, 3); actual != 28 {
		t.Fatalf("expected three five-point sub-questions to get 28mm each, got %.0fmm", actual)
	}
}

func TestStripPaperTextKeepsOperatorsAndLinkLabels(t *testing.T) {
	input := "若 a > b 且 p * q，则保留 **重点** 和 [参考资料](https://example.com/doc)。\n\n![拓扑图](https://example.com/topology.png)"
	expected := "若 a > b 且 p * q，则保留 重点 和 参考资料。\n\n（图片：拓扑图）"
	if actual := stripPaperText(input); actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}

func TestStripPaperTextRemovesInvisibleFormattingCharacters(t *testing.T) {
	input := "P 1 \u200b, P 2\ufeff, P 3\u2060"
	if actual := stripPaperText(input); actual != "P 1 , P 2, P 3" {
		t.Fatalf("unexpected invisible-character cleanup: %q", actual)
	}
}

func TestIsGofpdfTrueTypeFontRejectsCollections(t *testing.T) {
	ttfPath := filepath.Join(t.TempDir(), "font.ttf")
	if err := os.WriteFile(ttfPath, []byte{0x00, 0x01, 0x00, 0x00, 0x10}, 0o600); err != nil {
		t.Fatal(err)
	}
	if !isGofpdfTrueTypeFont(ttfPath) {
		t.Fatal("expected a TrueType header to be accepted")
	}

	ttcPath := filepath.Join(t.TempDir(), "font.ttc")
	if err := os.WriteFile(ttcPath, []byte("ttcf"), 0o600); err != nil {
		t.Fatal(err)
	}
	if isGofpdfTrueTypeFont(ttcPath) {
		t.Fatal("expected a TrueType collection to be rejected")
	}
}

func TestTrueTypeEmbeddingFSTypeRequiresInstallableEmbedding(t *testing.T) {
	for _, test := range []struct {
		name        string
		fsType      uint16
		installable bool
	}{
		{name: "installable", fsType: 0, installable: true},
		{name: "preview-and-print", fsType: 4, installable: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			fontPath := filepath.Join(t.TempDir(), "font.ttf")
			if err := os.WriteFile(fontPath, testTrueTypeFont(test.fsType), 0o600); err != nil {
				t.Fatal(err)
			}
			actual, err := trueTypeEmbeddingFSType(fontPath)
			if err != nil {
				t.Fatal(err)
			}
			if actual != test.fsType {
				t.Fatalf("expected fsType %d, got %d", test.fsType, actual)
			}
			if installable := isInstallableTrueTypeFont(fontPath); installable != test.installable {
				t.Fatalf("expected installable=%v, got %v", test.installable, installable)
			}
		})
	}
}

func testTrueTypeFont(fsType uint16) []byte {
	const tableOffset = 28
	data := make([]byte, tableOffset+10)
	copy(data[:4], []byte{0x00, 0x01, 0x00, 0x00})
	binary.BigEndian.PutUint16(data[4:6], 1)
	copy(data[12:16], []byte("OS/2"))
	binary.BigEndian.PutUint32(data[20:24], tableOffset)
	binary.BigEndian.PutUint32(data[24:28], 10)
	binary.BigEndian.PutUint16(data[tableOffset+8:tableOffset+10], fsType)
	return data
}

func TestBuildPaperQuestionSectionsGroupsByTypeInExamOrder(t *testing.T) {
	questions := []dto.BankQuestionVO{
		{ID: 1, Type: "填空题", Title: "blank 1"},
		{ID: 2, Type: "单选题", Title: "single 1"},
		{ID: 3, Type: "判断题", Title: "judge 1"},
		{ID: 4, Type: "multi", Title: "multi 1"},
		{ID: 5, Type: "简答题", Title: "open 1"},
		{ID: 6, Type: "single", Title: "single 2"},
	}

	sections := buildPaperQuestionSections(questions)

	expected := []struct {
		questionType string
		label        string
		ids          []int64
	}{
		{questionType: "single", label: "单选题", ids: []int64{2, 6}},
		{questionType: "multi", label: "多选题", ids: []int64{4}},
		{questionType: "judge", label: "判断题", ids: []int64{3}},
		{questionType: "blank", label: "填空题", ids: []int64{1}},
		{questionType: "open", label: "问答题", ids: []int64{5}},
	}
	if len(sections) != len(expected) {
		t.Fatalf("expected %d sections, got %d", len(expected), len(sections))
	}
	for index, item := range expected {
		section := sections[index]
		if section.Type != item.questionType {
			t.Fatalf("section %d expected type %s, got %s", index, item.questionType, section.Type)
		}
		if section.Label != item.label {
			t.Fatalf("section %d expected label %s, got %s", index, item.label, section.Label)
		}
		if len(section.Questions) != len(item.ids) {
			t.Fatalf("section %d expected %d questions, got %d", index, len(item.ids), len(section.Questions))
		}
		for questionIndex, id := range item.ids {
			if section.Questions[questionIndex].ID != id {
				t.Fatalf("section %d question %d expected id %d, got %d", index, questionIndex, id, section.Questions[questionIndex].ID)
			}
		}
	}
}

func TestResolvePaperQuestionScoresUsesTypeScoreAndQuestionOverride(t *testing.T) {
	questions := []dto.BankQuestionVO{
		{ID: 11, Type: "single", Title: "单选一"},
		{ID: 12, Type: "单选题", Title: "单选二"},
		{ID: 13, Type: "open", Title: "问答一"},
	}

	scores, total, configured, err := resolvePaperQuestionScores(
		questions,
		map[string]float64{"single": 2, "open": 10},
		[]dto.PaperQuestionScoreRequest{{QuestionID: 12, Score: 3.5}},
	)
	if err != nil {
		t.Fatalf("expected score settings to be valid: %v", err)
	}
	if !configured {
		t.Fatal("expected scores to be configured")
	}
	if scores[11] != 2 || scores[12] != 3.5 || scores[13] != 10 {
		t.Fatalf("unexpected scores: %#v", scores)
	}
	if total != 15.5 {
		t.Fatalf("expected total 15.5, got %v", total)
	}
}

func TestResolvePaperQuestionScoresDefaultsToNoScores(t *testing.T) {
	scores, total, configured, err := resolvePaperQuestionScores(
		[]dto.BankQuestionVO{{ID: 1, Type: "single", Title: "题目"}},
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("expected empty score settings to be valid: %v", err)
	}
	if configured || total != 0 || len(scores) != 0 {
		t.Fatalf("expected no configured scores, got configured=%v total=%v scores=%#v", configured, total, scores)
	}
}

func TestResolvePaperQuestionScoresRejectsUnknownQuestionOverride(t *testing.T) {
	_, _, _, err := resolvePaperQuestionScores(
		[]dto.BankQuestionVO{{ID: 1, Type: "single", Title: "题目"}},
		nil,
		[]dto.PaperQuestionScoreRequest{{QuestionID: 99, Score: 2}},
	)
	if err == nil {
		t.Fatal("expected an override for a question outside the paper to fail")
	}
}

func TestFormatPaperQuestionTitleIncludesShortInlineAnswer(t *testing.T) {
	title, wroteInlineAnswer := formatPaperQuestionTitle(3, dto.BankQuestionVO{
		Type:   "single",
		Title:  "Spring Security 默认使用的加密算法是( )。",
		Answer: "D",
	}, true)

	if !wroteInlineAnswer {
		t.Fatalf("expected short answer to be written in title")
	}
	expected := "3. Spring Security 默认使用的加密算法是( )。（D）"
	if title != expected {
		t.Fatalf("expected title %q, got %q", expected, title)
	}
}

func TestFormatPaperQuestionTitleLeavesLongInlineAnswerForBody(t *testing.T) {
	title, wroteInlineAnswer := formatPaperQuestionTitle(8, dto.BankQuestionVO{
		Type:   "open",
		Title:  "请简述 Spring Security 的四条特点。",
		Answer: "对认证和授权提供完整支持\n基于 Servlet Filter 过滤器链工作\n内置常见安全防护能力\n扩展性强",
	}, true)

	if wroteInlineAnswer {
		t.Fatalf("expected long answer to be written in question body")
	}
	expected := "8. 请简述 Spring Security 的四条特点。"
	if title != expected {
		t.Fatalf("expected title %q, got %q", expected, title)
	}
}

func TestParseExamBaoQuestionText(t *testing.T) {
	content := `第1章作业（中升本）
其他题
1. 以下哪一项不是软件的特点（ ）。
A. 抽象性
B. 实体性
C. 复杂性
D. 高成本
答案：B
2. 软件工程的目标是生产出高质量的软件。( )
A. 对
B. 错
答案：A`

	questions, err := parseExamBaoQuestionText(content)
	if err != nil {
		t.Fatalf("expected exam bao text to parse: %v", err)
	}
	if len(questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(questions))
	}
	if questions[0].Type != "single" {
		t.Fatalf("expected first question single, got %s", questions[0].Type)
	}
	if questions[0].Answer != "B" {
		t.Fatalf("expected first answer B, got %s", questions[0].Answer)
	}
	if len(questions[0].Options) != 4 || questions[0].Options[1] != "实体性" {
		t.Fatalf("unexpected first options: %#v", questions[0].Options)
	}
	if questions[1].Type != "judge" {
		t.Fatalf("expected second question judge, got %s", questions[1].Type)
	}
	if questions[1].Answer != "A" {
		t.Fatalf("expected second answer A, got %s", questions[1].Answer)
	}
}
