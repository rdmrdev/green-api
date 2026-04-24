package handlers

import (
	"context"
	"green-api-test/internal/api"
	appErrors "green-api-test/internal/errors"
	"green-api-test/internal/models"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	apiClient api.GreenAPIClient
	logger    *zap.Logger
}

func NewHandler(client api.GreenAPIClient, logger *zap.Logger) *Handler {
	return &Handler{
		apiClient: client,
		logger:    logger,
	}
}

// setError is a helper to set error in gin context and log if it fails
func (h *Handler) setError(c *gin.Context, err error) {
	if e := c.Error(err); e != nil {
		h.logger.Warn("failed to add error to context", zap.Error(e))
	}
}

// bindJSON binds and validates JSON request
func (h *Handler) bindJSON(c *gin.Context, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		h.setError(c, appErrors.NewValidationError(err.Error()))
		return false
	}
	return true
}

// respondWithError logs error and sets it in context
func (h *Handler) respondWithError(c *gin.Context, operation string, err error, logFields ...zap.Field) {
	h.logger.Error(operation+" error", append(logFields, zap.Error(err))...)

	// Check if error is due to context deadline
	if c.Request.Context().Err() == context.DeadlineExceeded || err == context.DeadlineExceeded {
		h.setError(c, appErrors.NewTimeoutError("request timeout: "+operation, err))
		return
	}

	h.setError(c, appErrors.NewAPIError("failed to "+operation, err))
}

// GetSettings godoc
// @Summary      Получить настройки инстанса
// @Description  Получить настройки WhatsApp инстанса GREEN-API
// @Tags         settings
// @Accept       json
// @Produce      json
// @Param        request body object{idInstance=string,apiTokenInstance=string} true "Credentials"
// @Success      200  {object}  models.SettingsResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /getSettings [post]
func (h *Handler) GetSettings(c *gin.Context) {
	var req models.GetSettingsRequest
	if !h.bindJSON(c, &req) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()

	h.logger.Info("getSettings", zap.String("instance", req.IdInstance))

	result, err := h.apiClient.GetSettings(ctx, req.IdInstance, req.ApiToken)
	if err != nil {
		h.respondWithError(c, "get settings", err, zap.String("instance", req.IdInstance))
		return
	}

	c.JSON(200, result)
}

// GetStateInstance godoc
// @Summary      Получить статус инстанса
// @Description  Получить текущий статус WhatsApp инстанса GREEN-API
// @Tags         state
// @Accept       json
// @Produce      json
// @Param        request body object{idInstance=string,apiTokenInstance=string} true "Credentials"
// @Success      200  {object}  models.StateInstanceResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /getStateInstance [post]
func (h *Handler) GetStateInstance(c *gin.Context) {
	var req models.GetStateInstanceRequest
	if !h.bindJSON(c, &req) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()

	h.logger.Info("getStateInstance", zap.String("instance", req.IdInstance))

	result, err := h.apiClient.GetStateInstance(ctx, req.IdInstance, req.ApiToken)
	if err != nil {
		h.respondWithError(c, "get state", err, zap.String("instance", req.IdInstance))
		return
	}

	c.JSON(200, result)
}

// SendMessage godoc
// @Summary      Отправить текстовое сообщение
// @Description  Отправить текстовое сообщение в WhatsApp чат через GREEN-API
// @Tags         messages
// @Accept       json
// @Produce      json
// @Param        request body object{idInstance=string,apiTokenInstance=string,chatId=string,message=string} true "Message request"
// @Success      200  {object}  models.SendMessageResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /sendMessage [post]
func (h *Handler) SendMessage(c *gin.Context) {
	var req models.SendMessageRequest
	if !h.bindJSON(c, &req) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()

	h.logger.Info("sendMessage", zap.String("instance", req.IdInstance), zap.String("chatId", req.ChatId))

	result, err := h.apiClient.SendMessage(ctx, req.IdInstance, req.ApiToken, req.ChatId, req.Message)
	if err != nil {
		h.respondWithError(c, "send message", err, zap.String("instance", req.IdInstance), zap.String("chatId", req.ChatId))
		return
	}

	c.JSON(200, result)
}

// SendFileByUrl godoc
// @Summary      Отправить файл по URL
// @Description  Отправить файл по URL в WhatsApp чат через GREEN-API
// @Tags         files
// @Accept       json
// @Produce      json
// @Param        request body object{idInstance=string,apiTokenInstance=string,chatId=string,urlFile=string,fileName=string} true "File request"
// @Success      200  {object}  models.SendFileResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /sendFileByUrl [post]
func (h *Handler) SendFileByUrl(c *gin.Context) {
	var req models.SendFileRequest
	if !h.bindJSON(c, &req) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()

	fileName := h.extractFileName(req.UrlFile)

	h.logger.Info("sendFileByUrl", zap.String("instance", req.IdInstance), zap.String("chatId", req.ChatId), zap.String("fileName", fileName))

	result, err := h.apiClient.SendFileByUrl(ctx, req.IdInstance, req.ApiToken, req.ChatId, req.UrlFile, fileName)
	if err != nil {
		h.respondWithError(c, "send file", err, zap.String("instance", req.IdInstance), zap.String("chatId", req.ChatId))
		return
	}

	c.JSON(200, result)
}

// extractFileName extracts filename from URL if not provided
func (h *Handler) extractFileName(urlFile string) string {

	urlPath := strings.Split(urlFile, "?")[0]
	fileName := path.Base(urlPath)

	if fileName == "" || fileName == "." || fileName == "/" {
		return "file"
	}

	return fileName
}
