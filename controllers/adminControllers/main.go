package admincontrollers

import (
	"encoding/json"
	"net/http"
	"xiaomishop/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MainController struct {
	BaseController
}

func (con MainController) Index(ctx *gin.Context) {
	// 登录后的用户显示对应权限的模块、菜单、操作
	session := sessions.Default(ctx)
	managerInfoList := session.Get("managerInfo")
	list, ok := managerInfoList.(string)
	if !ok {
		con.Error(ctx, "session error", "/admin/login")
		return
	}
	managerInfo := []byte(list)
	managerInfo = managerInfo[1 : len(managerInfo)-1]
	manager := models.Manager{}
	err := json.Unmarshal(managerInfo, &manager)
	if err != nil {
		con.Error(ctx, "json unmarshl error", "/admin/login")
		return
	}
	roleAccessList := []models.RoleAccess{}
	err = models.DB.Where("role_id=?", manager.RoleId).Find(&roleAccessList).Error
	if err != nil {
		con.Error(ctx, "role id error", "/admin/login")
		return
	}
	roleAccessMap := make(map[int]int)
	for _, v := range roleAccessList {
		roleAccessMap[v.AccessId] = 1
	}
	// 获取所有模块权限与模块，标记其Checked位来确定该登录用户是否有权限
	accessList := []models.Access{}
	//  关联排序
	models.DB.Where("module_id=?", 0).Preload("AccessItem", func(db *gorm.DB) *gorm.DB {
		return db.Order("access.sort DESC")
	}).Order("sort DESC").Find(&accessList)
	if manager.IsSuper == 1 {
		for i := 0; i < len(accessList); i++ {
			accessList[i].Checked = true
			for j := 0; j < len(accessList[i].AccessItem); j++ {
				accessList[i].AccessItem[j].Checked = true
			}
		}
	} else {
		for i := 0; i < len(accessList); i++ {
			_, checked := roleAccessMap[accessList[i].Id]
			accessList[i].Checked = checked
			for j := 0; j < len(accessList[i].AccessItem); j++ {
				_, checked = roleAccessMap[accessList[i].AccessItem[j].Id]
				accessList[i].AccessItem[j].Checked = checked
			}
		}
	}
	ctx.HTML(http.StatusOK, "admin/main/index.html", gin.H{
		"username":   manager.Username, // 用于显示登录用户名
		"accessList": accessList,
	})

}

func (MainController) Success(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin/main/welcome.html", gin.H{})
}

func (con MainController) ChangeStatus(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.Query("id"))
	// 写接口 返回json数据
	if err1 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "id miss",
		})
		return
	}
	table := ctx.Query("table")
	field := ctx.Query("field")
	// ?在gorm只能用于值绑定如"id=?",使用在字段名和表名时不可使用
	sql := "update " + table + " set " + field + " = ABS(" + field + "-1) where id = ?"
	err2 := models.DB.Exec(sql, id).Error
	if err2 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "update error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}

func (MainController) ChNum(ctx *gin.Context) {
	//  {id: dataId, table:table, field:field, value:inputNum}
	id, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"msg":     "id miss",
		})
		return
	}
	table := ctx.Query("table")
	field := ctx.Query("field")
	value, err2 := models.String2Int(ctx.Query("value"))

	if err2 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"msg":     "value miss",
		})
		return
	}
	sql := "update " + table + " set " + field + " = ? where id=?"
	err3 := models.DB.Exec(sql, value, id).Error
	if err3 != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"success": false,
			"msg":     "update error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"msg":     "update success",
	})
}

func (MainController) ClearCache(ctx *gin.Context) {
	flag := models.CacheDB.Clear()
	if !flag {
		ctx.String(http.StatusOK, "flush error")
		return
	}
	ctx.Redirect(http.StatusTemporaryRedirect, "/admin")
}
