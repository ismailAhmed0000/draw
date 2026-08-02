package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ismailahmed/daily-doodle-backend/internal/middleware"
	"github.com/ismailahmed/daily-doodle-backend/internal/service"
	"github.com/ismailahmed/daily-doodle-backend/internal/validation"
)

type AuthHandler struct {
	svc AuthServicer
}

func NewAuthHandler(svc AuthServicer) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Timezone  string `json:"timezone"`
	CreatedAt string `json:"created_at"`
}

type authResponse struct {
	User         userResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int64        `json:"expires_in"`
}

func toUserResponse(p service.UserProfile) userResponse {
	return userResponse{
		ID:        p.ID.String(),
		Email:     p.Email,
		Timezone:  p.Timezone,
		CreatedAt: p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func toAuthResponse(r service.AuthResult) authResponse {
	return authResponse{
		User:         toUserResponse(r.User),
		AccessToken:  r.AccessToken,
		RefreshToken: r.RefreshToken,
		ExpiresIn:    r.ExpiresIn,
	}
}

type signupRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Timezone string `json:"timezone" validate:"omitempty,iana_tz"`
}

func (h *AuthHandler) SignUp(c *fiber.Ctx) error {
	var req signupRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_body", "Request body is not valid JSON.")
	}
	if err := validation.Struct(req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "validation_error", err.Error())
	}

	result, err := h.svc.SignUp(c.Context(), req.Email, req.Password, req.Timezone)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(toAuthResponse(result))
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_body", "Request body is not valid JSON.")
	}
	if err := validation.Struct(req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "validation_error", err.Error())
	}

	result, err := h.svc.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return err
	}
	return c.JSON(toAuthResponse(result))
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_body", "Request body is not valid JSON.")
	}
	if err := validation.Struct(req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "validation_error", err.Error())
	}

	result, err := h.svc.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return err
	}
	return c.JSON(toAuthResponse(result))
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_body", "Request body is not valid JSON.")
	}
	if err := validation.Struct(req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "validation_error", err.Error())
	}

	if err := h.svc.Logout(c.Context(), req.RefreshToken); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AuthHandler) LogoutAll(c *fiber.Ctx) error {
	if err := h.svc.LogoutAll(c.Context(), middleware.UserID(c)); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	profile, err := h.svc.GetProfile(c.Context(), middleware.UserID(c))
	if err != nil {
		return err
	}
	return c.JSON(toUserResponse(profile))
}

type updateMeRequest struct {
	Timezone string `json:"timezone" validate:"required,iana_tz"`
}

func (h *AuthHandler) UpdateMe(c *fiber.Ctx) error {
	var req updateMeRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_body", "Request body is not valid JSON.")
	}
	if err := validation.Struct(req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "validation_error", err.Error())
	}

	profile, err := h.svc.UpdateTimezone(c.Context(), middleware.UserID(c), req.Timezone)
	if err != nil {
		return err
	}
	return c.JSON(toUserResponse(profile))
}
