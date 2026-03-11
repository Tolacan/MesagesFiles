package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime/multipart"

	"github.com/gofiber/fiber/v2"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

const maxResultPDFSize = 10 * 1024 * 1024

type ResultHandler struct {
	resultService *services.ResultService
}

func NewResultHandler(resultService *services.ResultService) *ResultHandler {
	return &ResultHandler{resultService: resultService}
}

func (h *ResultHandler) Upload(c *fiber.Ctx) error {
	orderID, err := parseOrderScopedUUID(c.FormValue("order_id"), "order_id")
	if err != nil {
		return err
	}

	fileHeader, err := c.FormFile("pdf")
	if err != nil {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "pdf file is required", fiber.StatusBadRequest)
	}

	fileBytes, checksum, err := readAndValidatePDF(fileHeader)
	if err != nil {
		return err
	}

	userID, err := authenticatedUserID(c)
	if err != nil {
		return err
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	result, err := h.resultService.Upload(c.UserContext(), services.UploadResultInput{
		OrderID:      orderID,
		UploadedBy:   userID,
		FileBytes:    fileBytes,
		FileChecksum: checksum,
		Actor:        actor,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.ResultResponse]{
		Success:   true,
		Data:      toResultResponse(result),
		RequestID: requestIDFromContext(c),
	})
}

func (h *ResultHandler) List(c *fiber.Ctx) error {
	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		return err
	}

	perPage, err := parsePositiveIntQuery(c, "per_page", 20)
	if err != nil {
		return err
	}

	results, total, err := h.resultService.List(c.UserContext(), services.ListResultsInput{
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		return err
	}

	data := make([]responses.ResultResponse, 0, len(results))
	for _, result := range results {
		data = append(data, toResultResponse(result))
	}

	totalPages := 0
	if perPage > 0 && total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return c.JSON(responses.PaginatedResponse[responses.ResultResponse]{
		Success:    true,
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
		RequestID:  requestIDFromContext(c),
	})
}

func (h *ResultHandler) Verify(c *fiber.Ctx) error {
	resultID, err := parseOrderScopedUUID(c.Params("id"), "id")
	if err != nil {
		return err
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	result, err := h.resultService.Verify(c.UserContext(), resultID, actor)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.ResultResponse]{
		Success:   true,
		Data:      toResultResponse(result),
		RequestID: requestIDFromContext(c),
	})
}

func (h *ResultHandler) Publish(c *fiber.Ctx) error {
	resultID, err := parseOrderScopedUUID(c.Params("id"), "id")
	if err != nil {
		return err
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	result, err := h.resultService.Publish(c.UserContext(), resultID, actor)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.ResultResponse]{
		Success:   true,
		Data:      toResultResponse(result),
		RequestID: requestIDFromContext(c),
	})
}

func toResultResponse(result *services.ResultView) responses.ResultResponse {
	var downloadToken *string
	if result.DownloadToken != nil {
		value := result.DownloadToken.String()
		downloadToken = &value
	}

	var verifiedBy *string
	if result.VerifiedBy != nil {
		value := result.VerifiedBy.String()
		verifiedBy = &value
	}

	return responses.ResultResponse{
		ID:            result.ID.String(),
		OrderID:       result.OrderID.String(),
		ClientID:      result.ClientID.String(),
		UploadedBy:    result.UploadedBy.String(),
		DownloadToken: downloadToken,
		FilePath:      result.FilePath,
		FileChecksum:  result.FileChecksum,
		VerifiedBy:    verifiedBy,
		Status:        string(result.Status),
		UploadedAt:    result.UploadedAt,
		VerifiedAt:    result.VerifiedAt,
		PublishedAt:   result.PublishedAt,
		DeliveredAt:   result.DeliveredAt,
	}
}

func readAndValidatePDF(fileHeader *multipart.FileHeader) ([]byte, string, error) {
	if fileHeader.Size > maxResultPDFSize {
		return nil, "", domainerrors.ErrFileTooLarge
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxResultPDFSize+1))
	if err != nil {
		return nil, "", err
	}

	if len(data) > maxResultPDFSize {
		return nil, "", domainerrors.ErrFileTooLarge
	}

	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return nil, "", domainerrors.ErrInvalidPDF
	}

	checksum := sha256.Sum256(data)
	return data, hex.EncodeToString(checksum[:]), nil
}
