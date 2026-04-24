package api

import (
	"context"
	"green-api-test/internal/models"
)

type GreenAPIClient interface {
	GetSettings(ctx context.Context, idInstance, apiToken string) (*models.SettingsResponse, error)
	GetStateInstance(ctx context.Context, idInstance, apiToken string) (*models.StateInstanceResponse, error)
	SendMessage(ctx context.Context, idInstance, apiToken, chatId, message string) (*models.SendMessageResponse, error)
	SendFileByUrl(ctx context.Context, idInstance, apiToken, chatId, urlFile, fileName string) (*models.SendFileResponse, error)
}
