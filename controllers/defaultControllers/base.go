package defaultcontrollers

import (
	"maps"
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BaseContronller struct{}

func (BaseContronller) Render(ctx *gin.Context, tpl string, data map[string]any) {
	// 获取公共数据
	topNavList := []models.Nav{}
	if hasTopNavList := models.CacheDB.Get("topNavList", &topNavList); !hasTopNavList {
		models.DB.Where("position=? AND status=?", 1, 1).Find(&topNavList)
		models.CacheDB.Set("topNavList", topNavList, 600)
	}

	goodsCateList := []models.GoodsCate{}
	models.DB.Preload("GoodsCateItems", func(db *gorm.DB) *gorm.DB {
		return db.Where("goods_cate.status=?", 1).Order("goods_cate.sort DESC")
	}).Order("sort DESC").Where("pid=? AND status=?", 0, 1).Find(&goodsCateList)

	middleNavList := []models.Nav{}
	if hasMiddleNavList := models.CacheDB.Get("middleNavList", &middleNavList); !hasMiddleNavList {
		models.DB.Where("position=? AND status=?", 2, 1).Find(&middleNavList)
		models.CacheDB.Set("middleNavList", middleNavList, 600)
	}
	// 获得导航关联商品
	for i := range len(middleNavList) {
		relationStrList := strings.Split(middleNavList[i].Relation, ",")
		goodsList := []models.Goods{}
		models.DB.Where("id IN ?", relationStrList).Select("id, title, goods_img, price").Find(&goodsList)
		middleNavList[i].RelationGoods = goodsList
	}
	footerNavList := []models.Nav{}
	models.DB.Where("position=? AND status=?", 3, 1).Find(&footerNavList)

	renderData := gin.H{
		"topNavList":    topNavList,
		"goodsCateList": goodsCateList,
		"middleNavList": middleNavList,
	}
	maps.Copy(renderData, data)

	ctx.HTML(http.StatusOK, tpl, renderData)
}
