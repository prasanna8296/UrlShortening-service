package router

import (
	"urlshorten/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRouter(r *gin.Engine) {
	r.POST("/shorten", controller.CreateShortUrl)
	r.GET("/shorten/:code", controller.GetOriginalUrl)
	r.PUT("/shorten/:code", controller.UpdateShortUrl)
	r.DELETE("/shorten/:code", controller.DeleteShortUrl)
	r.GET("/shorten/:code/stats", controller.GetUrlStats)
}
