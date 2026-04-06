package defaultcontrollers

import (
	"fmt"
	"net/http"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type CartController struct {
	BaseContronller
}

func (con CartController) Cart(ctx *gin.Context) {
	cartList := []models.Cart{}
	if flag := models.Cookie.Get(ctx, "cartList", &cartList); flag {
		var allPrice float64 = 0
		var totalPrice float64 = 0
		currChecked := 0
		for _, goods := range cartList {
			totalPrice += models.Mul(goods.Price, goods.Num)
			if goods.Checked {
				currChecked++
				allPrice += models.Mul(goods.Price, goods.Num)
			}
		}

		data := gin.H{
			"cartList":    cartList,
			"allPrice":    allPrice,
			"currChecked": currChecked,
			"totalGoods":  len(cartList),
			"totalPrice":  totalPrice,
		}
		tpl := "default/cart/cart.html"
		con.Render(ctx, tpl, data)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"cartList": "",
	})
}

// 进行cookie或者mysql保存
func (con CartController) AddCart(ctx *gin.Context) {
	// 购物车数据保存
	// 1.本地 cookie保存
	// 2，mysql保存 需要登陆
	// 没有登陆先进行本地保存 登陆后再将数据保存至服务器
	goodsId := ctx.Query("goods_id")
	colorId := ctx.Query("color_id")
	gId, err1 := models.String2Int(goodsId)
	cId, err2 := models.String2Int(colorId)
	if err1 != nil || err2 != nil {
		ctx.Redirect(http.StatusTemporaryRedirect, "/")
		return
	}
	goods := models.Goods{Id: gId}
	color := models.GoodsColor{Id: cId}
	models.DB.Find(&goods)
	models.DB.Find(&color)

	currentGoods := models.Cart{
		Id:           goods.Id,
		Title:        goods.Title,
		Price:        goods.Price,
		GoodsVersion: goods.GoodsVersion,
		GoodsGift:    goods.GoodsGift,
		GoodsFitting: goods.GoodsFitting,
		GoodsColor:   color.ColorName,
		GoodsImg:     goods.GoodsImg,
		Checked:      true,
		Num:          1,
	}

	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	if len(cartList) > 0 {
		idx := models.HasCurrGoods(cartList, currentGoods)
		if idx > -1 {
			cartList[idx].Num += 1
		} else {
			cartList = append(cartList, currentGoods)
		}
	} else {
		cartList = append(cartList, currentGoods)
	}
	models.Cookie.Set(ctx, "cartList", cartList)
	tpl := "default/cart/addCartSuccess.html"
	// ctx.Redirect(http.StatusTemporaryRedirect, "/cart")
	data := gin.H{
		"goods":     goods,
		"colorName": color.ColorName,
	}
	con.Render(ctx, tpl, data)
}

func (CartController) DecCart(ctx *gin.Context) {
	goodsId := ctx.Query("goods_id")
	goodsColor := ctx.Query("goods_color")
	gId, err1 := models.String2Int(goodsId)
	if err1 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     -1,
		})
		return
	}
	var cartList []models.Cart
	models.Cookie.Get(ctx, "cartList", &cartList)
	currGoods := models.Cart{
		Id:         gId,
		GoodsColor: goodsColor,
	}
	idx := models.HasCurrGoods(cartList, currGoods)
	var totalPrice float64 = 0
	for _, goods := range cartList {
		if goods.Checked {
			totalPrice += models.Mul(goods.Price, goods.Num)
		}
	}
	// 数量大于1才允许减少 等于1需要提示
	if idx > -1 && cartList[idx].Num > 1 && cartList[idx].Checked {
		cartList[idx].Num -= 1
		totalPrice -= cartList[idx].Price
		models.Cookie.Set(ctx, "cartList", cartList)
	} else if idx > -1 && cartList[idx].Num == 1 {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     1,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success":     true,
		"num":         cartList[idx].Num,
		"total_price": totalPrice,
		"curr_price":  models.Mul(cartList[idx].Price, cartList[idx].Num),
	})
}

func (CartController) IncCart(ctx *gin.Context) {
	goodId := ctx.Query("goods_id")
	goodsColor := ctx.Query("goods_color")
	gid, err1 := models.String2Int(goodId)
	if err1 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     -1,
		})
		return
	}

	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	currGoods := models.Cart{
		Id:         gid,
		GoodsColor: goodsColor,
	}
	var totalPrice float64 = 0
	for _, goods := range cartList {
		if goods.Checked {
			totalPrice += models.Mul(goods.Price, goods.Num)
		}
	}

	idx := models.HasCurrGoods(cartList, currGoods)
	if idx > -1 && cartList[idx].Num < 99 && cartList[idx].Checked {
		totalPrice += cartList[idx].Price
		cartList[idx].Num += 1
	} else if idx > -1 && cartList[idx].Num == 99 {
		// 最多99个
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     99,
		})
		return
	} else {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     -1,
		})
		return
	}
	models.Cookie.Set(ctx, "cartList", cartList)
	ctx.JSON(http.StatusOK, gin.H{
		"success":     true,
		"num":         cartList[idx].Num,
		"total_price": totalPrice,
		"curr_price":  models.Mul(cartList[idx].Price, cartList[idx].Num),
	})
}

func (CartController) ChangeCart(ctx *gin.Context) {
	goodId := ctx.Query("goods_id")
	goodsColor := ctx.Query("goods_color")
	num := ctx.Query("num")
	gid, err1 := models.String2Int(goodId)
	goodsNum, err2 := models.String2Int(num)
	if err1 != nil && err2 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     -1,
		})
		return
	}

	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	currGoods := models.Cart{
		Id:         gid,
		GoodsColor: goodsColor,
	}

	var totalPrice float64 = 0
	for _, goods := range cartList {
		if goods.Checked {
			totalPrice += models.Mul(goods.Price, goods.Num)
		}
	}

	idx := models.HasCurrGoods(cartList, currGoods)
	if idx > -1 && goodsNum < 100 && goodsNum > 0 && cartList[idx].Checked {
		totalPrice = totalPrice - models.Mul(cartList[idx].Price, cartList[idx].Num) + models.Mul(cartList[idx].Price, goodsNum)
		cartList[idx].Num = goodsNum
	} else if idx > -1 && goodsNum > 99 {
		// 最多99个
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     cartList[idx].Num,
		})
		return
	} else if idx > -1 && goodsNum < 0 {
		// 最少一个
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     cartList[idx].Num,
		})
		return
	} else {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     -1,
		})
		return
	}
	models.Cookie.Set(ctx, "cartList", cartList)
	ctx.JSON(http.StatusOK, gin.H{
		"success":     true,
		"num":         cartList[idx].Num,
		"total_price": totalPrice,
		"curr_price":  models.Mul(cartList[idx].Price, cartList[idx].Num),
	})

}

func (CartController) DelCart(ctx *gin.Context) {
	// "/cart/delCart?goods_id={{$value.Id}}&color={{$value.GoodsColor}}"
	goodId := ctx.Query("goods_id")
	goodsColor := ctx.Query("goods_color")
	gid, _ := models.String2Int(goodId)

	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	currGoods := models.Cart{
		Id:         gid,
		GoodsColor: goodsColor,
	}
	idx := models.HasCurrGoods(cartList, currGoods)
	if idx > -1 {
		cartList = append(cartList[:idx], cartList[(idx+1):]...)
	}
	fmt.Println(cartList)
	models.Cookie.Set(ctx, "cartList", cartList)
	ctx.Redirect(http.StatusFound, "/cart")
}

func (CartController) ChooseGoods(ctx *gin.Context) {
	goodId := ctx.Query("goods_id")
	goodsColor := ctx.Query("goods_color")
	gid, err1 := models.String2Int(goodId)
	if err1 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"num":     -1,
		})
		return
	}

	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	currGoods := models.Cart{
		Id:         gid,
		GoodsColor: goodsColor,
	}
	var totalPrice float64 = 0
	choosed := 0
	for _, goods := range cartList {
		if goods.Checked {
			totalPrice += models.Mul(goods.Price, goods.Num)
			choosed++
		}
	}
	idx := models.HasCurrGoods(cartList, currGoods)

	if idx > -1 && cartList[idx].Checked {
		totalPrice -= cartList[idx].Price * float64(cartList[idx].Num)
		cartList[idx].Checked = false
		choosed--
	} else if idx > -1 && !cartList[idx].Checked {
		totalPrice += cartList[idx].Price * float64(cartList[idx].Num)
		cartList[idx].Checked = true
		choosed++
	}
	models.Cookie.Set(ctx, "cartList", cartList)
	ctx.JSON(http.StatusOK, gin.H{
		"success":     true,
		"total_price": totalPrice,
		"choosed":     choosed,
	})
}

func (CartController) CheckedAll(ctx *gin.Context) {
	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	var totalPrice float64 = 0
	for i := range cartList {
		cartList[i].Checked = true
		totalPrice += models.Mul(cartList[i].Price, cartList[i].Num)
	}
	models.Cookie.Set(ctx, "cartList", cartList)
	ctx.JSON(http.StatusOK, gin.H{
		"totalPrice": totalPrice,
	})
}

func (CartController) UncheckedAll(ctx *gin.Context) {
	cartList := []models.Cart{}
	models.Cookie.Get(ctx, "cartList", &cartList)
	for i := range cartList {
		cartList[i].Checked = false
	}
	models.Cookie.Set(ctx, "cartList", cartList)
}
