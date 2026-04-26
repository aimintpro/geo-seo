package handler

import (
	"net/http"

	"blog-api/internal/auth"
	"blog-api/internal/dto"
	"blog-api/internal/model"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userRepo *repository.UserRepository
	authSvc  *auth.AuthService
}

func NewAuthHandler(userRepo *repository.UserRepository, authSvc *auth.AuthService) *AuthHandler {
	return &AuthHandler{
		userRepo: userRepo,
		authSvc:  authSvc,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	existingUser, _ := h.userRepo.FindByUsername(req.Username)
	if existingUser != nil {
		c.JSON(http.StatusConflict, dto.Response{
			Code:    409,
			Message: "Username already exists",
		})
		return
	}

	existingEmail, _ := h.userRepo.FindByEmail(req.Email)
	if existingEmail != nil {
		c.JSON(http.StatusConflict, dto.Response{
			Code:    409,
			Message: "Email already registered",
		})
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to hash password",
		})
		return
	}

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		Nickname: nickname,
		Role:     "user",
		Status:   "active",
	}

	if err := h.userRepo.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to create user",
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Code:    201,
		Message: "User registered successfully",
		Data: dto.UserDTO{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Nickname: user.Nickname,
			Role:     user.Role,
			Status:   user.Status,
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	user, err := h.userRepo.FindByUsername(req.Username)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Invalid username or password",
		})
		return
	}

	if !auth.CheckPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Invalid username or password",
		})
		return
	}

	if user.Status != "active" {
		c.JSON(http.StatusForbidden, dto.Response{
			Code:    403,
			Message: "Account is disabled",
		})
		return
	}

	accessToken, err := h.authSvc.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to generate token",
		})
		return
	}

	refreshToken, err := h.authSvc.GenerateRefreshToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to generate refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Login successful",
		Data: dto.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    24 * 7 * 3600,
			User: dto.UserDTO{
				ID:       user.ID,
				Username: user.Username,
				Email:    user.Email,
				Nickname: user.Nickname,
				Avatar:   user.Avatar,
				Role:     user.Role,
				Status:   user.Status,
			},
		},
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request",
		})
		return
	}

	userID, err := h.authSvc.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Invalid refresh token",
		})
		return
	}

	user, _ := h.userRepo.FindByID(userID)
	if user == nil {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "User not found",
		})
		return
	}

	accessToken, _ := h.authSvc.GenerateToken(user.ID, user.Username, user.Role)
	refreshToken, _ := h.authSvc.GenerateRefreshToken(user.ID)

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Token refreshed",
		Data: dto.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    24 * 7 * 3600,
		},
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	user, _ := h.userRepo.FindByID(userID.(uint))
	if user == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.UserDTO{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Role:     user.Role,
			Status:   user.Status,
		},
	})
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request",
		})
		return
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	if len(updates) > 0 {
		h.userRepo.Update(userID.(uint), updates)
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Profile updated successfully",
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request",
		})
		return
	}

	user, _ := h.userRepo.FindByID(userID.(uint))
	if user == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "User not found",
		})
		return
	}

	if !auth.CheckPassword(req.OldPassword, user.Password) {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Incorrect old password",
		})
		return
	}

	hashedPassword, _ := auth.HashPassword(req.NewPassword)
	h.userRepo.UpdatePassword(userID.(uint), hashedPassword)

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Password changed successfully",
	})
}