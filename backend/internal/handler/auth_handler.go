package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Shivraj1712/Lattice.git/internal/config"
	"github.com/Shivraj1712/Lattice.git/internal/service"
	"github.com/Shivraj1712/Lattice.git/internal/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/shareed2k/goth_fiber/v2"
)

type AuthHandler struct {
	service  service.AuthServiceInterface
	validate *validator.Validate
	cfg      *config.Config
}

func NewAuthHandler(service service.AuthServiceInterface, Validate *validator.Validate, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		service:  service,
		validate: Validate,
		cfg:      cfg,
	}
}

func (h *AuthHandler) Signup(c fiber.Ctx) error {
	var req validator.SignUpRequest
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Enter values for all fields")
	}
	if err := h.validate.ValidateStruct(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid Inputs! Enter valid inputs")
	}
	accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, err := h.service.Signup(c.Context(), req.Email, req.Password, strings.Trim(req.Name, " "))
	if err != nil {
		return err
	}
	sameSite := "Lax"
	if h.cfg.AppEnv == "PRODUCTION" {
		sameSite = "None"
	}
	c.Cookie(&fiber.Cookie{
		Name:     "lattice_access_token",
		Value:    accessToken,
		Expires:  accessExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	c.Cookie(&fiber.Cookie{

		Name:     "lattice_refresh_token",
		Value:    refreshToken,
		Expires:  refreshExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success":    true,
		"message":    "User Sign Up Successful!",
		"request_id": requestid.FromContext(c),
	})
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req validator.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Enter values for all fields")
	}
	if err := h.validate.ValidateStruct(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid Inputs! Enter valid inputs")
	}
	accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, err := h.service.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return err
	}
	sameSite := "Lax"
	if h.cfg.AppEnv == "PRODUCTION" {
		sameSite = "None"
	}
	c.Cookie(&fiber.Cookie{
		Name:     "lattice_access_token",
		Value:    accessToken,
		Expires:  accessExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	c.Cookie(&fiber.Cookie{

		Name:     "lattice_refresh_token",
		Value:    refreshToken,
		Expires:  refreshExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":    true,
		"message":    "User Login Successful!",
		"request_id": requestid.FromContext(c),
	})
}

func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	refreshToken := c.Cookies("lattice_refresh_token", "")
	if refreshToken == "" {
		return fiber.ErrUnauthorized
	}
	accessToken, accessExpiresAt, err := h.service.Refresh(c.Context(), refreshToken)
	if err != nil {
		return err
	}

	sameSite := "Lax"
	if h.cfg.AppEnv == "PRODUCTION" {
		sameSite = "None"
	}
	c.Cookie(&fiber.Cookie{
		Name:     "lattice_access_token",
		Value:    accessToken,
		Expires:  accessExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":    true,
		"message":    "Token refreshed successfully!",
		"request_id": requestid.FromContext(c),
	})

}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	if refreshToken := c.Cookies("lattice_refresh_token", ""); refreshToken != "" {
		if err := h.service.Logout(c.Context(), refreshToken); err != nil && !errors.Is(err, fiber.ErrNotFound) {
			return err
		}
	}

	sameSite := "Lax"
	if h.cfg.AppEnv == "PRODUCTION" {
		sameSite = "None"
	}
	c.Cookie(&fiber.Cookie{
		Name:     "lattice_access_token",
		Value:    "",
		MaxAge:   -1,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	c.Cookie(&fiber.Cookie{

		Name:     "lattice_refresh_token",
		Value:    "",
		MaxAge:   -1,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":    true,
		"message":    "User logged out successfully!",
		"request_id": requestid.FromContext(c),
	})
}

func (h *AuthHandler) OAuthBegin(c fiber.Ctx) error {
	if c.Query("state") != "" {
		return fiber.ErrBadRequest
	}
	return goth_fiber.BeginAuthHandler(c)
}

func (h *AuthHandler) OAuthCallback(c fiber.Ctx) error {
	user, err := goth_fiber.CompleteUserAuth(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "OAuth authentication failed")
	}

	accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, err := h.service.OAuthLogin(c.Context(), "google", user.UserID, user.Email, user.Name, user.AvatarURL)
	if err != nil {
		return err
	}
	sameSite := "Lax"
	if h.cfg.AppEnv == "PRODUCTION" {
		sameSite = "None"
	}
	c.Cookie(&fiber.Cookie{
		Name:     "lattice_access_token",
		Value:    accessToken,
		Expires:  accessExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	c.Cookie(&fiber.Cookie{

		Name:     "lattice_refresh_token",
		Value:    refreshToken,
		Expires:  refreshExpiresAt,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.AppEnv == "PRODUCTION",
		SameSite: sameSite,
	})
	return c.Redirect().To(h.cfg.HTTP.HTTPFrontendOrigin)
}
