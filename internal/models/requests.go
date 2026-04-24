package models

type AuthCredentials struct {
	IdInstance string `json:"idInstance" binding:"required" validate:"required,min=1"`
	ApiToken   string `json:"apiTokenInstance" binding:"required" validate:"required,min=1"`
}

type GetSettingsRequest struct {
	AuthCredentials
}

type GetStateInstanceRequest struct {
	AuthCredentials
}

type SendMessageRequest struct {
	AuthCredentials
	ChatId  string `json:"chatId" binding:"required" validate:"required,min=1"`
	Message string `json:"message" binding:"required" validate:"required,min=1,max=4096"`
}

type SendFileRequest struct {
	AuthCredentials
	ChatId  string `json:"chatId" binding:"required" validate:"required,min=1"`
	UrlFile string `json:"urlFile" binding:"required" validate:"required,url"`
}
