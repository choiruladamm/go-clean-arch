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

type TagHandler struct {
	tagUseCase usecase.TagUseCase
	validate   *validator.Validate
}

func NewTagHandler(tagUseCase usecase.TagUseCase) *TagHandler {
	return &TagHandler{
		tagUseCase: tagUseCase,
		validate:   validator.New(),
	}
}

func (h *TagHandler) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	var req model.CreateTagRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return h.validationError(c, err)
	}

	result, err := h.tagUseCase.Create(userID, &req)
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.Created(c, result)
}

func (h *TagHandler) List(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	result, err := h.tagUseCase.List(userID)
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.OK(c, result)
}

func (h *TagHandler) Update(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	tagID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid tag id")
	}

	var req model.UpdateTagRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return h.validationError(c, err)
	}

	result, err := h.tagUseCase.Update(userID, uint(tagID), &req)
	if err != nil {
		return h.handleUseCaseError(c, err)
	}

	return response.OK(c, result)
}

func (h *TagHandler) Delete(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	tagID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid tag id")
	}

	if err := h.tagUseCase.Delete(userID, uint(tagID)); err != nil {
		return h.handleUseCaseError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *TagHandler) validationError(c *fiber.Ctx, err error) error {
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

func (h *TagHandler) getValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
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

func (h *TagHandler) handleUseCaseError(c *fiber.Ctx, err error) error {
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
