package http

import (
	"errors"
	"reflect"
	"strconv"

	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/internal/usecase"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"
	"github.com/choiruladamm/go-clean-arch/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type BookmarkHandler struct {
	bookmarkUseCase usecase.BookmarkUseCase
	validate       *validator.Validate
}

func NewBookmarkHandler(bookmarkUseCase usecase.BookmarkUseCase) *BookmarkHandler {
	return &BookmarkHandler{
		bookmarkUseCase: bookmarkUseCase,
		validate:        validator.New(),
	}
}

func (h *BookmarkHandler) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	var req model.CreateBookmarkRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return h.validationError(c, err)
	}

	result, err := h.bookmarkUseCase.Create(userID, &req)
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.Created(c, result)
}

func (h *BookmarkHandler) List(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	query := c.Query("q", "")
	tag := c.Query("tag", "")

	result, err := h.bookmarkUseCase.List(userID, page, limit, query, tag)
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.OK(c, result)
}

func (h *BookmarkHandler) GetByID(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	bookmarkID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid bookmark id")
	}

	result, err := h.bookmarkUseCase.GetByID(userID, uint(bookmarkID))
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.OK(c, result)
}

func (h *BookmarkHandler) Update(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	bookmarkID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid bookmark id")
	}

	var req model.UpdateBookmarkRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return h.validationError(c, err)
	}

	result, err := h.bookmarkUseCase.Update(userID, uint(bookmarkID), &req)
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.OK(c, result)
}

func (h *BookmarkHandler) Delete(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	bookmarkID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid bookmark id")
	}

	if err := h.bookmarkUseCase.Delete(userID, uint(bookmarkID)); err != nil {
		return h.handleUseCaseError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *BookmarkHandler) validationError(c *fiber.Ctx, err error) error {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		details := make([]map[string]string, len(ve))
		for i, fe := range ve {
			details[i] = map[string]string{
				"field":   fe.Field(),
				"message": h.getValidationMessage(fe),
			}
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "VALIDATION_ERROR",
				"message": "Validation failed",
				"details": details,
			},
		})
	}
	return response.BadRequest(c, "validation failed")
}

func (h *BookmarkHandler) getValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "url":
		return "must be a valid URL"
	case "min":
		if fe.Type().Kind() == reflect.String {
			return "is too short"
		}
		return "is too small"
	case "max":
		if fe.Type().Kind() == reflect.String {
			return "is too long"
		}
		return "is too large"
	default:
		return "is invalid"
	}
}

func (h *BookmarkHandler) handleUseCaseError(c *fiber.Ctx, err error) error {
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		status := fiber.StatusInternalServerError
		switch appErr.Code {
		case errs.CodeNotFound:
			status = fiber.StatusNotFound
		case errs.CodeUnauthorized:
			status = fiber.StatusUnauthorized
		case errs.CodeForbidden:
			status = fiber.StatusForbidden
		case errs.CodeConflict:
			status = fiber.StatusConflict
		case errs.CodeBadRequest:
			status = fiber.StatusBadRequest
		}
		return response.Error(c, status, string(appErr.Code), appErr.Message)
	}
	return response.InternalServerError(c, "internal server error")
}
