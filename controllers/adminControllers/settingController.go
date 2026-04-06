package admincontrollers

import (
	"fmt"
	"net/http"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type SettingController struct {
	BaseController
}

func (con SettingController) Index(ctx *gin.Context) {
	setting := models.Setting{}
	models.DB.First(&setting)
	ctx.HTML(http.StatusOK, "admin/setting/index.html", gin.H{
		"setting": setting,
	})
}

func (con SettingController) DoEdit(ctx *gin.Context) {
	setting := models.Setting{Id: 1}
	models.DB.Find(&setting)
	if err := ctx.ShouldBind(&setting); err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"err": "check",
		})
	} else {
		// 上传图片
		siteLogo, err1 := models.SaveImgFile(ctx, "site_logo")
		if len(siteLogo) > 0 && err1 == nil {
			setting.SiteLogo = siteLogo
		}
		noPicture, err2 := models.SaveImgFile(ctx, "no_picture")
		if len(noPicture) > 0 && err2 == nil {
			setting.NoPicture = noPicture
		}
		err3 := models.DB.Save(&setting).Error
		if err3 != nil {
			fmt.Println(err3)
			con.Error(ctx, "update error", "/admin/setting")
		}
		con.Success(ctx, "update success", "/admin/setting")
	}
}
