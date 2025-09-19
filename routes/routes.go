package routes

import (
	"rentx/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	// auths
	server.POST("/refresh-token", refreshTokenHandler)
	server.POST("/signup", signupHandler)
	server.POST("/login", loginHandler)
	// categories
	server.POST("/category", middlewares.Authenticate, createCategory)
	server.PUT("/category/:id", middlewares.Authenticate, updateCategory)
	server.DELETE("/category/:id", middlewares.Authenticate, deleteCategory)
	server.GET("/category", listCategories)
	// posts
	server.POST("/upload/post-image", middlewares.Authenticate, uploadPostImages)
	server.POST("/posts", middlewares.Authenticate, createPost)
	server.PUT("/posts/:id", middlewares.Authenticate, updatePost)
	server.DELETE("/posts/:id", middlewares.Authenticate, deletePost)
	server.GET("/posts", listPosts)
	server.GET("/posts/:id", getPostByID)
	// orders
	server.POST("/orders", createOrder)
	server.DELETE("/orders/:id", deleteOrder)
	server.GET("/orders", listOrders)
	server.GET("/orders/:id", getOrderByID)
	server.PUT("/orders/:id/status", updateOrderStatus)
	// reviews
	server.POST("/reviews", middlewares.Authenticate, createReview)
	server.DELETE("/reviews/:id", middlewares.Authenticate, deleteReview)
	server.GET("/reviews/:postId", listReviewsByPost)
}

// server.POST("/auth-oauth", oauthAuthHandler)
// func oauthAuthHandler(ctx *gin.Context) {
// 	var incomingUser struct {
// 		Email string `json:"email"`
// 	}
// 	if err := ctx.ShouldBindJSON(&incomingUser); err != nil || incomingUser.Email == "" {
// 		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Email is required"})
// 		return
// 	}
// 	// Step 1: Check if user exists
// 	existingUser := &models.User{Email: incomingUser.Email}
// 	err := existingUser.LoadByEmail()
// 	var user models.User
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			// User doesn't exist → create
// 			newUser := models.User{
// 				Email: incomingUser.Email,
// 				Role:  "user", // default role
// 			}
// 			if err := newUser.Save(); err != nil {
// 				ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create user."})
// 				return
// 			}
// 			user = newUser
// 		} else {
// 			ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Database error."})
// 			return
// 		}
// 	} else {
// 		// User exists → use it
// 		user = *existingUser
// 	}
// 	// Step 2: Generate access token
// 	token, err := utils.GenerateToken(user.Id, user.Email, user.Role)
// 	if err != nil {
// 		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token."})
// 		return
// 	}
// 	// Step 3: Generate refresh token (30 days)
// 	refreshToken, err := models.NewRefreshToken(user.Id, 30)
// 	if err != nil {
// 		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create refresh token."})
// 		return
// 	}
// 	if err := refreshToken.Save(); err != nil {
// 		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save refresh token."})
// 		return
// 	}
// 	// Step 4: Return full user info
// 	ctx.JSON(http.StatusOK, gin.H{
// 		"message":      "Authenticated successfully.",
// 		"id":           user.Id,
// 		"name":         user.Name,
// 		"email":        user.Email,
// 		"token":        token,
// 		"refreshToken": refreshToken.Token,
// 		"role":         user.Role,
// 	})
// }
