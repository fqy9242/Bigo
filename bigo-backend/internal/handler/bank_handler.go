package handler

import (
	"strconv"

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
	bankGroup := r.Group("/banks")
	{
		bankGroup.GET("", h.List)
		bankGroup.POST("", h.Create)
		bankGroup.GET("/:bankId", h.Detail)
		bankGroup.GET("/:bankId/practice", h.Practice)
		bankGroup.POST("/:bankId/practice/reset", h.ResetPractice)
		bankGroup.POST("/:bankId/questions", h.CreateQuestion)
		bankGroup.POST("/:bankId/questions/import", h.ImportQuestions)
		bankGroup.POST("/:bankId/questions/:questionId/submit", h.SubmitQuestion)
		bankGroup.DELETE("/:bankId", h.DeleteBank)
	}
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

func (h *BankHandler) SubmitQuestion(c *gin.Context) {
	userID := c.GetInt64("userID")
	bankID, _ := strconv.ParseInt(c.Param("bankId"), 10, 64)
	questionID, _ := strconv.ParseInt(c.Param("questionId"), 10, 64)

	var req dto.SubmitQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.bankService.SubmitQuestion(userID, bankID, questionID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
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
