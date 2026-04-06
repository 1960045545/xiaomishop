package routers

import (
	defaultcontrollers "xiaomishop/controllers/defaultControllers"

	"github.com/gin-gonic/gin"
)

func DefaultRoutersInit(r *gin.Engine) {
	defaultRouters := r.Group("/")
	{
		defaultRouters.GET("/", defaultcontrollers.DefaultController{}.Index)

		defaultRouters.GET("/category", defaultcontrollers.ProductController{}.Category)
		defaultRouters.GET("/detail", defaultcontrollers.ProductController{}.Detail)
		defaultRouters.POST("/detail/getimageList", defaultcontrollers.ProductController{}.GetImageList)

		defaultRouters.GET("/cart", defaultcontrollers.CartController{}.Cart)
		defaultRouters.GET("/cart/add", defaultcontrollers.CartController{}.AddCart)
		defaultRouters.GET("/cart/desCart", defaultcontrollers.CartController{}.DecCart)
		defaultRouters.GET("/cart/incCart", defaultcontrollers.CartController{}.IncCart)
		defaultRouters.GET("/cart/changeCart", defaultcontrollers.CartController{}.ChangeCart)

		defaultRouters.GET("/cart/checkedAll", defaultcontrollers.CartController{}.CheckedAll)
		defaultRouters.GET("/cart/uncheckedAll", defaultcontrollers.CartController{}.UncheckedAll)
		defaultRouters.GET("/cart/delCart", defaultcontrollers.CartController{}.DelCart)
		defaultRouters.GET("/cart/chooseGoods", defaultcontrollers.CartController{}.ChooseGoods)

	}
}
