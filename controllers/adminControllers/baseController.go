package admincontrollers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseController struct{}

func (BaseController) Success(ctx *gin.Context, msg string, redirectURL string) {
	// ctx.String(http.StatusOK, "success")
	ctx.HTML(http.StatusOK, "admin/public/success.html", gin.H{
		"message":     msg,
		"redirectURL": redirectURL,
	})
}

func (BaseController) Error(ctx *gin.Context, msg string, redirectURL string) {
	// ctx.String(http.StatusOK, "error")
	ctx.HTML(http.StatusOK, "admin/public/error.html", gin.H{
		"message":     msg,
		"redirectURL": redirectURL,
	})
}
