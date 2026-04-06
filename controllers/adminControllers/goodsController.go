package admincontrollers

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

var wg sync.WaitGroup

type GoodsController struct {
	BaseController
}

func (GoodsController) Index(ctx *gin.Context) {
	pageSize := 5
	page, _ := models.String2Int(ctx.Query("page"))
	if page == 0 {
		page = 1
	}
	keywords := ctx.Query("keywords")
	goodsList := []models.Goods{}
	var totalGoods int64
	if keywords != "" {
		// 分页查询
		models.DB.Where("is_delete=0 AND title LIKE ?", "%"+keywords+"%").Offset((page - 1) * pageSize).Limit(pageSize).Find(&goodsList)
		// 获取商品总数
		models.DB.Table("goods").Where("is_delete=0 AND title LIKE ?", "%"+keywords+"%").Count(&totalGoods)
	} else {
		// 分页查询
		models.DB.Where("is_delete=? ", 0).Offset((page - 1) * pageSize).Limit(pageSize).Find(&goodsList)
		// 获取商品总数
		models.DB.Table("goods").Where("is_delete=?", 0).Count(&totalGoods)
	}
	totalPages := float64(totalGoods) / float64(pageSize)
	fmt.Println(totalGoods, page*pageSize)
	if len(goodsList) == 0 && page > 1 {
		for ; page*pageSize > int(totalGoods); page-- {
		}
		ctx.Redirect(http.StatusTemporaryRedirect, "/admin/goods?page="+models.Int2String(page))
	}

	ctx.HTML(http.StatusOK, "admin/goods/index.html",
		gin.H{
			"goodsList":  goodsList,
			"totalPages": math.Ceil(totalPages),
			"page":       page,
			"keywords":   keywords,
		})
}

func (con GoodsController) Add(ctx *gin.Context) {
	// 加载显示商品分类 商品类型 商品颜色
	goodsTypeList := []models.GoodsType{}
	goodsCateList := []models.GoodsCate{}
	colorList := []models.GoodsColor{}
	models.DB.Find(&goodsTypeList)
	models.DB.Preload("GoodsCateItems").Where("pid=?", 0).Find(&goodsCateList)
	models.DB.Find(&colorList)

	ctx.HTML(http.StatusOK, "admin/goods/add.html",
		gin.H{
			"colorList":     colorList,
			"goodsTypeList": goodsTypeList,
			"goodsCateList": goodsCateList,
		})
}

func (con GoodsController) DoAdd(ctx *gin.Context) {
	// 通用信息放入goods表
	title := strings.Trim(ctx.PostForm("title"), " ")
	if title == "" {
		con.Error(ctx, "title not empty", "/admin/goods/add")
		return
	}
	subTitle := strings.Trim(ctx.PostForm("sub_title"), " ")
	goodsVersion := strings.Trim(ctx.PostForm("goods_version"), " ")
	cid, err1 := models.String2Int(ctx.PostForm("cid"))
	goodsSn := ctx.PostForm("goods_sn")
	if err1 != nil {
		con.Error(ctx, "category is empty", "/admin/goods.add")
		return
	}

	goodsPrice, _ := models.String2Float(ctx.PostForm("price"))
	goodsMarketPrice, _ := models.String2Float(ctx.PostForm("market_price"))
	goodsStatus, _ := models.String2Int(ctx.PostForm("status"))
	goodsNum, _ := models.String2Int(ctx.PostForm("goods_number"))
	var goodsBest = 1
	var goodsHot = 1
	var goodsNew = 1
	var goodsDelete = 1
	goodsIsBest := ctx.PostForm("is_best")
	goodsIsHot := ctx.PostForm("is_hot")
	goodsIsNew := ctx.PostForm("is_new")
	goodsIsDelete := ctx.PostForm("is_delete")
	if goodsIsBest == "" {
		goodsBest = 0
	}
	if goodsIsHot == "" {
		goodsHot = 0
	}
	if goodsIsNew == "" {
		goodsNew = 0
	}
	if goodsIsDelete == "" {
		goodsDelete = 0
	}
	// 富文本怎么拿 上传图片等操作如何获取数据
	goodsColorList := ctx.PostFormArray("goods_color")
	goodsRelation := strings.Trim(ctx.PostForm("relation_goods"), " ")
	goodsGift := strings.Trim(ctx.PostForm("goods_gift"), " ")
	goodsFitting := strings.Trim(ctx.PostForm("goods_fitting"), " ")
	goodsMoreAttr := strings.Trim(ctx.PostForm("goods_attr"), " ")
	goodsDesc := strings.Trim(ctx.PostForm("goods_desc"), " ")
	goodsContent := strings.Trim(ctx.PostForm("goods_content"), " ")
	goodsKeywords := strings.Trim(ctx.PostForm("goods_keywords"), " ")
	goodsTypeId, _ := models.String2Int(ctx.PostForm("goods_type_id"))
	goodsSort, _ := models.String2Int(ctx.PostForm("sort"))
	addTime := int(models.GetUnix())
	// 颜色信息转换为字符串
	// ["white", "black"] -> "white,black"
	goodsColorStr := strings.Join(goodsColorList, ",")
	// 上传图片实现缩略图
	goodsImage, _ := models.SaveImgFile(ctx, "pic")
	if len(goodsImage) > 0 {
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage(goodsImage)
			})
		}
	}
	// 增加商品数据
	goods := models.Goods{
		Title:         title,
		SubTitle:      subTitle,
		GoodsSn:       goodsSn,
		CateId:        cid,
		ClickCount:    100,
		GoodsNumber:   goodsNum,
		Price:         goodsPrice,
		MarketPrice:   goodsMarketPrice,
		RelationGoods: goodsRelation,
		GoodsAttr:     goodsMoreAttr,
		GoodsColor:    goodsColorStr,
		GoodsVersion:  goodsVersion,
		GoodsImg:      goodsImage,
		GoodsGift:     goodsGift,
		GoodsFitting:  goodsFitting,
		GoodsKeywords: goodsKeywords,
		GoodsDesc:     goodsDesc,
		GoodsContent:  goodsContent,
		IsDelete:      goodsDelete,
		IsHot:         goodsHot,
		IsBest:        goodsBest,
		IsNew:         goodsNew,
		GoodsTypeId:   goodsTypeId,
		Sort:          goodsSort,
		Status:        goodsStatus,
		AddTime:       addTime,
	}
	models.DB.Create(&goods)
	// 规格包装获得信息放入goods_attr表中
	wg.Go(func() {
		attrIdList := ctx.PostFormArray("attr_id_list")
		attrValueList := ctx.PostFormArray("attr_value_list")
		for i := range len(attrIdList) {
			goodsAttr := models.GoodsAttr{
				GoodsId: goods.Id,
				Sort:    10,
				Status:  1,
			}
			id, _ := models.String2Int(attrIdList[i])
			goodsAttr.AttributeId = id
			goodsTypeAttr := models.GoodsTypeAttr{Id: id}
			models.DB.Find(&goodsTypeAttr)
			goodsAttr.AttributeCateId = goodsTypeAttr.CateId
			goodsAttr.AttributeTitle = goodsTypeAttr.Title
			attrType, _ := models.String2Int(goodsTypeAttr.AttrType)
			goodsAttr.AttributeType = attrType
			goodsAttr.AttributeValue = attrValueList[i]
			goodsAttr.AddTime = int(models.GetUnix())
			models.DB.Create(&goodsAttr)
		}
	})

	// 协程 商品相册信息放入 goods_image
	wg.Go(func() {
		goodsImageList := ctx.PostFormArray("goods_image_list")
		for _, url := range goodsImageList {
			image := models.GoodsImage{
				GoodsId: goods.Id,
				Sort:    10,
				Status:  1,
			}
			image.ImgUrl = url
			image.AddTime = int(models.GetUnix())
			models.DB.Create(&image)
		}
	})
	wg.Wait()
	con.Success(ctx, "add goods success", "/admin/goods")
}

func (con GoodsController) Edit(ctx *gin.Context) {
	// 加载显示商品分类 商品类型 商品颜色
	goodsTypeList := []models.GoodsType{}
	goodsCateList := []models.GoodsCate{}
	colorList := []models.GoodsColor{}
	models.DB.Find(&goodsTypeList)
	models.DB.Preload("GoodsCateItems").Where("pid=?", 0).Find(&goodsCateList)
	models.DB.Find(&colorList)

	goodsId, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "goods id miss", "/admin/goods")
		return
	}
	goods := models.Goods{Id: goodsId}
	models.DB.Find(&goods)
	// 选中之前选的颜色
	colorStrList := strings.Split(goods.GoodsColor, ",")
	colorMap := make(map[int]int)
	for _, colorStrId := range colorStrList {
		colorId, _ := models.String2Int(colorStrId)
		colorMap[colorId] = colorId
	}
	for i := 0; i < len(colorList); i++ {
		if _, ok := colorMap[colorList[i].Id]; ok {
			colorList[i].Checked = true
		} else {
			colorList[i].Checked = false
		}
	}
	imageSrcList := []string{}
	imageList := []models.GoodsImage{}
	models.DB.Where("goods_id=?", goodsId).Find(&imageList)
	for _, image := range imageList {
		imageSrcList = append(imageSrcList, image.ImgUrl)
	}
	// 获取商品规格属性
	goodsAttrList := []models.GoodsAttr{}
	models.DB.Where("goods_id=?", goods.Id).Find(&goodsAttrList)
	// 获取之后直接后台生成
	var goodsAttrStr strings.Builder
	for _, v := range goodsAttrList {
		switch v.AttributeType {
		case 1:
			fmt.Fprintf(&goodsAttrStr, `<li><span>%v: </span><input type="hidden" name="attr_id_list" value="%v"><input type="text" name="attr_value_list" value="%v"></li>`, v.AttributeTitle, v.AttributeId, v.AttributeValue)
		case 2:
			fmt.Fprintf(&goodsAttrStr, `<li><span>%v: </span><input type="hidden" name="attr_id_list" value="%v"><textarea cols="50" row="3" name="attr_value_list">%v</textarea></li>`, v.AttributeTitle, v.AttributeId, v.AttributeValue)
		default:
			fmt.Fprintf(&goodsAttrStr, `<li><span>%v: </span><input type="hidden" name="attr_id_list" value="%v"/>`, v.AttributeTitle, v.AttributeId)
			goodsAttrStr.WriteString(`<select name="attr_value_list">`)
			//获取当前类型的值
			goodsTypeAttr := models.GoodsTypeAttr{Id: v.AttributeId}
			// 生成当前类型的下拉框
			models.DB.Find(&goodsTypeAttr)
			attValueList := strings.Split(goodsTypeAttr.AttrValue, "\r\n")
			for i := range len(attValueList) {
				if attValueList[i] == v.AttributeValue {
					fmt.Fprintf(&goodsAttrStr, `<option value="%v" selected>%v</option>`, attValueList[i], attValueList[i])
				} else {
					fmt.Fprintf(&goodsAttrStr, `<option value="%v">%v</option>`, attValueList[i], attValueList[i])
				}
			}
			goodsAttrStr.WriteString(`</select></li>`)
		}
	}
	fmt.Println(ctx.Request.Referer())
	ctx.HTML(http.StatusOK, "admin/goods/edit.html",
		gin.H{
			"colorList":     colorList,
			"goodsTypeList": goodsTypeList,
			"goodsCateList": goodsCateList,
			"goods":         goods,
			"imageList":     imageList,
			"goodsAttrStr":  goodsAttrStr.String(),
			"prevPage":      ctx.Request.Referer(),
		})
}

func (con GoodsController) DoEdit(ctx *gin.Context) {
	id, err2 := models.String2Int(ctx.PostForm("goods_id"))
	if err2 != nil {
		con.Error(ctx, "id miss", "/admin/goods")
		return
	}
	goods := models.Goods{Id: id}
	models.DB.Find(&goods)
	// 通用信息放入goods表
	title := strings.Trim(ctx.PostForm("title"), " ")
	if title == "" {
		con.Error(ctx, "title not empty", "/admin/goods/edit?id="+models.Int2String(id))
		return
	}
	subTitle := strings.Trim(ctx.PostForm("sub_title"), " ")
	goodsVersion := strings.Trim(ctx.PostForm("goods_version"), " ")
	cid, err1 := models.String2Int(ctx.PostForm("cid"))
	goodsSn := ctx.PostForm("goods_sn")
	if err1 != nil {
		con.Error(ctx, "category is empty", "/admin/goods/edit?id="+models.Int2String(id))
		return
	}

	goodsPrice, _ := models.String2Float(ctx.PostForm("price"))
	goodsMarketPrice, _ := models.String2Float(ctx.PostForm("market_price"))
	goodsStatus, _ := models.String2Int(ctx.PostForm("status"))
	goodsNum, _ := models.String2Int(ctx.PostForm("goods_number"))
	var goodsBest = 1
	var goodsHot = 1
	var goodsNew = 1
	var goodsDelete = 1
	goodsIsBest := ctx.PostForm("is_best")
	goodsIsHot := ctx.PostForm("is_hot")
	goodsIsNew := ctx.PostForm("is_new")
	goodsIsDelete := ctx.PostForm("is_delete")

	if goodsIsBest == "" {
		goodsBest = 0
	}
	if goodsIsHot == "" {
		goodsHot = 0
	}
	if goodsIsNew == "" {
		goodsNew = 0
	}
	if goodsIsDelete == "" {
		goodsDelete = 0
	}
	// 富文本怎么拿 上传图片等操作如何获取数据
	goodsColorList := ctx.PostFormArray("goods_color")
	goodsRelation := strings.Trim(ctx.PostForm("relation_goods"), " ")
	goodsGift := strings.Trim(ctx.PostForm("goods_gift"), " ")
	goodsFitting := strings.Trim(ctx.PostForm("goods_fitting"), " ")
	goodsMoreAttr := strings.Trim(ctx.PostForm("goods_attr"), " ")
	goodsDesc := strings.Trim(ctx.PostForm("goods_desc"), " ")
	goodsContent := strings.Trim(ctx.PostForm("goods_content"), " ")
	goodsKeywords := strings.Trim(ctx.PostForm("goods_keywords"), " ")
	goodsTypeId, _ := models.String2Int(ctx.PostForm("goods_type_id"))
	goodsSort, _ := models.String2Int(ctx.PostForm("sort"))
	// 颜色信息转换为字符串
	// ["white", "black"] -> "white,black"
	goodsColorStr := strings.Join(goodsColorList, ",")
	// 上传图片实现缩略图
	// 在用户不修改时，图片会消失 已解决 现在需要删除原来的图片
	goodsImage, _ := models.SaveImgFile(ctx, "goods_img")
	fmt.Println(goodsImage)
	if len(goodsImage) > 0 {
		if len(goods.GoodsImg) > 0 {
			os.Remove(path.Join("./", goods.GoodsImg))
		}
		goods.GoodsImg = goodsImage
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage(goodsImage)
			})
		}
	}
	// 修改商品数据
	goods.Title = title
	goods.SubTitle = subTitle
	goods.GoodsVersion = goodsVersion
	goods.CateId = cid
	goods.GoodsSn = goodsSn
	goods.Price = goodsPrice
	goods.MarketPrice = goodsMarketPrice
	goods.Status = goodsStatus
	goods.GoodsNumber = goodsNum
	goods.IsBest = goodsBest
	goods.IsHot = goodsHot
	goods.IsNew = goodsNew
	goods.IsDelete = goodsDelete
	goods.RelationGoods = goodsRelation
	goods.GoodsGift = goodsGift
	goods.GoodsFitting = goodsFitting
	goods.GoodsAttr = goodsMoreAttr
	goods.GoodsDesc = goodsDesc
	goods.GoodsContent = goodsContent
	goods.GoodsKeywords = goodsKeywords
	goods.GoodsTypeId = goodsTypeId
	goods.Sort = goodsSort
	goods.GoodsColor = goodsColorStr
	models.DB.Save(&goods)
	// 规格包装获得信息放入goods_attr表中 删除之前的 在新增
	wg.Go(func() {
		attrIdList := ctx.PostFormArray("attr_id_list")
		attrValueList := ctx.PostFormArray("attr_value_list")
		goodsAttrList := []models.GoodsAttr{}
		models.DB.Where("goods_id=?", goods.Id).Delete(&goodsAttrList)
		for i := range len(attrIdList) {
			goodsAttr := models.GoodsAttr{
				GoodsId: goods.Id,
				Sort:    10,
				Status:  1,
			}
			id, _ := models.String2Int(attrIdList[i])
			goodsAttr.AttributeId = id
			goodsTypeAttr := models.GoodsTypeAttr{Id: id}
			models.DB.Find(&goodsTypeAttr)
			goodsAttr.AttributeCateId = goodsTypeAttr.CateId
			goodsAttr.AttributeTitle = goodsTypeAttr.Title
			attrType, _ := models.String2Int(goodsTypeAttr.AttrType)
			goodsAttr.AttributeType = attrType
			goodsAttr.AttributeValue = attrValueList[i]
			goodsAttr.AddTime = int(models.GetUnix())
			models.DB.Save(&goodsAttr)
		}
	})

	// 协程 商品相册信息放入 goods_image
	// 目前只进行增加
	wg.Go(func() {
		goodsImageList := ctx.PostFormArray("goods_image_list")
		if len(goodsImageList) > 0 {
			for _, url := range goodsImageList {
				image := models.GoodsImage{
					GoodsId: goods.Id,
					Sort:    10,
					Status:  1,
				}
				image.ImgUrl = url
				image.AddTime = int(models.GetUnix())
				models.DB.Create(&image)
			}
		}
	})

	wg.Wait()
	prevPage := ctx.PostForm("prevPage")
	if len(prevPage) > 0 {
		con.Success(ctx, "edit goods success", prevPage)
	} else {
		con.Success(ctx, "edit goods success", "admin/goods")
	}
}

// 硬删除
// func (con GoodsController) Delete(ctx *gin.Context) {
// 	id, err1 := models.String2Int(ctx.Query("id"))
// 	prevPage := ctx.Request.Referer()
// 	if err1 != nil {
// 		con.Error(ctx, "id miss", prevPage)
// 		return
// 	}
// 	goods := models.Goods{Id: id}
// 	models.DB.Find(&goods)
// 	goodsMainImage := goods.GoodsImg
// 	goodsRelationImage := []models.GoodsImage{}
// 	models.DB.Where("goods_id=?", id).Find(&goodsRelationImage)
// 	rx := models.DB.Begin()
// 	defer func() {
// 		if r := recover(); r != nil {
// 			rx.Rollback()
// 		}
// 	}()
// 	for _, relationImage := range goodsRelationImage {
// 		err2 := os.Remove(path.Join(".", relationImage.ImgUrl))
// 		if err2 != nil {
// 			rx.Rollback()
// 			break
// 		}
// 	}
// 	if goodsMainImage != "" {
// 		err3 := os.Remove(goodsMainImage)
// 		fmt.Println(goodsMainImage)
// 		if err3 != nil {
// 			rx.Rollback()
// 		}
// 	}
// 	if len(goodsRelationImage) > 0 {
// 		rx.Delete(&goodsRelationImage)
// 	}
// 	rx.Delete(&goods)
// 	rx.Commit()

//		fmt.Println(prevPage)
//		if len(prevPage) > 0 {
//			con.Success(ctx, "delete success", prevPage)
//		} else {
//			con.Success(ctx, "error", "/admin/goods")
//		}
//	}
//
// 软删除
func (con GoodsController) Delete(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.Query("id"))
	prevPage := ctx.Request.Referer()
	if err1 != nil {
		con.Error(ctx, "id miss", prevPage)
		return
	}
	goods := models.Goods{Id: id, IsDelete: 1}
	models.DB.Save(&goods)
	if len(prevPage) > 0 {
		con.Success(ctx, "delete success", prevPage)
	} else {
		con.Success(ctx, "error", "/admin/goods")
	}
}

// 商品类型选中类型时获取该类型的属性 ajax异步查询
func (con GoodsController) GetGoodsAttr(ctx *gin.Context) {
	cateId, err := models.String2Int(ctx.Query("cateId"))
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"result":  "",
		})
		return
	}
	goodsTypeAttrList := []models.GoodsTypeAttr{}
	models.DB.Where("cate_id=?", cateId).Find(&goodsTypeAttrList)
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"result":  goodsTypeAttrList,
	})
}

func (con GoodsController) ImageUpload(ctx *gin.Context) {
	file, err := models.SaveImgFile(ctx, "file")
	if len(file) > 0 {
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage("/" + file)
			})
		}
	}
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"link": "",
		})
		return
	}
	// 富文本上传图片需要返回json数据进行保存 返回图片保存地址
	ctx.JSON(http.StatusOK, gin.H{
		"link": "/" + file,
	})
}

func (GoodsController) ChangeGoodsImageColor(ctx *gin.Context) {
	goodImageId, err1 := models.String2Int(ctx.Query("goods_image_id"))
	colorId, err2 := models.String2Int(ctx.Query("color_id"))
	if err1 != nil || err2 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
		})
		return
	}
	image := models.GoodsImage{Id: goodImageId}
	models.DB.Find(&image)
	image.ColorId = colorId
	err3 := models.DB.Save(&image).Error
	if err3 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
		})
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}

func (GoodsController) DeleteImage(ctx *gin.Context) {
	goodImageId, err1 := models.String2Int(ctx.Query("goods_image_id"))
	if err1 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
		})
		return
	}
	image := models.GoodsImage{Id: goodImageId}
	models.DB.Find(&image)
	err2 := os.Remove(path.Join("./", image.ImgUrl))
	if err2 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
		})
		return
	}
	err3 := models.DB.Delete(&image).Error
	if err3 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}
