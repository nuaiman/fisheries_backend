package routes

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"rentx/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Upload multiple images
func uploadPostImages(c *gin.Context) {
	fmt.Println("uploadPostImages called")
	form, err := c.MultipartForm()
	if err != nil {
		fmt.Println("ERROR: Failed to read form:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to read form"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		fmt.Println("No files uploaded")
		c.JSON(http.StatusBadRequest, gin.H{"message": "No files uploaded"})
		return
	}

	saveDir := "storage/posts"
	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		fmt.Println("ERROR: Could not create storage directory:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create storage directory"})
		return
	}

	var urls []string
	for _, file := range files {
		ext := filepath.Ext(file.Filename)
		newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		savePath := filepath.Join(saveDir, newFileName)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			fmt.Println("ERROR: Could not save file:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save file"})
			return
		}
		urls = append(urls, "/storage/posts/"+newFileName)
		fmt.Println("Saved file:", savePath)
	}

	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

// Handlers for create/update/delete/get/list posts are similar with added print statements
func createPost(c *gin.Context) {
	fmt.Println("createPost called")
	var p models.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		fmt.Println("ERROR: Invalid input:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input", "error": err.Error()})
		return
	}

	p.UserId = c.GetInt64("userId")
	if err := p.Save(); err != nil {
		fmt.Println("ERROR: Could not save post:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Could not save post", "error": err.Error()})
		return
	}

	fmt.Println("Post saved successfully:", p.Id)
	c.JSON(http.StatusCreated, p)
}

func updatePost(c *gin.Context) {
	fmt.Println("updatePost called")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Println("ERROR: Invalid post ID:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid post ID"})
		return
	}

	var p models.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		fmt.Println("ERROR: Invalid input:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input", "error": err.Error()})
		return
	}

	p.Id = id
	userId := c.GetInt64("userId")
	userRole := c.GetString("userRole")

	if err := p.Update(userId, userRole); err != nil {
		fmt.Println("ERROR: Could not update post:", err)
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	fmt.Println("Post updated successfully:", p.Id)
	c.JSON(http.StatusOK, p)
}

func deletePost(c *gin.Context) {
	fmt.Println("deletePost called")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Println("ERROR: Invalid post ID:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid post ID"})
		return
	}

	p := models.Post{Id: id}
	userId := c.GetInt64("userId")
	userRole := c.GetString("userRole")

	if err := p.Delete(userId, userRole); err != nil {
		fmt.Println("ERROR: Could not delete post:", err)
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	fmt.Println("Post deleted successfully:", p.Id)
	c.JSON(http.StatusOK, gin.H{"message": "Post deleted"})
}

func getPostByID(c *gin.Context) {
	fmt.Println("getPostByID called")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Println("ERROR: Invalid post ID:", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid post ID"})
		return
	}

	post, err := models.GetPostByID(id)
	if err != nil {
		fmt.Println("ERROR: Could not fetch post:", err)
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	fmt.Println("Post fetched successfully:", post.Id)
	c.JSON(http.StatusOK, post)
}

func listPosts(c *gin.Context) {
	fmt.Println("listPosts called")
	posts, err := models.ListPosts()
	if err != nil {
		fmt.Println("ERROR: Could not fetch posts:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch posts", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, posts)
	fmt.Println("listPosts completed")
}
