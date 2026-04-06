package admincontrollers

import (
	"fmt"
	"net/http"
	"os"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type FocusController struct {
	BaseController
}

func (FocusController) Index(ctx *gin.Context) {
	focusList := []models.Focus{}
	models.DB.Find(&focusList)
	ctx.HTML(http.StatusOK, "admin/focus/index.html",
		gin.H{
			"focusList": focusList,
		})
}

func (FocusController) Add(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin/focus/add.html", gin.H{})
}

func (con FocusController) DoAdd(ctx *gin.Context) {
	focusTitle := ctx.PostForm("title")
	focusType, err1 := models.String2Int(ctx.PostForm("focus_type"))
	focusLink := ctx.PostForm("link")
	focusSort, err3 := models.String2Int(ctx.PostForm("sort"))
	focusStatus, err4 := models.String2Int(ctx.PostForm("status"))
	if err1 != nil || err3 != nil || err4 != nil {
		con.Error(ctx, "add error", "/admin/focus")
		return
	}
	// 上传图片的函数
	dst, err := models.SaveImgFile(ctx, "focus_img")
	if len(dst) > 0 {
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage(dst)
			})
		}
	}
	if err != nil {
		con.Error(ctx, "upload img error", "/admin/focus/add")
		return
	}
	tempFocusSlice := []models.Focus{}
	models.DB.Where("title=?", focusTitle).Or("link=?", focusLink).Find(&tempFocusSlice)
	if len(tempFocusSlice) > 0 {
		con.Error(ctx, "focus name/img/link is exist", "/admin/focus/add")
		return
	}

	focus := models.Focus{
		Title:     focusTitle,
		FocusImg:  dst,
		Link:      focusLink,
		FocusType: focusType,
		Sort:      focusSort,
		Status:    focusStatus,
		AddTime:   int(models.GetUnix()),
	}
	err = models.DB.Create(&focus).Error
	if err != nil {
		con.Error(ctx, "upload img error", "/admin/focus/add")
		return
	}
	con.Success(ctx, "upload success", "/admin/focus")
	// ctx.HTML(http.StatusOK, "admin/focus/add.html", gin.H{})
}

func (con FocusController) Edit(ctx *gin.Context) {
	focusId, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "get id error", "/admin/focus")
		return
	}
	focus := models.Focus{Id: focusId}
	err = models.DB.Find(&focus).Error
	if err != nil {
		con.Error(ctx, "get focus error", "/admin/focus")
		return
	}
	fmt.Println(focus.Status)
	ctx.HTML(http.StatusOK, "admin/focus/edit.html",
		gin.H{
			"focusId": focusId,
			"focus":   focus,
		})
}

func (con FocusController) DoEdit(ctx *gin.Context) {
	focusId, err1 := models.String2Int(ctx.PostForm("focus_id"))
	if err1 != nil {
		con.Error(ctx, "get id error", "/admin/focus")
		return
	}
	focus := models.Focus{Id: focusId}
	models.DB.Find(&focus)
	focusTitle := ctx.PostForm("title")
	focusType, err2 := models.String2Int(ctx.PostForm("focus_type"))
	focusLink := ctx.PostForm("link")
	focusSort, err3 := models.String2Int(ctx.PostForm("sort"))
	focusStatus, err4 := models.String2Int(ctx.PostForm("status"))
	if err2 != nil || err3 != nil || err4 != nil {
		con.Error(ctx, "add error", "/admin/focus?id="+models.Int2String(focusId))
		return
	}
	// 上传图片的函数
	dst, err5 := models.SaveImgFile(ctx, "focus_img")
	if len(dst) > 0 {
		focus.FocusImg = dst
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage(dst)
			})
		}
	}
	if err5 != nil {
		con.Error(ctx, "upload img error", "/admin/focus/edit?id="+models.Int2String(focusId))
		return
	}
	focus.Title = focusTitle
	focus.FocusType = focusType
	focus.Link = focusLink
	focus.Sort = focusSort
	focus.Status = focusStatus
	err := models.DB.Save(&focus).Error
	if err != nil {
		con.Error(ctx, "updata focus error", "/admin/focus/focus/edit?id="+models.Int2String(focusId))
		return
	}
	con.Success(ctx, "updata focus success", "/admin/focus")
}

func (con FocusController) Delete(ctx *gin.Context) {
	focusId, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "get id error", "/admin/focus")
		return
	}
	focus := models.Focus{Id: focusId}
	err = models.DB.Find(&focus).Error
	if err != nil {
		con.Error(ctx, "get focus error", "/admin/focus")
		return
	}
	dst := focus.FocusImg
	err = models.DB.Delete(&focus).Error
	if err != nil {
		con.Error(ctx, "delete database error", "/admin/focus")
		return
	}
	err = os.Remove(dst)
	if err != nil {
		con.Error(ctx, "delete dist error", "/admin/focus")
		return
	}
	con.Success(ctx, "delete success", "/admin/focus")
}
