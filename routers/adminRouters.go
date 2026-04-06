package routers

import (
	admincontrollers "xiaomishop/controllers/adminControllers"
	"xiaomishop/middlerwares"

	"github.com/gin-gonic/gin"
)

func AdminRoutersInit(r *gin.Engine) {
	// 判断当前用户是否有访问菜单的权限，即防止用户直接通过url访问权限界面
	adminRouters := r.Group("/admin", middlerwares.InitAdminMiddleware)
	{
		adminRouters.GET("/", admincontrollers.MainController{}.Index)
		adminRouters.GET("/welcome", admincontrollers.MainController{}.Success)
		adminRouters.GET("/clearCache", admincontrollers.MainController{}.ClearCache)
		adminRouters.GET("/changeStatus", admincontrollers.MainController{}.ChangeStatus)
		adminRouters.GET("/changeNum", admincontrollers.MainController{}.ChNum)

		adminRouters.GET("/login", admincontrollers.LoginController{}.Index)
		adminRouters.GET("/captcha", admincontrollers.LoginController{}.Captcha)
		adminRouters.POST("/doLogin", admincontrollers.LoginController{}.DoLogin)
		adminRouters.GET("/exitLogin", admincontrollers.LoginController{}.ExitLogin)

		adminRouters.GET("/manager", admincontrollers.ManagerController{}.Index)
		adminRouters.GET("/manager/add", admincontrollers.ManagerController{}.Add)
		adminRouters.POST("/manager/doAdd", admincontrollers.ManagerController{}.DoAdd)
		adminRouters.GET("/manager/edit", admincontrollers.ManagerController{}.Edit)
		adminRouters.POST("/manager/doEdit", admincontrollers.ManagerController{}.DoEdit)
		adminRouters.GET("/manager/delete", admincontrollers.ManagerController{}.Delete)

		adminRouters.GET("/focus", admincontrollers.FocusController{}.Index)
		adminRouters.GET("/focus/add", admincontrollers.FocusController{}.Add)
		adminRouters.POST("/focus/doAdd", admincontrollers.FocusController{}.DoAdd)
		adminRouters.GET("/focus/edit", admincontrollers.FocusController{}.Edit)
		adminRouters.POST("/focus/doEdit", admincontrollers.FocusController{}.DoEdit)
		adminRouters.GET("/focus/delete", admincontrollers.FocusController{}.Delete)

		adminRouters.GET("/role", admincontrollers.RoleController{}.Index)
		adminRouters.GET("/role/add", admincontrollers.RoleController{}.Add)
		adminRouters.POST("/role/doAdd", admincontrollers.RoleController{}.DoAdd)
		adminRouters.GET("/role/edit", admincontrollers.RoleController{}.Edit)
		adminRouters.POST("/role/doEdit", admincontrollers.RoleController{}.DoEdit)
		adminRouters.GET("/role/delete", admincontrollers.RoleController{}.Delete)
		adminRouters.GET("/role/auth", admincontrollers.RoleController{}.Auth)
		adminRouters.POST("/role/doAuth", admincontrollers.RoleController{}.DoAuth)

		adminRouters.GET("/access", admincontrollers.AccessController{}.Index)
		adminRouters.GET("/access/add", admincontrollers.AccessController{}.Add)
		adminRouters.POST("/access/doAdd", admincontrollers.AccessController{}.DoAdd)
		adminRouters.GET("/access/edit", admincontrollers.AccessController{}.Edit)
		adminRouters.POST("/access/doEdit", admincontrollers.AccessController{}.DoEdit)
		adminRouters.GET("/access/delete", admincontrollers.AccessController{}.Delete)

		adminRouters.GET("/goodsCate", admincontrollers.GoodsCateController{}.Index)
		adminRouters.GET("/goodsCate/add", admincontrollers.GoodsCateController{}.Add)
		adminRouters.POST("/goodsCate/doAdd", admincontrollers.GoodsCateController{}.DoAdd)
		adminRouters.GET("/goodsCate/edit", admincontrollers.GoodsCateController{}.Edit)
		adminRouters.POST("/goodsCate/doEdit", admincontrollers.GoodsCateController{}.DoEdit)
		adminRouters.GET("/goodsCate/delete", admincontrollers.GoodsCateController{}.Delete)

		adminRouters.GET("/goodsType", admincontrollers.GoodsTypeController{}.Index)
		adminRouters.GET("/goodsType/add", admincontrollers.GoodsTypeController{}.Add)
		adminRouters.POST("/goodsType/doAdd", admincontrollers.GoodsTypeController{}.DoAdd)
		adminRouters.GET("/goodsType/edit", admincontrollers.GoodsTypeController{}.Edit)
		adminRouters.POST("/goodsType/doEdit", admincontrollers.GoodsTypeController{}.DoEdit)
		adminRouters.GET("/goodsType/delete", admincontrollers.GoodsTypeController{}.Delete)

		adminRouters.GET("/goodsType/attribute", admincontrollers.GoodsTypeAttributeController{}.Index)
		adminRouters.GET("/goodsType/attribute/add", admincontrollers.GoodsTypeAttributeController{}.Add)
		adminRouters.POST("/goodsType/attribute/doAdd", admincontrollers.GoodsTypeAttributeController{}.DoAdd)
		adminRouters.GET("/goodsType/attribute/edit", admincontrollers.GoodsTypeAttributeController{}.Edit)
		adminRouters.POST("/goodsType/attribute/doEdit", admincontrollers.GoodsTypeAttributeController{}.DoEdit)
		adminRouters.GET("/goodsType/attribute/delete", admincontrollers.GoodsTypeAttributeController{}.Delete)

		adminRouters.GET("/goods", admincontrollers.GoodsController{}.Index)
		adminRouters.GET("/goods/add", admincontrollers.GoodsController{}.Add)
		adminRouters.GET("/goods/edit", admincontrollers.GoodsController{}.Edit)
		adminRouters.GET("/goods/delete", admincontrollers.GoodsController{}.Delete)

		adminRouters.GET("/goods/getTypeAttribute", admincontrollers.GoodsController{}.GetGoodsAttr)
		adminRouters.GET("/goods/changeGoodsImageColor", admincontrollers.GoodsController{}.ChangeGoodsImageColor)
		adminRouters.GET("/goods/deleteImage", admincontrollers.GoodsController{}.DeleteImage)
		adminRouters.POST("/goods/doAdd", admincontrollers.GoodsController{}.DoAdd)
		adminRouters.POST("/goods/doEdit", admincontrollers.GoodsController{}.DoEdit)
		adminRouters.POST("/goods/detail/imageUpload", admincontrollers.GoodsController{}.ImageUpload)
		adminRouters.POST("/goods/photo/imageUpload", admincontrollers.GoodsController{}.ImageUpload)

		adminRouters.GET("/nav", admincontrollers.NavController{}.Index)
		adminRouters.GET("/nav/add", admincontrollers.NavController{}.Add)
		adminRouters.POST("/nav/doAdd", admincontrollers.NavController{}.DoAdd)
		adminRouters.GET("/nav/edit", admincontrollers.NavController{}.Edit)
		adminRouters.POST("/nav/doEdit", admincontrollers.NavController{}.DoEdit)
		adminRouters.GET("/nav/delete", admincontrollers.NavController{}.Delete)

		adminRouters.GET("/setting", admincontrollers.SettingController{}.Index)
		adminRouters.POST("/setting/doEdit", admincontrollers.SettingController{}.DoEdit)
	}
}
