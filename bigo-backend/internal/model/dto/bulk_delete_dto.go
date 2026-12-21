package dto

type ConfirmBulkDeleteRequest struct {
	Confirm bool `json:"confirm" binding:"required"`
}

type BulkDeleteResultVO struct {
	DeletedCount int64 `json:"deletedCount"`
}
