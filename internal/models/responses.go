package models

// SettingsResponse represents the response from getSettings API
type SettingsResponse struct {
	WebhookUrl                string `json:"webhookUrl"`
	WebhookUrlToken           string `json:"webhookUrlToken"`
	Delaytime                 int    `json:"delaytime"`
	MarkIncomingAsRead        string `json:"markIncomingMessagesReaded"`
	MarkIncomingAsReadOn      string `json:"markIncomingMessagesReadedOnReply"`
	SharedSession             string `json:"sharedSession"`
	OutgoingWebhook           string `json:"outgoingWebhook"`
	OutgoingMessageWebhook    string `json:"outgoingMessageWebhook"`
	OutgoingAPIMessageWebhook string `json:"outgoingAPIMessageWebhook"`
	IncomingWebhook           string `json:"incomingWebhook"`
	DeviceWebhook             string `json:"deviceWebhook"`
	StatusInstanceWebhook     string `json:"statusInstanceWebhook"`
	StateWebhook              string `json:"stateWebhook"`
	EnableMessagesHistory     string `json:"enableMessagesHistory"`
	KeepOnlineStatus          string `json:"keepOnlineStatus"`
	PollMessageWebhook        string `json:"pollMessageWebhook"`
}

// StateInstanceResponse represents the response from getStateInstance API
type StateInstanceResponse struct {
	StateInstance string `json:"stateInstance"`
}

// SendMessageResponse represents the response from sendMessage API
type SendMessageResponse struct {
	IdMessage string `json:"idMessage"`
}

// SendFileResponse represents the response from sendFileByUrl API
type SendFileResponse struct {
	IdMessage string `json:"idMessage"`
}

// ErrorResponse represents error response from GREEN-API
type ErrorResponse struct {
	Error string `json:"error"`
}
