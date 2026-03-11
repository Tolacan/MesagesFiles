package requests

type TwilioStatusWebhookRequest struct {
	MessageSID    string `form:"MessageSid" json:"MessageSid"`
	MessageStatus string `form:"MessageStatus" json:"MessageStatus"`
	ErrorCode     string `form:"ErrorCode" json:"ErrorCode"`
	ErrorMessage  string `form:"ErrorMessage" json:"ErrorMessage"`
}

type TwilioIncomingWebhookRequest struct {
	MessageSID string `form:"MessageSid" json:"MessageSid"`
	From       string `form:"From" json:"From"`
	Body       string `form:"Body" json:"Body"`
}
