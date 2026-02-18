package handlers

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github/be2bag/leave-management-system/internal/adapters/dto"
	"github/be2bag/leave-management-system/internal/core/domain"
	"github/be2bag/leave-management-system/internal/core/ports"
	"github/be2bag/leave-management-system/pkg/validator"
)

type AuthHandler struct {
	authService ports.AuthService
	validator   *validator.Validator
}

func NewAuthHandler(authService ports.AuthService, v *validator.Validator) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   v,
	}
}

// Register godoc
//
//	@Summary		Register a new user
//	@Description	Create a new account with username, password and confirmPassword
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.RegisterRequest				true	"Register payload"
//	@Success		201		{object}	dto.RegisterResponse			"Account created"
//	@Failure		400		{object}	dto.ValidationErrorResponse		"Validation error or password mismatch"
//	@Failure		409		{object}	dto.ErrorResponse				"Username already exists"
//	@Failure		500		{object}	dto.ErrorResponse				"Internal server error"
//	@Router			/api/v1/auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Message: "invalid request body",
		})
	}

	if fieldErrs := h.validator.ValidateStruct(&req); fieldErrs != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ValidationErrorResponse{
			Message: "validation failed",
			Errors:  fieldErrs,
		})
	}

	user, err := h.authService.Register(c.Context(), req.Username, req.Password, req.ConfirmPassword)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPasswordMismatch):
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Message: err.Error()})
		case errors.Is(err, domain.ErrUserAlreadyExists):
			return c.Status(fiber.StatusConflict).JSON(dto.ErrorResponse{Message: err.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
				Message: "internal server error",
			})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(dto.RegisterResponse{
		Message: "registration successful",
		User: dto.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
		},
	})
}

// Login godoc
//
//	@Summary		Login
//	@Description	Authenticate with username and password, receive a JWT token
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.LoginRequest	true	"Login payload"
//	@Success		200		{object}	dto.AuthResponse	"JWT token"
//	@Failure		400		{object}	dto.ValidationErrorResponse	"Validation error"
//	@Failure		401		{object}	dto.ErrorResponse			"Invalid credentials"
//	@Failure		500		{object}	dto.ErrorResponse			"Internal server error"
//	@Router			/api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Message: "invalid request body",
		})
	}

	if fieldErrs := h.validator.ValidateStruct(&req); fieldErrs != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ValidationErrorResponse{
			Message: "validation failed",
			Errors:  fieldErrs,
		})
	}

	token, err := h.authService.Login(c.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Message: err.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
				Message: "internal server error",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(dto.AuthResponse{Token: token})
}

// Me godoc
//
//	@Summary		Get current user
//	@Description	Return the authenticated user's info from JWT claims
//	@Tags			auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	dto.MeResponse		"Current user"
//	@Failure		401	{object}	dto.ErrorResponse	"Unauthorized"
//	@Router			/api/v1/auth/me [get]
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{
			Message: "unauthorized",
		})
	}

	id, _ := claims["sub"].(string)
	username, _ := claims["username"].(string)

	return c.Status(fiber.StatusOK).JSON(dto.MeResponse{
		ID:       id,
		Username: username,
	})
}
