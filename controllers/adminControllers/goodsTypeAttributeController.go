package admincontrollers

import (
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type GoodsTypeAttributeController struct {
	BaseController
}

func (con GoodsTypeAttributeController) Index(ctx *gin.Context) {
	cateId := ctx.Query("id")
	if cateId == "" {
		con.Error(ctx, "cate id miss", "/admin/goodsType")
		return
	}
	// 显示当前商品类型的属性
	id, err := models.String2Int(cateId)
	if err != nil {
		con.Error(ctx, "cate id error", "/admin/goodsType")
		return
	}
	goodsTypeAttrList := []models.GoodsTypeAttr{}
	models.DB.Where("cate_id=?", id).Find(&goodsTypeAttrList)

	goodsType := models.GoodsType{Id: id}
	models.DB.Find(&goodsType)
	ctx.HTML(http.StatusOK, "admin/goodsTypeAttribute/index.html",
		gin.H{
			"cateId":            cateId,
			"goodsTypeAttrList": goodsTypeAttrList,
			"goodsType":         goodsType,
		})
}

func (con GoodsTypeAttributeController) Add(ctx *gin.Context) {
	cate_id, err1 := models.String2Int(ctx.Query("cate_id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsType")
		return
	}
	goodsTypeList := []models.GoodsType{}
	err2 := models.DB.Find(&goodsTypeList).Error
	if err2 != nil {
		con.Error(ctx, "get goods type error", "/admin/goodsType/attribute?id="+models.Int2String(cate_id))
		return
	}
	ctx.HTML(http.StatusOK, "admin/goodsTypeAttribute/add.html",
		gin.H{
			"goodsTypeList": goodsTypeList,
			"cateId":        cate_id,
		})
}

func (con GoodsTypeAttributeController) DoAdd(ctx *gin.Context) {
	title := strings.Trim(ctx.PostForm("title"), " ")
	cateId, err1 := models.String2Int(ctx.PostForm("cate_id"))
	attrType := ctx.PostForm("attr_type")
	attrValue := ctx.PostForm("attr_value")
	attrSort, err2 := models.String2Int(ctx.PostForm("sort"))
	if err1 != nil || err2 != nil {
		con.Error(ctx, "parameter error", "/admin/goodsType/attribute/add?cate_id="+models.Int2String(cateId))
		return
	}
	if title == "" {
		con.Error(ctx, "title not empty", "/admin/goodsType/attribute/add?cate_id="+models.Int2String(cateId))
		return
	}
	goodsTypeAttr := models.GoodsTypeAttr{
		Title:     title,
		CateId:    cateId,
		AttrType:  attrType,
		AttrValue: attrValue,
		Sort:      attrSort,
		Status:    1,
		AddTime:   int(models.GetUnix()),
	}
	err := models.DB.Create(&goodsTypeAttr).Error
	if err != nil {
		con.Error(ctx, "insert database error", "/admin/goodsType/attribute/add?cate_id="+models.Int2String(cateId))
		return
	}
	con.Success(ctx, "insert success", "/admin/goodsType/attribute?id="+models.Int2String(cateId))
}

func (con GoodsTypeAttributeController) Edit(ctx *gin.Context) {
	attrId := ctx.Query("id")
	if attrId == "" {
		con.Error(ctx, "cate id miss", "/admin/goodsType")
		return
	}
	// 显示当前商品类型的属性
	id, err := models.String2Int(attrId)
	if err != nil {
		con.Error(ctx, "cate id error", "/admin/goodsType")
		return
	}
	goodsTypeAttr := models.GoodsTypeAttr{Id: id} // 加载attrId对应的类型属性
	models.DB.Find(&goodsTypeAttr)

	goodsTypeList := []models.GoodsType{}
	models.DB.Find(&goodsTypeList) //加载类型 在页面展示
	ctx.HTML(http.StatusOK, "admin/goodsTypeAttribute/edit.html",
		gin.H{
			"attrId":        attrId,
			"goodsTypeAttr": goodsTypeAttr,
			"goodsTypeList": goodsTypeList,
		})

}

func (con GoodsTypeAttributeController) DoEdit(ctx *gin.Context) {
	attrId, err1 := models.String2Int(ctx.PostForm("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsType")
		return
	}
	title := strings.Trim(ctx.PostForm("title"), " ")
	if title == "" {
		con.Error(ctx, "title not empty", "/admin/goodsType/attribute/edit?id="+models.Int2String(attrId))
		return
	}
	cateId, err2 := models.String2Int(ctx.PostForm("cate_id"))
	attrType := ctx.PostForm("attr_type")
	attrValue := ctx.PostForm("attr_value")
	attrSort, err3 := models.String2Int(ctx.PostForm("sort"))
	if err2 != nil || err3 != nil {
		con.Error(ctx, "parameter error", "/admin/goodsType/attribute/edit?id="+models.Int2String(attrId))
		return
	}
	goodsTypeAttr := models.GoodsTypeAttr{Id: attrId}
	err4 := models.DB.Find(&goodsTypeAttr).Error
	if err4 != nil {
		con.Error(ctx, "not have this attribute", "/admin/goodsType/attrbute?id="+models.Int2String(cateId))
		return
	}
	preCateId := goodsTypeAttr.CateId
	goodsTypeAttrTemp := []models.GoodsTypeAttr{}
	models.DB.Where("cate_id = ? AND title = ?", cateId, title).Find(&goodsTypeAttrTemp)
	if len(goodsTypeAttrTemp) > 1 || (len(goodsTypeAttrTemp) == 1 && goodsTypeAttrTemp[0].Id != cateId) {
		con.Error(ctx, "title duplicate", "/admin/goodsType/attribute/edit?id="+models.Int2String(attrId))
		return
	}
	goodsTypeAttr.Title = title
	goodsTypeAttr.CateId = cateId
	goodsTypeAttr.AttrType = attrType
	goodsTypeAttr.AttrValue = attrValue
	goodsTypeAttr.Sort = attrSort
	err5 := models.DB.Save(&goodsTypeAttr).Error
	if err5 != nil {
		con.Error(ctx, "update error", "/admin/goodsType/attribute/edit?id="+models.Int2String(attrId))
		return
	}
	con.Success(ctx, "update success", "/admin/goodsType/attribute?id="+models.Int2String(preCateId))
}

func (con GoodsTypeAttributeController) Delete(ctx *gin.Context) {
	attrId, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsType")
		return
	}
	goodsTypeAttr := models.GoodsTypeAttr{Id: attrId}
	err2 := models.DB.Delete(&goodsTypeAttr).Error
	if err2 != nil {
		con.Error(ctx, "not have this attribute", "/admin/goodsType")
		return
	}
	con.Success(ctx, "delete success", "/admin/goodsType")
}
