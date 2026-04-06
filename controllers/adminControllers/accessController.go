package admincontrollers

import (
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AccessController struct {
	BaseController
}

func (con AccessController) Index(ctx *gin.Context) {
	accessList := []models.Access{}
	// 关联排序
	models.DB.Where("module_id=?", 0).Preload("AccessItem", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort DESC")
	}).Order("sort DESC").Find(&accessList)
	// fmt.Printf("%#v", accessList)
	ctx.HTML(http.StatusOK, "admin/access/index.html",
		gin.H{
			"accessList": accessList,
		})
}

func (con AccessController) Add(ctx *gin.Context) {
	// 获取顶级模块
	accessList := []models.Access{}
	err := models.DB.Where("module_id=?", 0).Find(&accessList).Error
	if err != nil {
		con.Error(ctx, "get super module error", "/admin/access")
		return
	}
	ctx.HTML(http.StatusOK, "admin/access/add.html",
		gin.H{
			"accessList": accessList,
		})
}

func (con AccessController) DoAdd(ctx *gin.Context) {
	module_name := strings.Trim(ctx.PostForm("module_name"), " ")
	module_type := strings.Trim(ctx.PostForm("type"), " ")
	action_name := strings.Trim(ctx.PostForm("action_name"), " ")
	url := strings.Trim(ctx.PostForm("url"), " ")
	module_id := strings.Trim(ctx.PostForm("module_id"), " ")
	sort1 := strings.Trim(ctx.PostForm("sort"), "")
	description := strings.Trim(ctx.PostForm("description"), " ")
	status := strings.Trim(ctx.PostForm("status"), " ")

	moduleType, err1 := models.String2Int(module_type)
	moduleId, err2 := models.String2Int(module_id)
	sort2, err3 := models.String2Int(sort1)
	status1, err4 := models.String2Int(status)
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		con.Error(ctx, "data error", "/admin/access/add")
		return
	}

	if module_name == "" {
		con.Error(ctx, "module name is none", "/admin/access/add")
		return
	}

	tempAccess := []models.Access{}
	models.DB.Where("module_id=? AND action_name=? AND type=?", moduleId, action_name, moduleType).Find(&tempAccess)
	if len(tempAccess) >= 1 {
		con.Error(ctx, "name duplicate", "/admin/access/add")
		return
	}
	access := models.Access{
		ModuleName:  module_name,
		ActionName:  action_name,
		Url:         url,
		Description: description,
		Type:        moduleType,
		ModuleId:    moduleId,
		Sort:        sort2,
		Status:      status1,
		AddTime:     int(models.GetUnix()),
	}
	err := models.DB.Create(&access).Error
	if err != nil {
		con.Error(ctx, "add error", "/admin/access/add")
		return
	}
	con.Success(ctx, "add success", "/admin/access")
}

func (con AccessController) Edit(ctx *gin.Context) {
	// 获取修改的数据
	id, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/access")
		return
	}
	access := models.Access{Id: id}
	models.DB.Find(&access)
	// 获取顶级模块
	accessList := []models.Access{}
	models.DB.Where("module_id=?", 0).Find(&accessList)
	ctx.HTML(http.StatusOK, "admin/access/edit.html",
		gin.H{
			"accessList": accessList,
			"access":     access,
		})
}

func (con AccessController) DoEdit(ctx *gin.Context) {
	id1 := ctx.PostForm("id")
	module_name := strings.Trim(ctx.PostForm("module_name"), " ")
	module_type := strings.Trim(ctx.PostForm("type"), " ")
	action_name := strings.Trim(ctx.PostForm("action_name"), " ")
	url := strings.Trim(ctx.PostForm("url"), " ")
	module_id := strings.Trim(ctx.PostForm("module_id"), " ")
	sort1 := strings.Trim(ctx.PostForm("sort"), "")
	description := strings.Trim(ctx.PostForm("description"), " ")
	status := strings.Trim(ctx.PostForm("status"), " ")

	moduleType, err1 := models.String2Int(module_type)
	moduleId, err2 := models.String2Int(module_id)
	sort2, err3 := models.String2Int(sort1)
	status1, err4 := models.String2Int(status)
	id, err5 := models.String2Int(id1)
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil {
		con.Error(ctx, "data error", "/admin/access/edit?id="+models.Int2String(id))
		return
	}

	if module_name == "" {
		con.Error(ctx, "module name is none", "/admin/access/edit?id="+models.Int2String(id))
		return
	}
	access := models.Access{Id: id}
	models.DB.Find(&access)
	tempAccess := []models.Access{}
	models.DB.Where("module_id=? AND action_name=? AND type=?", moduleId, action_name, moduleType).Find(&tempAccess)
	if len(tempAccess) > 1 || (len(tempAccess) == 1 && tempAccess[0].ModuleName != module_name) {
		con.Error(ctx, "name duplicate", "/admin/access/edit?id="+models.Int2String(id))
		return
	}
	access.ModuleName = module_name
	access.Type = moduleType
	access.ActionName = action_name
	access.Url = url
	access.ModuleId = moduleId
	access.Sort = sort2
	access.Description = description
	access.Status = status1
	err := models.DB.Save(&access).Error
	if err != nil {
		con.Error(ctx, "edit error", "/admin/access/edit?id="+models.Int2String(id))
		return
	}
	con.Success(ctx, "edit success", "/admin/access")
}

func (con AccessController) Delete(ctx *gin.Context) {
	// 删除操作和菜单（由于没有菜单与操作的对应关系，因此默认两者独立）不会影响任何，只需要删除即可
	// --------删除顶级模块需要同步删除模块下的所有菜单与操作
	// 需求更改，顶级模块下有操作或者菜单不删
	id, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/access")
		return
	}
	access := models.Access{Id: id}
	models.DB.Find(&access)
	moduleId := access.ModuleId
	if moduleId == 0 {
		accessList := []models.Access{}
		models.DB.Where("module_id=?", access.Id).Find(&accessList)
		// rx := models.DB.Begin()
		// defer func() {
		// 	if r := recover(); r != nil {
		// 		rx.Rollback()
		// 	}
		// }()
		// for _, v := range accessList {
		// 	err2 := rx.Delete(&v).Error
		// 	if err2 != nil {
		// 		con.Error(ctx, "delete error", "/admin/access")
		// 		rx.Rollback()
		// 		return
		// 	}
		// }
		// err3 := rx.Commit().Error
		// if err3 != nil {
		// 	con.Error(ctx, "delete error", "/admin/access")
		// 	return
		// }
		if len(accessList) > 0 {
			con.Error(ctx, "have more manues or doList", "/admin/access")
			return
		}
	}
	err4 := models.DB.Delete(&access).Error
	if err4 != nil {
		con.Error(ctx, "delete error", "/admin/access")
		return
	}
	con.Success(ctx, "delete "+access.ActionName+" success", "/admin/access")
}
