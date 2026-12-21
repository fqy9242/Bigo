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

type WrongBookHandler struct {
	service *service.WrongBookService
}

func NewWrongBookHandler() *WrongBookHandler {
	return &WrongBookHandler{service: service.DefaultWrongBookService}
}

func (h *WrongBookHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/wrong-books")
	{
		group.GET("", h.List)
		group.POST("", h.Create)
		group.POST("/clear-all", h.ClearAll)
		group.POST("/:bookId/clear", h.Clear)
		group.PUT("/default-import", h.SetDefaultImport)
		group.PUT("/:bookId", h.Update)
		group.DELETE("/:bookId", h.Delete)
		group.POST("/:bookId/export", h.ExportPDF)
		group.GET("/:bookId/papers", h.ListPapers)
		group.DELETE("/:bookId/papers/:paperId", h.DeletePaper)
		group.POST("/:bookId/papers/:paperId/grade", h.GradePaperImages)
		group.GET("/:bookId/items", h.ListItems)
		group.POST("/:bookId/items", h.AddQuestion)
		group.PUT("/:bookId/items/:itemId", h.UpdateItem)
		group.DELETE("/:bookId/items/:itemId", h.DeleteItem)
		group.POST("/:bookId/items/:itemId/move", h.MoveItem)
		group.POST("/:bookId/items/:itemId/review", h.ReviewItem)
		group.POST("/:bookId/test-reminder", h.TestReminder)
		group.GET("/:bookId/ai/history", h.AIHistory)
		group.POST("/:bookId/ai-add", h.AIAdd)
	}
}

func (h *WrongBookHandler) ClearAll(c *gin.Context) { h.clearItems(c, 0) }
func (h *WrongBookHandler) Clear(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if ok {
		h.clearItems(c, bookID)
	}
}
func (h *WrongBookHandler) clearItems(c *gin.Context, bookID int64) {
	var req dto.ConfirmBulkDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || !req.Confirm {
		response.Error(c, 400, "请先确认删除全部错题")
		return
	}
	result, err := h.service.ClearItems(c.GetInt64("userID"), bookID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) SetDefaultImport(c *gin.Context) {
	var req dto.SetDefaultImportWrongBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请选择默认导入错题本")
		return
	}
	result, err := h.service.SetDefaultImport(c.GetInt64("userID"), req.BookID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) AIHistory(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	result, err := h.service.AIHistory(c.GetInt64("userID"), bookID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) AIAdd(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 50<<20)
	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, 400, "请求内容错误")
		return
	}
	result, err := h.service.AIAdd(
		c.Request.Context(),
		c.GetInt64("userID"),
		bookID,
		c.PostForm("message"),
		form.File["files"],
	)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) TestReminder(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	if err := service.DefaultReminderService.SendTest(c.GetInt64("userID"), bookID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *WrongBookHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) Create(c *gin.Context) {
	var req dto.CreateWrongBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.Create(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) Update(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	var req dto.UpdateWrongBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.Update(c.GetInt64("userID"), bookID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) Delete(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), bookID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *WrongBookHandler) ExportPDF(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	var req dto.ExportCustomWrongBookPDFRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	data, filename, questionCount, paperCode, paperID, err := h.service.ExportPDF(c.GetInt64("userID"), bookID, req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Header("X-Bigo-Question-Count", strconv.Itoa(questionCount))
	c.Header("X-Bigo-Paper-Code", paperCode)
	c.Header("X-Bigo-Paper-Id", strconv.FormatInt(paperID, 10))
	c.Data(200, "application/pdf", data)
}

func (h *WrongBookHandler) ListPapers(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	result, err := h.service.ListPapers(c.GetInt64("userID"), bookID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) DeletePaper(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	if err := h.service.DeletePaper(c.GetInt64("userID"), bookID, paperID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *WrongBookHandler) GradePaperImages(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 70<<20)
	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, 400, "上传答卷图片失败")
		return
	}
	confirmExternalAI := strings.EqualFold(strings.TrimSpace(c.PostForm("confirmExternalAI")), "true")
	result, err := h.service.GradePaperImages(
		c.Request.Context(),
		c.GetInt64("userID"),
		bookID,
		paperID,
		confirmExternalAI,
		form.File["answerImages"],
	)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) ListItems(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	dueOnly, _ := strconv.ParseBool(c.DefaultQuery("dueOnly", "false"))
	reviewScope := strings.ToLower(strings.TrimSpace(c.Query("reviewScope")))
	if reviewScope == "" {
		if dueOnly {
			reviewScope = "today"
		} else {
			reviewScope = "all"
		}
	}
	if reviewScope != "all" && reviewScope != "today" && reviewScope != "tomorrow" {
		response.Error(c, 400, "复习日期筛选参数错误")
		return
	}
	questionType, err := service.NormalizeWrongBookQuestionTypeFilter(c.Query("questionType"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	includeMastered, _ := strconv.ParseBool(c.DefaultQuery("includeMastered", "false"))
	result, err := h.service.ListItems(c.GetInt64("userID"), bookID, reviewScope, questionType, includeMastered)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) AddQuestion(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	var req dto.AddWrongBookQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.AddQuestion(c.GetInt64("userID"), bookID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) DeleteItem(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	itemID, ok := positivePathID(c, "itemId")
	if !ok {
		return
	}
	if err := h.service.DeleteItem(c.GetInt64("userID"), bookID, itemID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *WrongBookHandler) UpdateItem(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	itemID, ok := positivePathID(c, "itemId")
	if !ok {
		return
	}
	var req dto.UpdateWrongBookItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写完整的题目信息")
		return
	}
	result, err := h.service.UpdateItem(c.GetInt64("userID"), bookID, itemID, req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) MoveItem(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	itemID, ok := positivePathID(c, "itemId")
	if !ok {
		return
	}
	var req dto.MoveWrongBookItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请选择目标错题本")
		return
	}
	result, err := h.service.MoveItem(c.GetInt64("userID"), bookID, itemID, req.TargetBookID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *WrongBookHandler) ReviewItem(c *gin.Context) {
	bookID, ok := positivePathID(c, "bookId")
	if !ok {
		return
	}
	itemID, ok := positivePathID(c, "itemId")
	if !ok {
		return
	}
	var req dto.ReviewWrongBookItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.ReviewItem(c.GetInt64("userID"), bookID, itemID, req.Correct)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func positivePathID(c *gin.Context, name string) (int64, bool) {
	value, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || value <= 0 {
		response.Error(c, 400, "路径参数错误")
		return 0, false
	}
	return value, true
}
