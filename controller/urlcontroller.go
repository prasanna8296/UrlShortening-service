package controller

import (
	"net/http"
	"time"

	"urlshorten/config"
	"urlshorten/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateShortUrl(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	shortCode := uuid.NewString()
	newShortCode := shortCode[:6]

	url := models.Url{
		Url:       req.URL,
		ShortCode: newShortCode,
	}

	if err := config.DB.Create(&url).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": url})
}

func GetOriginalUrl(c *gin.Context) {
	code := c.Param("code")

	var url models.Url
	if err := config.DB.First(&url, "short_code=?", code).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "short url not found"})
		return
	}

	url.AccessCount++
	config.DB.Save(&url)

	c.JSON(http.StatusOK, url)
}

func UpdateShortUrl(c *gin.Context) {
	code := c.Param("code")

	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var url models.Url
	if err := config.DB.First(&url, "short_code = ?", code).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	url.Url = req.URL
	url.UpdatedAt = time.Now()
	config.DB.Save(&url)

	c.JSON(http.StatusOK, url)
}

func DeleteShortUrl(c *gin.Context) {
	code := c.Param("code")

	var url models.Url
	if err := config.DB.First(&url, "short_code = ?", code).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	config.DB.Delete(&url)
	c.Status(http.StatusNoContent)
}

func GetUrlStats(c *gin.Context) {
	code := c.Param("code")

	var url models.Url
	if err := config.DB.First(&url, "short_code = ?", code).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	c.JSON(http.StatusOK, url)
}
