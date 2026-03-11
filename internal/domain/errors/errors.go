package errors

import "fmt"

type DomainError struct {
	Code       string
	Message    string
	HTTPStatus int
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func NewDomainError(code, message string, httpStatus int) *DomainError {
	return &DomainError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
	}
}

var (
	ErrClientNotFound             = NewDomainError("CLIENT_NOT_FOUND", "client not found", 404)
	ErrPhoneAlreadyExists         = NewDomainError("PHONE_ALREADY_EXISTS", "phone number is already registered", 409)
	ErrClientNotVerified          = NewDomainError("CLIENT_NOT_VERIFIED", "client whatsapp not verified", 422)
	ErrOrderNotFound              = NewDomainError("ORDER_NOT_FOUND", "order not found", 404)
	ErrResultNotFound             = NewDomainError("RESULT_NOT_FOUND", "result not found", 404)
	ErrDownloadNotFound           = NewDomainError("DOWNLOAD_NOT_FOUND", "download not found", 404)
	ErrResultNotInDraft           = NewDomainError("RESULT_NOT_DRAFT", "result is not in draft status", 422)
	ErrCannotVerifyOwnResult      = NewDomainError("CANNOT_VERIFY_OWN", "cannot verify your own result", 403)
	ErrResultNotVerified          = NewDomainError("RESULT_NOT_VERIFIED", "result must be verified first", 422)
	ErrDownloadLinkExpired        = NewDomainError("LINK_EXPIRED", "download link has expired", 410)
	ErrDownloadAlreadyUsed        = NewDomainError("LINK_USED", "download link already used", 410)
	ErrCodeExpired                = NewDomainError("CODE_EXPIRED", "verification code expired", 410)
	ErrInvalidCode                = NewDomainError("INVALID_CODE", "invalid verification code", 401)
	ErrMaxAttemptsExceeded        = NewDomainError("MAX_ATTEMPTS", "max verification attempts exceeded", 429)
	ErrDuplicateChecksum          = NewDomainError("DUPLICATE_FILE", "this file has already been uploaded", 409)
	ErrInvalidPDF                 = NewDomainError("INVALID_PDF", "file is not a valid PDF", 400)
	ErrFileTooLarge               = NewDomainError("FILE_TOO_LARGE", "file exceeds 10MB limit", 413)
	ErrConfirmationMismatch       = NewDomainError("CONFIRMATION_MISMATCH", "confirmation data does not match", 422)
	ErrInvalidCredentials         = NewDomainError("INVALID_CREDENTIALS", "invalid email or password", 401)
	ErrUserNotActive              = NewDomainError("USER_NOT_ACTIVE", "user account is not active", 403)
	ErrAdminUserNotFound          = NewDomainError("ADMIN_USER_NOT_FOUND", "admin user not found", 404)
	ErrEmailAlreadyExists         = NewDomainError("EMAIL_ALREADY_EXISTS", "email is already registered", 409)
	ErrRegistrationDisabled       = NewDomainError("REGISTRATION_DISABLED", "registration is disabled after the initial bootstrap user", 403)
	ErrCatalogNotFound            = NewDomainError("CATALOG_NOT_FOUND", "service catalog item not found", 404)
	ErrTokenExpired               = NewDomainError("TOKEN_EXPIRED", "token has expired", 401)
	ErrTokenInvalid               = NewDomainError("TOKEN_INVALID", "token is invalid", 401)
	ErrWhatsAppMessageNotFound    = NewDomainError("WA_MESSAGE_NOT_FOUND", "whatsapp message not found", 404)
	ErrWhatsAppNotVerified        = NewDomainError("WHATSAPP_NOT_VERIFIED", "client has not opted in to whatsapp", 422)
	ErrWhatsAppDailyLimitExceeded = NewDomainError("WHATSAPP_DAILY_LIMIT_EXCEEDED", "twilio daily whatsapp message limit exceeded", 429)
	ErrWhatsAppSandboxNotJoined   = NewDomainError("WHATSAPP_SANDBOX_NOT_JOINED", "destination phone number has not joined the twilio whatsapp sandbox", 422)
	ErrWhatsAppProviderError      = NewDomainError("WHATSAPP_PROVIDER_ERROR", "whatsapp provider request failed", 502)
)
