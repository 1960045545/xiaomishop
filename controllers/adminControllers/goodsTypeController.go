package admincontrollers

import (
	"net/http"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type GoodsTypeController struct {
	BaseController
}

func (con GoodsTypeController) Index(ctx *gin.Context) {
	goodsTypeList := []models.GoodsType{}
	models.DB.Find(&goodsTypeList)
	ctx.HTML(http.StatusOK, "admin/goodsType/index.html",
		gin.H{
			"goodsTypeList": goodsTypeList,
		})
}

func (con GoodsTypeController) Add(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin/goodsType/add.html", gin.H{})
}

func (con GoodsTypeController) DoAdd(ctx *gin.Context) {
	title := ctx.PostForm("title")
	description := ctx.PostForm("description")
	status, err1 := models.String2Int(ctx.PostForm("status"))
	if err1 != nil {
		con.Error(ctx, "status error", "/admin/goodsType")
		return
	}
	tempGoodsType := []models.GoodsType{}
	models.DB.Where("title=?", title).Find(&tempGoodsType)
	if len(tempGoodsType) > 0 {
		con.Error(ctx, "type name duplicate", "/admin/goodsType")
		return
	}
	goodsType := models.GoodsType{
		Title:       title,
		Description: description,
		Status:      status,
		AddTime:     int(models.GetUnix()),
	}
	err2 := models.DB.Create(&goodsType).Error
	if err2 != nil {
		con.Error(ctx, "add type error", "/admin/goodsType")
		return
	}
	con.Success(ctx, "add success", "/admin/goodsType")
}

func (con GoodsTypeController) Edit(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsType")
		return
	}
	goodsType := models.GoodsType{Id: id}
	err2 := models.DB.Find(&goodsType).Error
	if err2 != nil {
		con.Error(ctx, "get goods type error", "/admin/goodsType")
		return
	}
	ctx.HTML(http.StatusOK, "admin/goodsType/edit.html",
		gin.H{
			"goodsType": goodsType,
		})
}

func (con GoodsTypeController) DoEdit(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.PostForm("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsType")
		return
	}
	goodsType := models.GoodsType{Id: id}
	err2 := models.DB.Find(&goodsType).Error
	if err2 != nil {
		con.Error(ctx, "get goods type error", "/admin/goodsType/edit?id="+models.Int2String(id))
		return
	}
	title := ctx.PostForm("title")
	description := ctx.PostForm("description")
	status, err3 := models.String2Int(ctx.PostForm("status"))
	if err3 != nil {
		con.Error(ctx, "status error", "/admin/goodsType/edit?id="+models.Int2String(id))
		return
	}
	tempGoodsType := []models.GoodsType{}
	models.DB.Where("title=?", title).Find(&tempGoodsType)
	if len(tempGoodsType) > 1 || (len(tempGoodsType) == 1 && tempGoodsType[0].Id != id) {
		con.Error(ctx, "type name duplicate", "/admin/goodsType/edit?id="+models.Int2String(id))
		return
	}
	goodsType.Title = title
	goodsType.Description = description
	goodsType.Status = status
	err4 := models.DB.Save(&goodsType).Error
	if err4 != nil {
		con.Error(ctx, "edit type error", "/admin/goodsType/edit?id="+models.Int2String(id))
		return
	}
	con.Success(ctx, "edit success", "/admin/goodsType")
}

func (con GoodsTypeController) Delete(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsType")
		return
	}
	goodsType := models.GoodsType{Id: id}
	err2 := models.DB.Find(&goodsType).Error
	if err2 != nil {
		con.Error(ctx, "get goods type error", "/admin/goodsType/edit?id="+models.Int2String(id))
		return
	}
	err3 := models.DB.Delete(&goodsType).Error
	if err3 != nil {
		con.Error(ctx, "delete error", "/admin/goodsType")
		return
	}
	con.Success(ctx, "delete goods Type success", "/admin/goodsType")
}
