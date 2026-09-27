package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestChatSessionMatchesEntryContext(t *testing.T) {
	bankID := int64(12)
	otherBankID := int64(13)
	tests := []struct {
		name    string
		session model.AiChatSession
		context *int64
		want    bool
	}{
		{name: "daily session from outside", session: model.AiChatSession{ScopeType: aiChatScopeDaily}, want: true},
		{name: "bank session hidden outside", session: model.AiChatSession{ScopeType: aiChatScopeBank, ContextBankID: &bankID}, want: false},
		{name: "same bank session inside", session: model.AiChatSession{ScopeType: aiChatScopeBank, ContextBankID: &bankID}, context: &bankID, want: true},
		{name: "other bank session hidden inside", session: model.AiChatSession{ScopeType: aiChatScopeBank, ContextBankID: &otherBankID}, context: &bankID, want: false},
		{name: "daily session hidden inside", session: model.AiChatSession{ScopeType: aiChatScopeDaily}, context: &bankID, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := chatSessionMatchesContext(test.session, test.context); got != test.want {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

type flakyPaperGradeModel struct {
	calls       int
	imageURLs   [][]string
	firstErr    error
	responseRaw string
}

type scriptedQuestionParseModel struct {
	responses []string
	calls     int
}

func (model *scriptedQuestionParseModel) GenerateContent(
	_ context.Context,
	_ []llms.MessageContent,
	_ ...llms.CallOption,
) (*llms.ContentResponse, error) {
	model.calls++
	if model.calls > len(model.responses) {
		return nil, errors.New("unexpected extra AI request")
	}
	return &llms.ContentResponse{
		Choices: []*llms.ContentChoice{{Content: model.responses[model.calls-1]}},
	}, nil
}

func (model *scriptedQuestionParseModel) Call(
	_ context.Context,
	_ string,
	_ ...llms.CallOption,
) (string, error) {
	return "", errors.New("not implemented")
}

func (model *flakyPaperGradeModel) GenerateContent(
	_ context.Context,
	messages []llms.MessageContent,
	_ ...llms.CallOption,
) (*llms.ContentResponse, error) {
	model.calls++
	urls := make([]string, 0)
	for _, message := range messages {
		for _, part := range message.Parts {
			if image, ok := part.(llms.ImageURLContent); ok {
				urls = append(urls, image.URL)
			}
		}
	}
	model.imageURLs = append(model.imageURLs, urls)
	if model.calls == 1 && model.firstErr != nil {
		return nil, model.firstErr
	}
	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{Content: model.responseRaw}}}, nil
}

func (model *flakyPaperGradeModel) Call(
	_ context.Context,
	_ string,
	_ ...llms.CallOption,
) (string, error) {
	return "", errors.New("not implemented")
}

func TestGradeOpenQuestionUsesEightyPointPassingScore(t *testing.T) {
	tests := []struct {
		name        string
		responseRaw string
		wantScore   int
		wantCorrect bool
	}{
		{
			name:        "AI correct flag cannot override a score below eighty",
			responseRaw: `{"score":79,"correct":true,"feedback":"基本正确"}`,
			wantScore:   79,
			wantCorrect: false,
		},
		{
			name:        "score at eighty passes even if AI flag is false",
			responseRaw: `{"score":80,"correct":false,"feedback":"达到通过线"}`,
			wantScore:   80,
			wantCorrect: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := &flakyPaperGradeModel{responseRaw: test.responseRaw}
			service := &AiService{multimodalLLM: model, multimodalModel: "test-model"}
			score, correct, feedback, err := service.GradeOpenQuestion(
				context.Background(),
				"题干",
				"参考答案",
				"解析",
				"学生作答",
			)
			if err != nil {
				t.Fatal(err)
			}
			if score != test.wantScore || correct != test.wantCorrect {
				t.Fatalf("got score=%d correct=%v, want score=%d correct=%v", score, correct, test.wantScore, test.wantCorrect)
			}
			if !test.wantCorrect && !strings.Contains(feedback, "按错题处理") {
				t.Fatalf("failed AI answer must explain wrong-book handling: %q", feedback)
			}
		})
	}
}

func TestBuildOpenQuestionGradePromptUsesEightyPointRule(t *testing.T) {
	prompt := buildOpenQuestionGradePrompt("题干", "参考答案", "解析", "作答")
	if !strings.Contains(prompt, "分数 >= 80") || !strings.Contains(prompt, "分数 < 80") {
		t.Fatalf("open-question grading prompt does not contain the 80-point rule: %q", prompt)
	}
	if strings.Contains(prompt, "分数 >= 60") {
		t.Fatalf("open-question grading prompt still contains the obsolete 60-point rule: %q", prompt)
	}
}

func TestSelectPaperGradeAnswerImagesPrefersEnhancedWithOriginalFallback(t *testing.T) {
	originals := []aiImportFilePart{
		{Name: "page-1.jpg", DataURL: "data:original-1"},
		{Name: "page-2.jpg", DataURL: "data:original-2"},
	}
	enhanced := []aiImportFilePart{
		{Name: "page-1-scan.jpg", DataURL: "data:enhanced-1"},
		{Name: "page-2-scan-unavailable", Text: "unavailable"},
	}

	selected := selectPaperGradeAnswerImages(originals, enhanced)

	if len(selected) != len(originals) {
		t.Fatalf("expected one AI image per answer page, got %d", len(selected))
	}
	if selected[0].DataURL != "data:enhanced-1" {
		t.Fatalf("expected enhanced first page, got %#v", selected[0])
	}
	if selected[1].DataURL != "data:original-2" {
		t.Fatalf("expected original fallback for second page, got %#v", selected[1])
	}
}

func TestGradePaperImageBatchRetriesWithOriginalImages(t *testing.T) {
	model := &flakyPaperGradeModel{
		firstErr:    errors.New("temporary upstream error"),
		responseRaw: `{"summary":"完成","items":[{"questionId":1,"recognizedAnswer":"A","score":10,"correct":true,"confidence":95}]}`,
	}
	service := &AiService{multimodalLLM: model, multimodalModel: "test-model"}
	originals := []aiImportFilePart{
		{Name: "page-1.jpg", DataURL: "data:original-1"},
		{Name: "page-2.jpg", DataURL: "data:original-2"},
	}
	enhanced := []aiImportFilePart{
		{Name: "page-1-scan.jpg", DataURL: "data:enhanced-1"},
		{Name: "page-2-scan.jpg", DataURL: "data:enhanced-2"},
	}

	payload, err := service.gradePaperImageBatch(
		context.Background(),
		[]aiPaperQuestion{{ID: 1, Index: 1, Type: "single", MaxScore: 10}},
		originals,
		enhanced,
	)

	if err != nil {
		t.Fatalf("expected retry to recover, got %v", err)
	}
	if len(payload.Items) != 1 || model.calls != 2 {
		t.Fatalf("expected one result after two attempts, items=%d calls=%d", len(payload.Items), model.calls)
	}
	if got := strings.Join(model.imageURLs[0], ","); got != "data:enhanced-1,data:enhanced-2" {
		t.Fatalf("expected optimized images on first attempt, got %s", got)
	}
	if got := strings.Join(model.imageURLs[1], ","); got != "data:original-1,data:original-2" {
		t.Fatalf("expected original images on retry, got %s", got)
	}
}

func TestAIRequestTransportDisablesThinking(t *testing.T) {
	var captured map[string]interface{}
	transport := &aiRequestTransport{
		disableThinking:     true,
		forceJSONObjectMode: true,
		base: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(body, &captured); err != nil {
				t.Fatal(err)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.siliconflow.cn/v1/chat/completions", bytes.NewBufferString(`{"model":"Qwen/Qwen3-VL-32B-Instruct"}`))
	if err != nil {
		t.Fatal(err)
	}
	res, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if value, ok := captured["enable_thinking"].(bool); !ok || value {
		t.Fatalf("expected enable_thinking=false, got %#v", captured["enable_thinking"])
	}
	responseFormat, ok := captured["response_format"].(map[string]interface{})
	if !ok || responseFormat["type"] != "json_object" {
		t.Fatalf("expected JSON object response mode, got %#v", captured["response_format"])
	}
}

func TestShouldDisableThinkingOnlyForSiliconFlowQwen3(t *testing.T) {
	if !shouldDisableThinking(config.AIProviderConfig{
		Model:   "Qwen/Qwen3-VL-32B",
		BaseURL: "https://api.siliconflow.cn/v1",
	}) {
		t.Fatal("expected SiliconFlow Qwen3 to disable thinking")
	}
	if shouldDisableThinking(config.AIProviderConfig{
		Model:   "Qwen/Qwen3-VL-32B-Instruct",
		BaseURL: "https://api.siliconflow.cn/v1",
	}) {
		t.Fatal("expected explicit Instruct model to reject enable_thinking injection")
	}
	if shouldDisableThinking(config.AIProviderConfig{
		Model:   "deepseek-ai/DeepSeek-V4-Pro",
		BaseURL: "https://api.siliconflow.cn/v1",
	}) {
		t.Fatal("expected non-Qwen3 model to retain provider defaults")
	}
}

func TestShouldForceJSONObjectModeForSiliconFlowQwen3(t *testing.T) {
	if !shouldForceJSONObjectMode(config.AIProviderConfig{
		Model:   "Qwen/Qwen3-VL-32B-Instruct",
		BaseURL: "https://api.siliconflow.cn/v1",
	}) {
		t.Fatal("expected SiliconFlow Qwen3 to request JSON object output")
	}
	if shouldForceJSONObjectMode(config.AIProviderConfig{
		Model:   "Qwen/Qwen3-VL-32B-Instruct",
		BaseURL: "https://api.openai.com/v1",
	}) {
		t.Fatal("expected non-SiliconFlow provider defaults to remain unchanged")
	}
}

func TestBuildQuestionImportBatchesPairsQuestionAndAnswerParts(t *testing.T) {
	questionParts := makeNamedImportParts("q", 10)
	answerParts := makeNamedImportParts("a", 10)

	batches := buildQuestionImportBatches(questionParts, answerParts)

	if len(batches) != 3 {
		t.Fatalf("expected 3 batches, got %d", len(batches))
	}

	expectedStarts := []int{1, 4, 7}
	for index, batch := range batches {
		if len(batch.QuestionParts) != 4 {
			t.Fatalf("batch %d expected 4 question parts, got %d", index+1, len(batch.QuestionParts))
		}
		if len(batch.AnswerParts) != 4 {
			t.Fatalf("batch %d expected 4 answer parts, got %d", index+1, len(batch.AnswerParts))
		}

		first := expectedStarts[index]
		if batch.QuestionParts[0].Name != makeImportPartName("q", first) {
			t.Fatalf("batch %d question start mismatch: %s", index+1, batch.QuestionParts[0].Name)
		}
		if batch.AnswerParts[0].Name != makeImportPartName("a", first) {
			t.Fatalf("batch %d answer start mismatch: %s", index+1, batch.AnswerParts[0].Name)
		}
	}
}

func TestBuildQuestionImportBatchesUsesProportionalAnswerRanges(t *testing.T) {
	questionParts := makeNamedImportParts("q", 8)
	answerParts := makeNamedImportParts("a", 4)

	batches := buildQuestionImportBatches(questionParts, answerParts)

	if len(batches) != 3 {
		t.Fatalf("expected 3 batches, got %d", len(batches))
	}
	if got := batches[0].AnswerParts[0].Name; got != "a-1" {
		t.Fatalf("expected first batch answer a-1, got %s", got)
	}
	if got := batches[0].AnswerParts[len(batches[0].AnswerParts)-1].Name; got != "a-2" {
		t.Fatalf("expected first batch answer end a-2, got %s", got)
	}
	if got := batches[1].AnswerParts[0].Name; got != "a-2" {
		t.Fatalf("expected second batch answer a-2, got %s", got)
	}
	if got := batches[1].AnswerParts[len(batches[1].AnswerParts)-1].Name; got != "a-3" {
		t.Fatalf("expected second batch answer end a-3, got %s", got)
	}
	if got := batches[2].AnswerParts[0].Name; got != "a-4" {
		t.Fatalf("expected third batch answer a-4, got %s", got)
	}
}

func TestClientChatRoleUsesClientFriendlyValues(t *testing.T) {
	tests := map[model.ChatRoleEnum]string{
		model.RoleUser:      "user",
		model.RoleAssistant: "assistant",
		model.RoleSystem:    "system",
	}

	for role, expected := range tests {
		if got := clientChatRole(role); got != expected {
			t.Fatalf("expected %s to normalize to %q, got %q", role, expected, got)
		}
	}
}

func TestBuildDailyChatScopeUsesShanghaiCalendarDay(t *testing.T) {
	now := time.Date(2026, time.September, 11, 16, 30, 0, 0, time.UTC)

	scope := buildDailyChatScope(now)

	if scope.ScopeType != aiChatScopeDaily {
		t.Fatalf("expected daily scope, got %q", scope.ScopeType)
	}
	if scope.ScopeKey != "daily:2026-09-12" {
		t.Fatalf("expected Shanghai day in scope key, got %q", scope.ScopeKey)
	}
	if scope.ContextBankID != nil {
		t.Fatalf("expected daily scope without bank, got %v", *scope.ContextBankID)
	}
}

func TestBuildBankChatScopeIsStablePerBank(t *testing.T) {
	scope := buildBankChatScope(408, "数据结构")

	if scope.ScopeType != aiChatScopeBank || scope.ScopeKey != "bank:408" {
		t.Fatalf("unexpected bank scope: %#v", scope)
	}
	if scope.ContextBankID == nil || *scope.ContextBankID != 408 {
		t.Fatalf("expected bank id 408, got %#v", scope.ContextBankID)
	}
	if scope.Title != "数据结构 · 刷题问答" {
		t.Fatalf("unexpected title: %q", scope.Title)
	}
}

func TestBuildChatMemoryMessagesKeepsHistoryAndSeparatesCurrentContext(t *testing.T) {
	history := []model.AiChatMessage{
		{RoleType: model.RoleUser, Content: "前一个问题"},
		{RoleType: model.RoleAssistant, Content: "前一个回答"},
	}

	messages := buildChatMemoryMessages(
		buildBankChatScope(1, "计算机网络"),
		history,
		"题目：TCP 为什么需要三次握手？",
		"再简单解释一下",
		false,
		"",
	)

	if len(messages) != 4 {
		t.Fatalf("expected system, two history messages and current message, got %d", len(messages))
	}
	if messages[0].Role != schema.ChatMessageTypeSystem || messages[1].Role != schema.ChatMessageTypeHuman || messages[2].Role != schema.ChatMessageTypeAI || messages[3].Role != schema.ChatMessageTypeHuman {
		t.Fatalf("unexpected message roles: %#v", messages)
	}
	currentPart, ok := messages[3].Parts[0].(llms.TextContent)
	if !ok {
		t.Fatalf("expected text content, got %T", messages[3].Parts[0])
	}
	if !strings.Contains(currentPart.Text, "【当前题目上下文】") || !strings.Contains(currentPart.Text, "再简单解释一下") {
		t.Fatalf("current prompt did not include separated context and question: %q", currentPart.Text)
	}
	previousPart := messages[1].Parts[0].(llms.TextContent)
	if previousPart.Text != "前一个问题" {
		t.Fatalf("expected persisted history to remain clean, got %q", previousPart.Text)
	}
}

func TestBuildChatMemoryMessagesIncludesHistoryAndCurrentImages(t *testing.T) {
	history := []model.AiChatMessage{
		{RoleType: model.RoleUser, Content: "这是上一张图", ImageURL: "https://example.com/history.png"},
		{RoleType: model.RoleAssistant, Content: "上一张图的分析"},
	}

	messages := buildChatMemoryMessages(
		buildBankChatScope(1, "数据结构"),
		history,
		"",
		"继续分析这张图",
		true,
		"https://example.com/current.jpg",
	)

	historyParts := messages[1].Parts
	if len(historyParts) != 2 {
		t.Fatalf("expected text and image history parts, got %d", len(historyParts))
	}
	if _, ok := historyParts[1].(llms.ImageURLContent); !ok {
		t.Fatalf("expected history image part, got %T", historyParts[1])
	}

	currentParts := messages[3].Parts
	if len(currentParts) != 2 {
		t.Fatalf("expected text and current image parts, got %d", len(currentParts))
	}
	if _, ok := currentParts[1].(llms.ImageURLContent); !ok {
		t.Fatalf("expected current image part, got %T", currentParts[1])
	}
}

func TestBuildChatMemoryMessagesOmitsImagesForTextChat(t *testing.T) {
	history := []model.AiChatMessage{
		{RoleType: model.RoleUser, Content: "看图题", ImageURL: "https://example.com/history.png"},
	}

	messages := buildChatMemoryMessages(
		buildBankChatScope(1, "数据结构"),
		history,
		"",
		"换个文本问题",
		false,
		"https://example.com/current.jpg",
	)

	for _, message := range messages {
		for _, part := range message.Parts {
			if _, ok := part.(llms.ImageURLContent); ok {
				t.Fatalf("expected text-only messages, got image part %T", part)
			}
		}
	}
}

func TestBuildChatMemoryMessagesSupportsImageOnlyPrompt(t *testing.T) {
	messages := buildChatMemoryMessages(
		buildDailyChatScope(time.Now()),
		nil,
		"",
		"",
		true,
		"https://example.com/question.png",
	)

	currentParts := messages[1].Parts
	if len(currentParts) != 2 {
		t.Fatalf("expected default text and image parts, got %d", len(currentParts))
	}
	textPart, ok := currentParts[0].(llms.TextContent)
	if !ok || !strings.Contains(textPart.Text, "分析这张图片") {
		t.Fatalf("expected default image prompt, got %#v", currentParts[0])
	}
}

func TestChatHistoryHasImages(t *testing.T) {
	if !chatHistoryHasImages([]model.AiChatMessage{
		{Content: "图片问题", ImageURL: "https://example.com/question.png"},
	}) {
		t.Fatal("expected supported history image to enable image chat")
	}
	if chatHistoryHasImages([]model.AiChatMessage{
		{Content: "文本问题", ImageURL: "javascript:alert(1)"},
	}) {
		t.Fatal("expected unsupported image URL to be ignored")
	}
}

func TestMergeAIQuestionDraftsPrefersCompleteDuplicate(t *testing.T) {
	drafts := []dto.AIQuestionDraftVO{
		{
			Title:   "1. CPU 的作用是什么？",
			Type:    "single",
			Options: []string{"运算", "存储"},
		},
		{
			Title:    "CPU 的作用是什么？",
			Type:     "single",
			Options:  []string{"运算", "存储", "控制", "显示"},
			Answer:   "C",
			Analysis: "CPU 负责控制和运算。",
		},
	}

	merged := mergeAIQuestionDrafts(drafts)

	if len(merged) != 1 {
		t.Fatalf("expected 1 merged draft, got %d", len(merged))
	}
	if len(merged[0].Options) != 4 {
		t.Fatalf("expected richer options to be kept, got %v", merged[0].Options)
	}
	if merged[0].Answer != "C" {
		t.Fatalf("expected answer C, got %s", merged[0].Answer)
	}
	if merged[0].Analysis == "" {
		t.Fatal("expected analysis to be kept")
	}
}

func TestParseAIQuestionPayloadExtractsFencedJSONObject(t *testing.T) {
	raw := "```json\n{\"questions\":[{\"title\":\"题干\",\"type\":\"single\",\"options\":[\"A\",\"B\"],\"answer\":\"A\"}],\"warnings\":[]}\n```"

	payload, err := parseAIQuestionPayload(raw)

	if err != nil {
		t.Fatalf("expected valid payload, got error: %v", err)
	}
	if len(payload.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(payload.Questions))
	}
	if payload.Questions[0].Title != "题干" {
		t.Fatalf("unexpected title: %s", payload.Questions[0].Title)
	}
}

func TestParseAIQuestionPayloadRepairsUnquotedKeysAndTrailingCommas(t *testing.T) {
	raw := `{questions:[{title:"集合 {x:x>0}",type:"open",useOriginalImage:true,imageRegions:[{imageIndex:0,x:10,y:20,width:900,height:500,}],}],warnings:[],}`

	payload, err := parseAIQuestionPayload(raw)
	if err != nil {
		t.Fatalf("expected common pseudo JSON to be repaired, got: %v", err)
	}
	if len(payload.Questions) != 1 {
		t.Fatalf("expected one question, got %d", len(payload.Questions))
	}
	question := payload.Questions[0]
	if question.Title != "集合 {x:x>0}" {
		t.Fatalf("expected text inside the quoted title to remain unchanged, got %q", question.Title)
	}
	if len(question.ImageRegions) != 1 {
		t.Fatalf("expected one image region, got %#v", question.ImageRegions)
	}
	region := question.ImageRegions[0]
	if region.ImageIndex != 0 || region.X != 10 || region.Y != 20 || region.Width != 900 || region.Height != 500 {
		t.Fatalf("unexpected repaired image region: %#v", region)
	}
}

func TestParseWrongBookQuestionsRetriesMalformedJSON(t *testing.T) {
	model := &scriptedQuestionParseModel{responses: []string{
		`{"questions":[{"title":"截断的题目"`,
		`{"questions":[{"title":"自动重试后的完整题目","type":"open","options":[],"answer":"","analysis":"","subQuestions":[],"useOriginalImage":false,"imageRegions":[]}],"warnings":[]}`,
	}}
	service := &AiService{multimodalLLM: model, multimodalModel: "test-model"}

	questions, err := service.ParseWrongBookQuestions(context.Background(), "请记录这道错题", nil, nil)
	if err != nil {
		t.Fatalf("expected malformed JSON to be retried successfully, got: %v", err)
	}
	if model.calls != 2 {
		t.Fatalf("expected one automatic retry, calls=%d", model.calls)
	}
	if len(questions) != 1 || questions[0].Title != "自动重试后的完整题目" {
		t.Fatalf("unexpected retried questions: %#v", questions)
	}
}

func TestParseAIQuestionPayloadAcceptsStringQuestions(t *testing.T) {
	tests := []struct {
		name          string
		raw           string
		expectedTitle string
		expectedType  string
	}{
		{
			name:          "plain string item",
			raw:           `{"questions":["请说明时间复杂度与空间复杂度的区别"],"warnings":[]}`,
			expectedTitle: "请说明时间复杂度与空间复杂度的区别",
			expectedType:  "open",
		},
		{
			name:          "encoded object item",
			raw:           `{"questions":["{\"title\":\"2+2 等于多少？\",\"type\":\"single\",\"options\":[\"3\",\"4\"],\"answer\":\"B\"}"],"warnings":[]}`,
			expectedTitle: "2+2 等于多少？",
			expectedType:  "single",
		},
		{
			name:          "encoded questions array",
			raw:           `{"questions":"[{\"title\":\"什么是虚拟内存？\",\"type\":\"open\"}]","warnings":[]}`,
			expectedTitle: "什么是虚拟内存？",
			expectedType:  "open",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload, err := parseAIQuestionPayload(test.raw)
			if err != nil {
				t.Fatalf("expected string question payload to be accepted, got: %v", err)
			}
			if len(payload.Questions) != 1 {
				t.Fatalf("expected one question, got %d", len(payload.Questions))
			}
			if payload.Questions[0].Title != test.expectedTitle {
				t.Fatalf("expected title %q, got %q", test.expectedTitle, payload.Questions[0].Title)
			}
			if payload.Questions[0].Type != test.expectedType {
				t.Fatalf("expected type %q, got %q", test.expectedType, payload.Questions[0].Type)
			}
		})
	}
}

func TestParseAIQuestionPayloadReportsTruncatedJSON(t *testing.T) {
	_, err := parseAIQuestionPayload("{\"questions\":[{\"title\":\"题干\"")

	if err == nil {
		t.Fatal("expected truncated JSON error")
	}
	if !strings.Contains(err.Error(), "未找到完整 JSON 对象") {
		t.Fatalf("expected truncated JSON message, got: %v", err)
	}
}

func TestParseQuestionExportJSONAcceptsOpenQuestions(t *testing.T) {
	raw := `{"format":"bigo-question-export-v1","questions":[{"title":"请结合材料分析","type":"open","answer":"参考答案"}]}`

	questions, err := parseQuestionExportJSON(raw)

	if err != nil {
		t.Fatalf("expected valid export JSON, got error: %v", err)
	}
	if len(questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(questions))
	}
	if questions[0].Type != "open" {
		t.Fatalf("expected open question, got %s", questions[0].Type)
	}
}

func TestParseQuestionExportMarkdownReadsBigoJSONBlock(t *testing.T) {
	raw := "题目导出\n\n```bigo-json\n{\"format\":\"bigo-question-export-v1\",\"questions\":[{\"title\":\"题干\",\"type\":\"single\",\"options\":[\"A\",\"B\"],\"answer\":\"A\"}]}\n```"

	questions, err := parseQuestionExportMarkdown(raw)

	if err != nil {
		t.Fatalf("expected valid Markdown export, got error: %v", err)
	}
	if len(questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(questions))
	}
	if questions[0].Title != "题干" {
		t.Fatalf("unexpected title: %s", questions[0].Title)
	}
}

func TestOpenSubQuestionsRoundTripAndCompose(t *testing.T) {
	subQuestions := cleanOpenSubQuestions([]dto.OpenSubQuestionVO{
		{ID: "a", Title: "第一问", Answer: "答一"},
		{Title: "第二问", Analysis: "析二"},
		{},
	})

	raw, err := marshalOpenSubQuestions(subQuestions)
	if err != nil {
		t.Fatalf("expected sub questions to marshal: %v", err)
	}

	parsed := parseOpenSubQuestionsFromDB(raw)
	if len(parsed) != 2 {
		t.Fatalf("expected 2 sub questions, got %d", len(parsed))
	}

	question := composeOpenQuestionMarkdown("主干", parsed)
	if !strings.Contains(question, "小问 1") || !strings.Contains(question, "第一问") {
		t.Fatalf("expected composed question to include first sub question, got: %s", question)
	}

	answer := composeOpenReferenceAnswer("总答案", parsed)
	if !strings.Contains(answer, "小问 1 参考答案：答一") {
		t.Fatalf("expected composed answer to include sub question answer, got: %s", answer)
	}
}

func makeNamedImportParts(prefix string, count int) []aiImportFilePart {
	parts := make([]aiImportFilePart, 0, count)
	for index := 1; index <= count; index++ {
		parts = append(parts, aiImportFilePart{Name: makeImportPartName(prefix, index)})
	}
	return parts
}

func makeImportPartName(prefix string, index int) string {
	return prefix + "-" + strconv.Itoa(index)
}
