package http

import (
	"errors"

	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/internal/usecase"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"
	"github.com/choiruladamm/go-clean-arch/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	userUseCase usecase.UserUseCase
	jwtSecret   string
}

func NewUserHandler(userUseCase usecase.UserUseCase, jwtSecret string) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
		jwtSecret:   jwtSecret,
	}
}

func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		return response.BadRequest(c, "email, password, and name are required")
	}

	result, err := h.userUseCase.Register(&req)
	if err != nil {
		var appErr *errs.AppError
	if errors.As(err, &appErr) {
			return response.Error(c, fiber.StatusConflict, string(appErr.Code), appErr.Message)
		}
		return response.InternalServerError(c, "failed to register user")
	}

	return response.Created(c, result)
}

func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if req.Email == "" || req.Password == "" {
		return response.BadRequest(c, "email and password are required")
	}

	result, err := h.userUseCase.Login(&req)
	if err != nil {
		var appErr *errs.AppError
	if errors.As(err, &appErr) {
			return response.Error(c, fiber.StatusUnauthorized, string(appErr.Code), appErr.Message)
		}
		return response.InternalServerError(c, "failed to login")
	}

	return response.OK(c, result)
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok || userID == 0 {
		return response.Unauthorized(c, "invalid token")
	}

	result, err := h.userUseCase.GetProfile(userID)
	if err != nil {
		var appErr *errs.AppError
	if errors.As(err, &appErr) {
			return response.Error(c, fiber.StatusNotFound, string(appErr.Code), appErr.Message)
		}
		return response.InternalServerError(c, "failed to get profile")
	}

	return response.OK(c, result)
}