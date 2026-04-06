package defaultcontrollers

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"xiaomishop/models"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
	"gorm.io/gorm"
)

type DefaultController struct{}

func (con DefaultController) Index(ctx *gin.Context) {
	topNavList := []models.Nav{}
	if hasTopNavList := models.CacheDB.Get("topNavList", &topNavList); !hasTopNavList {
		models.DB.Where("position=? AND status=?", 1, 1).Find(&topNavList)
		models.CacheDB.Set("topNavList", topNavList, 600)
	}
	focusList := []models.Focus{}
	models.DB.Where("status=? AND focus_type=?", 1, 1).Find(&focusList)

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
	// 获取手机数据
	phoneNewList := models.GetGoodsByCategory(1, "001", 8)
	// 获取配件数据
	fittingList := models.GetGoodsByCategory(9, "111", 1)
	// fmt.Println(fittingList)
	ctx.HTML(http.StatusOK, "default/index/index.html",
		gin.H{
			"topNavList":    topNavList,
			"focusList":     focusList,
			"goodsCateList": goodsCateList,
			"middleNavList": middleNavList,
			"footerNavList": footerNavList,
			"phoneNewList":  phoneNewList,
			"fittingList":   fittingList,
		})
}

// 图片重新resize
func (con DefaultController) ImageResize(ctx *gin.Context) {
	srcFile := "static/upload/cate_img/20260310/1773150166.png"
	savePath := "static/upload/cate_img/20260310/1773150166_600.png"
	// 缩略为宽度为600px的图片 先open打开，在使用Resize调整获得newImage，在Save保存
	srcImage, err1 := imaging.Open(srcFile)
	if err1 != nil {
		fmt.Println(err1.Error())
		return
	}
	image600 := imaging.Resize(srcImage, 600, 0, imaging.Lanczos)
	err2 := imaging.Save(image600, savePath)
	if err2 != nil {
		fmt.Println(err2.Error())
		return
	}
}

// 裁剪图片
func (con DefaultController) ImageThumbnail(ctx *gin.Context) {
	srcFile := "static/upload/cate_img/20260310/1773150166.png"
	savePath := "static/upload/cate_img/20260310/1773150166_Thumbnail.png"
	// 剪裁图片 若宽高比例与原图不一致 会进行裁剪 Thumbnail
	srcImage, err1 := imaging.Open(srcFile)
	if err1 != nil {
		fmt.Println(err1.Error())
		return
	}
	imageThumbnail := imaging.Thumbnail(srcImage, 400, 200, imaging.Lanczos)
	err2 := imaging.Save(imageThumbnail, savePath)
	if err2 != nil {
		fmt.Println(err2.Error())
		return
	}
}

func (con DefaultController) QrcodeByte(ctx *gin.Context) {
	// 参数：内容，质量，尺寸
	png, err := qrcode.Encode("http://localhost:8080/Thumnail2", qrcode.Medium, 256)
	if err != nil {
		ctx.String(http.StatusOK, "error")
		return
	}
	ctx.String(http.StatusOK, string(png))
}

func (con DefaultController) QrcodeImage(ctx *gin.Context) {
	// 二维码保存 参数：内容 质量 尺寸 地址
	savepath := `static\upload\cate_img\20260310\qrcode.png`
	err := qrcode.WriteFile("http://localhost:8080/Thumnail2", qrcode.Medium, 256, savepath)
	if err != nil {
		ctx.String(http.StatusOK, "error")
		return
	}
	png, _ := os.ReadFile(savepath)
	ctx.String(http.StatusOK, string(png))
}
