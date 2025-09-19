package routes

import (
	"database/sql"
	"errors"
	"net/http"
	"rentx/models"
	"rentx/utils"

	"github.com/gin-gonic/gin"
)

func refreshTokenHandler(ctx *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.RefreshToken == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Refresh token required"})
		return
	}

	// Fetch refresh token record
	rt, err := models.GetRefreshToken(req.RefreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired refresh token"})
		return
	}

	// Fetch associated user
	user, err := models.GetUserByID(rt.UserId)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "User not found"})
		return
	}

	// Generate new access token
	token, err := utils.GenerateToken(user.Id, user.Email, user.Role)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token"})
		return
	}

	// Return full user info with tokens
	ctx.JSON(http.StatusOK, gin.H{
		"message":      "Authenticated successfully.",
		"id":           user.Id,
		"name":         user.Name,
		"email":        user.Email,
		"token":        token,
		"refreshToken": rt.Token,
		"role":         user.Role,
	})
}

func signupHandler(ctx *gin.Context) {
	var incomingUser models.User
	if err := ctx.ShouldBindJSON(&incomingUser); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to parse request data."})
		return
	}

	// Check if email already exists
	existingUser := &models.User{Email: incomingUser.Email}
	err := existingUser.LoadByEmail()
	if err == nil {
		ctx.JSON(http.StatusConflict, gin.H{"message": "Email already registered."})
		return
	}

	// Save new user
	if err := incomingUser.Save(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create user."})
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(incomingUser.Id, incomingUser.Email, incomingUser.Role)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token."})
		return
	}

	// Create and save refresh token
	refreshToken, err := models.NewRefreshToken(incomingUser.Id, 30)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create refresh token."})
		return
	}
	if err := refreshToken.Save(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save refresh token."})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":      "Signup successful.",
		"id":           incomingUser.Id,
		"name":         incomingUser.Name,
		"email":        incomingUser.Email,
		"token":        token,
		"refreshToken": refreshToken.Token,
		"role":         incomingUser.Role,
	})
}

func loginHandler(ctx *gin.Context) {
	var incomingUser models.User
	if err := ctx.ShouldBindJSON(&incomingUser); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to parse request data."})
		return
	}

	// Load existing user by email
	existingUser := &models.User{Email: incomingUser.Email}
	err := existingUser.LoadByEmail()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"message": "User not found."})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Database error."})
		}
		return
	}

	// Verify password
	if !utils.ComparePasswords(incomingUser.Password, existingUser.Password) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid credentials."})
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(existingUser.Id, existingUser.Email, existingUser.Role)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token."})
		return
	}

	// Create and save refresh token
	refreshToken, err := models.NewRefreshToken(existingUser.Id, 30)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create refresh token."})
		return
	}
	if err := refreshToken.Save(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save refresh token."})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":      "Login successful.",
		"id":           existingUser.Id,
		"name":         existingUser.Name,
		"email":        existingUser.Email,
		"token":        token,
		"refreshToken": refreshToken.Token,
		"role":         existingUser.Role,
	})
}
