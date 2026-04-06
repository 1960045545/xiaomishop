package admincontrollers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"xiaomishop/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type LoginController struct {
	BaseController
}

func (LoginController) Index(ctx *gin.Context) {
	// 验证md5
	// fmt.Println(models.Md5("123"))
	ctx.HTML(http.StatusOK, "admin/login/login.html", gin.H{})
	// ctx.String(http.StatusOK, "login idx")
}

func (con LoginController) DoLogin(ctx *gin.Context) {
	verifyValue := ctx.PostForm("verifyValue")
	captchaId := ctx.PostForm("captchaId")

	userName := ctx.PostForm("username")
	passWord := ctx.PostForm("password")

	flag := models.VerifyCapture(captchaId, verifyValue)
	if flag {
		// ctx.String(http.StatusOK, "success")
		var managerInfo = []models.Manager{}
		passWord = models.Md5(passWord)
		models.DB.Where("username=? and password = ?", userName, passWord).Find(&managerInfo)
		if len(managerInfo) != 1 {
			con.Error(ctx, "error password or username", "/admin/login")
		} else {
			// 保存信息
			// fmt.Println(managerInfo)
			session := sessions.Default(ctx)
			managerInfoList, _ := json.Marshal(managerInfo)
			session.Set("managerInfo", string(managerInfoList))
			session.Save()
			con.Success(ctx, "success", "/admin")
		}
	} else {
		con.Error(ctx, "error", "/admin/login")
	}

	// ctx.String(http.StatusOK, "loginidx")
}

func (LoginController) Captcha(ctx *gin.Context) {
	id, b64s, _, err := models.GenerateCapture()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	ctx.JSON(http.StatusOK, gin.H{
		"CaptchaId":    id,
		"CaptchaImage": b64s,
	})
}

func (con LoginController) ExitLogin(ctx *gin.Context) {
	session := sessions.Default(ctx)
	session.Delete("managerInfo")
	session.Save()
	con.Success(ctx, "exit login", "/admin/login")
}
