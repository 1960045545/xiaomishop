package main

import (
	"text/template"
	"xiaomishop/models"
	"xiaomishop/routers"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
)

func main() {
	r := gin.Default()

	r.SetFuncMap(template.FuncMap{
		"UnixToTime":     models.UnixToTime,
		"Str2HTML":       models.Str2HTML,
		"FormatImage":    models.FormatImage,
		"Sub":            models.Sub,
		"SubString":      models.SubString,
		"FormatMarkdown": models.FormatMarkdown,
		"Mul":            models.Mul,
	})
	r.LoadHTMLGlob("templates/**/**/*")
	r.Static("/static", "./static")
	// 配置session
	store := cookie.NewStore([]byte("secret"))
	r.Use(sessions.Sessions("mysession", store))

	routers.AdminRoutersInit(r)
	routers.DefaultRoutersInit(r)

	r.Run()
}
