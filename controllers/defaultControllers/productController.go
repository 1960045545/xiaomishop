package defaultcontrollers

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	BaseContronller
}

// 实现商品列表与详情

func (con ProductController) Category(ctx *gin.Context) {
	page, _ := models.String2Int(ctx.Query("page"))
	if page == 0 {
		page = 1
	}
	pageSize := 5

	cate_id, err1 := models.String2Int(ctx.Query("cate_id"))
	if err1 != nil {
		ctx.Redirect(http.StatusTemporaryRedirect, "/")
		return
	}
	cateIdList, flag, currentCate := models.GetAllCateId(cate_id)
	tpl := "default/product/list.html"
	if currentCate.Template != "" {
		tpl = currentCate.Template
	}
	// 表示当前分类为二级分类
	brotherCateList := []models.GoodsCate{}
	if !flag {
		models.DB.Where("pid=?", currentCate.Pid).Find(&brotherCateList)
	}
	goodsList := []models.Goods{}
	models.DB.Where("cate_id in ?", cateIdList).Offset((page - 1) * pageSize).Limit(pageSize).Find(&goodsList)
	var count int64
	models.DB.Where("cate_id in ?", cateIdList).Table("goods").Count(&count)
	data := map[string]any{
		"goodsList":       goodsList,
		"brotherCateList": brotherCateList,
		"currentCateId":   currentCate.Id,
		"totalPages":      math.Ceil(float64(count) / float64(pageSize)),
		"page":            page,
	}
	fmt.Println(currentCate.Template)
	con.Render(ctx, tpl, data)
}

func (con ProductController) Detail(ctx *gin.Context) {
	goodsId, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		ctx.Redirect(http.StatusOK, ctx.Request.RequestURI)
	}
	// 获得商品详情
	goods := models.Goods{Id: goodsId}
	models.DB.Find(&goods)
	// 获得关联商品
	relationGoods := []models.Goods{}
	models.DB.Where("id in ?", strings.Split(goods.RelationGoods, ",")).Find(&relationGoods)
	// 获得关联配件
	relationFitting := []models.Goods{}
	models.DB.Where("id in ?", strings.Split(goods.GoodsFitting, ",")).Find(&relationFitting)
	// 获得关联赠品
	relationGifts := []models.Goods{}
	models.DB.Where("id in ?", strings.Split(goods.GoodsGift, ",")).Find(&relationGifts)
	// 获得商品图库
	goodsImages := []models.GoodsImage{}
	models.DB.Where("goods_id=?", goods.Id).Limit(6).Find(&goodsImages)
	// 获得商品颜色
	goodsColors := []models.GoodsColor{}
	models.DB.Where("id in ?", strings.Split(goods.GoodsColor, ",")).Find(&goodsColors)
	// 获得商品规格
	goodsAttr := []models.GoodsAttr{}
	models.DB.Where("goods_id=?", goodsId).Find(&goodsAttr)

	// 获取更多属性
	attrMap := make(map[string][]string)
	if strings.Contains(goods.GoodsAttr, ":") {
		goodsMoreAttr := strings.SplitSeq(strings.Trim(goods.GoodsAttr, " "), "|")
		for attr := range goodsMoreAttr {
			tmp := strings.Split(strings.Trim(attr, " "), ":")
			attrMap[tmp[0]] = strings.Split(tmp[1], ",")
		}
	}
	data := map[string]any{
		"goods":           goods,
		"relationGoods":   relationGoods,
		"relationFitting": relationFitting,
		"relationGifts":   relationGifts,
		"goodsImages":     goodsImages,
		"goodsColors":     goodsColors,
		"goodsAttr":       goodsAttr,
		"attrMap":         attrMap,
	}
	con.Render(ctx, "default/product/detail.html", data)
}

func (ProductController) GetImageList(ctx *gin.Context) {
	goodsId := ctx.PostForm("goodsId")
	colorId := ctx.PostForm("colorId")
	gId, err1 := models.String2Int(goodsId)
	cId, err2 := models.String2Int(colorId)
	if err1 != nil && err2 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"result":  "",
			"msg":     "paramter error",
		})
	}
	goodsImageList := []models.GoodsImage{}
	models.DB.Where("goods_id=? AND color_id=?", gId, cId).Find(&goodsImageList)
	// 没有信息放回所有图片
	if len(goodsImageList) == 0 {
		models.DB.Where("goods_id=?", gId).Find(&goodsImageList)
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"result":  goodsImageList,
		"msg":     "paramter success",
	})
}
