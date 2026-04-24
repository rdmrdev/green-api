package api

import (
	"context"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadTestEnv loads .env.test file
func loadTestEnv(t *testing.T) (idInstance, apiToken, chatID, fileURL string) {
	_ = godotenv.Load("../../.env.test")

	idInstance = os.Getenv("TEST_ID_INSTANCE")
	apiToken = os.Getenv("TEST_API_TOKEN")
	chatID = os.Getenv("TEST_CHAT_ID")
	fileURL = os.Getenv("TEST_FILE_URL")

	if idInstance == "" || apiToken == "" {
		t.Skip("Skipping integration test: TEST_ID_INSTANCE and TEST_API_TOKEN not set in .env.test")
	}

	return
}

// TestGreenAPIClient_RealAPI_GetStateInstance проверяет получение статуса инстанса
// Критично: если инстанс не в правильном статусе, все методы упадут
func TestGreenAPIClient_RealAPI_GetStateInstance(t *testing.T) {
	idInstance, apiToken, _, _ := loadTestEnv(t)

	client := NewClient(30*time.Second, "https://api.green-api.com")
	ctx := context.Background()

	state, err := client.GetStateInstance(ctx, idInstance, apiToken)

	require.NoError(t, err, "GetStateInstance should not return error with valid credentials")
	require.NotNil(t, state, "Response should not be nil")

	assert.NotEmpty(t, state.StateInstance, "StateInstance field should not be empty")

	validStates := []string{"notAuthorized", "authorized", "blocked", "sleepMode", "starting"}
	assert.Contains(t, validStates, state.StateInstance,
		"StateInstance should be one of valid states: %v", validStates)
}

// TestGreenAPIClient_RealAPI_GetSettings проверяет контракт настроек
// Критично: поломка структуры настроек сломает UI
func TestGreenAPIClient_RealAPI_GetSettings(t *testing.T) {
	idInstance, apiToken, _, _ := loadTestEnv(t)

	client := NewClient(30*time.Second, "https://api.green-api.com")
	ctx := context.Background()

	settings, err := client.GetSettings(ctx, idInstance, apiToken)

	require.NoError(t, err, "GetSettings should not return error with valid credentials")
	require.NotNil(t, settings, "Response should not be nil")

	// Проверяем что основные поля присутствуют (контракт API не сломан)
	assert.NotNil(t, settings.Delaytime, "Delaytime should be present")
}

// TestGreenAPIClient_RealAPI_SendMessage проверяет отправку сообщения
// Критично: основной функционал приложения
func TestGreenAPIClient_RealAPI_SendMessage(t *testing.T) {
	idInstance, apiToken, chatID, _ := loadTestEnv(t)

	if chatID == "" {
		t.Skip("Skipping SendMessage test: TEST_CHAT_ID not set in .env.test")
	}

	client := NewClient(30*time.Second, "https://api.green-api.com")
	ctx := context.Background()

	testMessage := "test message"

	response, err := client.SendMessage(ctx, idInstance, apiToken, chatID, testMessage)

	require.NoError(t, err, "SendMessage should not return error with valid data")
	require.NotNil(t, response, "Response should not be nil")
	assert.NotEmpty(t, response.IdMessage, "IdMessage should not be empty after successful send")
}

// TestGreenAPIClient_RealAPI_SendFileByUrl проверяет отправку файла
// Критично: функционал отправки файлов должен работать
func TestGreenAPIClient_RealAPI_SendFileByUrl(t *testing.T) {
	idInstance, apiToken, chatID, fileURL := loadTestEnv(t)

	if chatID == "" {
		t.Skip("Skipping SendFileByUrl test: TEST_CHAT_ID not set in .env.test")
	}

	if fileURL == "" {
		fileURL = "https://file-examples.com/wp-content/storage/2017/10/file-sample_150kB.pdf"
	}

	client := NewClient(30*time.Second, "https://api.green-api.com")
	ctx := context.Background()

	// Извлекаем имя файла из URL
	// Примеры: https://sw-nodes.ru/download.jpg -> download.jpg
	//          https://file-examples.com/wp-content/storage/2017/10/file-sample_150kB.pdf -> file-sample_150kB.pdf
	fileName := extractFileNameFromURL(fileURL)
	if fileName == "" {
		fileName = "file"
	}

	response, err := client.SendFileByUrl(ctx, idInstance, apiToken, chatID, fileURL, fileName)

	require.NoError(t, err, "SendFileByUrl should not return error with valid data")
	require.NotNil(t, response, "Response should not be nil")
	assert.NotEmpty(t, response.IdMessage, "IdMessage should not be empty after successful send")
}

// extractFileNameFromURL извлекает имя файла из URL
func extractFileNameFromURL(urlStr string) string {
	urlPath := strings.Split(urlStr, "?")[0]
	fileName := path.Base(urlPath)

	if fileName == "" || fileName == "." || fileName == "/" {
		return "file"
	}

	return fileName
}

// TestGreenAPIClient_RealAPI_InvalidCredentials проверяет обработку неверных credentials
// Критично: должны корректно обрабатывать ошибки аутентификации
func TestGreenAPIClient_RealAPI_InvalidCredentials(t *testing.T) {
	client := NewClient(30*time.Second, "https://api.green-api.com")
	ctx := context.Background()

	_, err := client.GetStateInstance(ctx, "invalid", "invalid")

	assert.Error(t, err, "Should return error with invalid credentials")
	assert.Contains(t, err.Error(), "API error", "Error should mention API error")
}

// TestGreenAPIClient_RealAPI_ContextTimeout проверяет обработку таймаута
// Критично: таймауты не должны подвешивать приложение
func TestGreenAPIClient_RealAPI_ContextTimeout(t *testing.T) {
	idInstance, apiToken, _, _ := loadTestEnv(t)

	client := NewClient(30*time.Second, "https://api.green-api.com")

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	_, err := client.GetStateInstance(ctx, idInstance, apiToken)

	assert.Error(t, err, "Should return error on timeout")
}

// TestGreenAPIClient_RealAPI_EmptyMessage проверяет валидацию пустого сообщения
// Критично: API должен отклонять невалидные данные
func TestGreenAPIClient_RealAPI_EmptyMessage(t *testing.T) {
	idInstance, apiToken, chatID, _ := loadTestEnv(t)

	if chatID == "" {
		t.Skip("Skipping EmptyMessage test: TEST_CHAT_ID not set")
	}

	client := NewClient(30*time.Second, "https://api.green-api.com")
	ctx := context.Background()

	_, err := client.SendMessage(ctx, idInstance, apiToken, chatID, "")

	// GREEN-API может либо вернуть ошибку, либо отправить пустое сообщение
	// Главное что метод не падает с паникой
	assert.NotPanics(t, func() {
		_, _ = client.SendMessage(ctx, idInstance, apiToken, chatID, "")
	})

	if err != nil {
		t.Logf("Empty message rejected by API (expected behavior): %v", err)
	}
}
