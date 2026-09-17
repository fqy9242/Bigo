package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type BankHandler struct {
	bankService *service.BankService
}

func NewBankHandler() *BankHandler {
	return &BankHandler{
		bankService: service.DefaultBankService,
	}
}

func (h *BankHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/papers/by-code/:paperCode", h.LocateExportedPaper)
	bankGroup := r.Group("/banks")
	{
		bankGroup.GET("/subjects", h.ListSubjects)
		bankGroup.GET("/search/questions", h.SearchQuestions)
		bankGroup.POST("/subjects", h.CreateSubject)
		bankGroup.DELETE("/subjects/:subjectId", h.DeleteSubject)
		bankGroup.POST("/categories", h.CreateCategory)
		bankGroup.PUT("/categories/:categoryId", h.UpdateCategory)
		bankGroup.DELETE("/categories/:categoryId", h.DeleteCategory)
		bankGroup.GET("", h.List)
		bankGroup.POST("", h.Create)
		bankGroup.GET("/:bankId", h.Detail)
		bankGroup.PUT("/:bankId", h.UpdateBank)
		bankGroup.PUT("/:bankId/favorite", h.ToggleFavorite)
		bankGroup.GET("/:bankId/practice", h.Practice)
		bankGroup.POST("/:bankId/practice/reset", h.ResetPractice)
		bankGroup.GET("/:bankId/notes", h.ListQuestionNotes)
		bankGroup.GET("/:bankId/questions", h.ListQuestions)
		bankGroup.POST("/:bankId/questions", h.CreateQuestion)
		bankGroup.GET("/:bankId/questions/:questionId/note", h.GetQuestionNote)
		bankGroup.PUT("/:bankId/questions/:questionId/note", h.SaveQuestionNote)
		bankGroup.POST("/:bankId/questions/:questionId/wrong-book", h.AddQuestionToWrongBook)
		bankGroup.POST("/:bankId/wrong-book/export", h.ExportWrongBookPDF)
		bankGroup.POST("/:bankId/questions/:questionId/ai-explain", h.GenerateQuestionAIExplanation)
		bankGroup.GET("/:bankId/questions/:questionId/answer-records", h.ListQuestionAnswerRecords)
		bankGroup.POST("/:bankId/questions/ai-fill-answers", h.FillMissingAnswersWithAI)
		bankGroup.PUT("/:bankId/questions/:questionId", h.UpdateQuestion)
		bankGroup.DELETE("/:bankId/questions/:questionId", h.DeleteQuestion)
		bankGroup.POST("/:bankId/questions/export-paper", h.ExportPaperPDF)
		bankGroup.GET("/:bankId/papers", h.ListExportedPapers)
		bankGroup.POST("/:bankId/papers/:paperId/grade", h.GradePaperImages)
		bankGroup.POST("/:bankId/questions/import", h.ImportQuestions)
		bankGroup.POST("/:bankId/questions/ai-parse", h.ParseQuestionsWithAI)
		bankGroup.GET("/:bankId/questions/ai-parse", h.ParseQuestionsWithAIRequiresPost)
		bankGroup.POST("/:bankId/questions/ai-confirm", h.ConfirmAIQuestionImport)
		bankGroup.POST("/:bankId/questions/:questionId/submit", h.SubmitQuestion)
		bankGroup.DELETE("/:bankId", h.DeleteBank)
	}
}

func (h *BankHandler) LocateExportedPaper(c *gin.Context) {
	result, err := h.bankService.LocateExportedPaper(c.GetInt64("userID"), c.Param("paperCode"))
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *BankHandler) List(c *gin.Context) {
	userID := c.GetInt64("userID")
	filter := c.DefaultQuery("filter", "all")

	res, err := h.bankService.ListBanks(userID, filter)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ListSubjects(c *gin.Context) {
	userID := c.GetInt64("userID")
	res, err := h.bankService.ListSubjects(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) CreateSubject(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req dto.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.CreateSubject(userID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) DeleteSubject(c *gin.Context) {
	userID := c.GetInt64("userID")
	subjectID, _ := strconv.ParseInt(c.Param("subjectId"), 10, 64)

	if err := h.bankService.DeleteSubject(userID, subjectID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *BankHandler) CreateCategory(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.CreateCategory(userID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) UpdateCategory(c *gin.Context) {
	userID := c.GetInt64("userID")
	categoryID, _ := strconv.ParseInt(c.Param("categoryId"), 10, 64)

	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.UpdateCategory(userID, categoryID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) DeleteCategory(c *gin.Context) {
	userID := c.GetInt64("userID")
	categoryID, _ := strconv.ParseInt(c.Param("categoryId"), 10, 64)

	if err := h.bankService.DeleteCategory(userID, categoryID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *BankHandler) Create(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req dto.CreateBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.CreateBank(userID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) Detail(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	res, err := h.bankService.GetBankDetail(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) UpdateBank(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	var req dto.UpdateBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.UpdateBank(userID, bankID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ToggleFavorite(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	newVal, err := h.bankService.ToggleFavorite(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, newVal)
}

func (h *BankHandler) Practice(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	res, err := h.bankService.GetPracticeOverview(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ResetPractice(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	err := h.bankService.ResetPractice(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *BankHandler) CreateQuestion(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	var req dto.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.CreateQuestion(userID, bankID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ListQuestions(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	page, _ := strconv.Atoi(firstNonEmpty(c.Query("current"), c.Query("page"), "1"))
	size, _ := strconv.Atoi(firstNonEmpty(c.Query("size"), c.Query("pageSize"), "10"))

	res, err := h.bankService.ListQuestions(
		userID,
		bankID,
		page,
		size,
		c.Query("keyword"),
		c.Query("type"),
		c.Query("status"),
		c.Query("sort"),
	)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) SearchQuestions(c *gin.Context) {
	userID := c.GetInt64("userID")
	page, _ := strconv.Atoi(firstNonEmpty(c.Query("current"), c.Query("page"), "1"))
	size, _ := strconv.Atoi(firstNonEmpty(c.Query("size"), c.Query("pageSize"), "12"))
	bankID, _ := strconv.ParseInt(c.Query("bankId"), 10, 64)

	res, err := h.bankService.SearchQuestions(
		userID,
		page,
		size,
		c.Query("keyword"),
		c.Query("type"),
		bankID,
	)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) GenerateQuestionAIExplanation(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	res, err := h.bankService.GenerateQuestionAIExplanation(c.Request.Context(), userID, bankID, questionID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) FillMissingAnswersWithAI(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	var req dto.FillMissingAnswersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.FillMissingAnswersWithAI(c.Request.Context(), userID, bankID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) GetQuestionNote(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	res, err := h.bankService.GetQuestionNote(userID, bankID, questionID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) SaveQuestionNote(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	var req dto.SaveQuestionNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.SaveQuestionNote(userID, bankID, questionID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) AddQuestionToWrongBook(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	res, err := h.bankService.AddQuestionToWrongBook(userID, bankID, questionID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ListQuestionNotes(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	res, err := h.bankService.ListQuestionNotes(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) UpdateQuestion(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	var req dto.UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.UpdateQuestion(userID, bankID, questionID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) DeleteQuestion(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	if err := h.bankService.DeleteQuestion(userID, bankID, questionID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *BankHandler) ExportPaperPDF(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	var req dto.ExportPaperPDFRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	data, filename, paperCode, err := h.bankService.ExportPaperPDF(userID, bankID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Header("X-Bigo-Paper-Code", paperCode)
	c.Data(200, "application/pdf", data)
}

func (h *BankHandler) ExportWrongBookPDF(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	var req dto.ExportWrongBookPDFRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	data, filename, paperCode, questionCount, err := h.bankService.ExportWrongBookPDF(userID, bankID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Header("X-Bigo-Paper-Code", paperCode)
	c.Header("X-Bigo-Question-Count", strconv.Itoa(questionCount))
	c.Data(200, "application/pdf", data)
}

func (h *BankHandler) ListExportedPapers(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	res, err := h.bankService.ListExportedPapers(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) GradePaperImages(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	paperID, _ := strconv.ParseInt(c.Param("paperId"), 10, 64)
	if bankID <= 0 || paperID <= 0 {
		response.Error(c, 400, "参数错误")
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, 400, "上传答卷图片失败")
		return
	}
	confirmExternalAI := strings.EqualFold(strings.TrimSpace(c.PostForm("confirmExternalAI")), "true")
	if !confirmExternalAI {
		response.Error(c, 400, "请先确认允许将答卷图片发送到当前配置的外部 AI 服务")
		return
	}
	if len(form.File["answerImages"]) == 0 {
		response.Error(c, 400, "请至少上传一张答卷图片")
		return
	}
	if len(form.File["answerImages"]) > 8 {
		response.Error(c, 400, "一次最多上传 8 张答卷图片")
		return
	}

	res, err := h.bankService.GradePaperImages(
		c.Request.Context(),
		userID,
		bankID,
		paperID,
		confirmExternalAI,
		form.File["answerImages"],
	)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ImportQuestions(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, 400, "上传文件失败")
		return
	}

	res, err := h.bankService.ImportQuestions(userID, bankID, file)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ParseQuestionsWithAI(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, 400, "上传文件失败")
		return
	}

	questionFiles := form.File["questionFiles"]
	answerFiles := form.File["answerFiles"]

	res, err := h.bankService.ParseQuestionsWithAI(c.Request.Context(), userID, bankID, questionFiles, answerFiles)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ParseQuestionsWithAIRequiresPost(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, response.Result{
		Code:    405,
		Message: "AI 解析接口只支持 POST，请在导入页面点击“AI 解析并核对”提交图片",
		Data:    nil,
	})
}

func (h *BankHandler) ConfirmAIQuestionImport(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	var req dto.ConfirmAIQuestionImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.ConfirmAIQuestionImport(userID, bankID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) SubmitQuestion(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	var req dto.SubmitQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.SubmitQuestion(c.Request.Context(), userID, bankID, questionID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *BankHandler) ListQuestionAnswerRecords(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	res, err := h.bankService.ListQuestionAnswerRecords(userID, bankID, questionID, limit)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (h *BankHandler) DeleteBank(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)

	err := h.bankService.DeleteBank(userID, bankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}
