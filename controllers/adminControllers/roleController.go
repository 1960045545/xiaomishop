package admincontrollers

import (
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type RoleController struct {
	BaseController
}

func (con RoleController) Index(ctx *gin.Context) {
	roleList := []models.Role{}
	err := models.DB.Find(&roleList).Error
	if err != nil {
		con.Error(ctx, "find Error", "/admin")
	} else {
		ctx.HTML(http.StatusOK, "admin/role/index.html",
			gin.H{
				"roleList": roleList,
			})
	}
}

func (RoleController) Add(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin/role/add.html", gin.H{})
}

func (con RoleController) DoAdd(ctx *gin.Context) {
	title := ctx.PostForm("title")
	description := ctx.PostForm("description")
	title = strings.Trim(title, " ")
	description = strings.Trim(description, " ")

	if title == "" {
		con.Error(ctx, "title is none", "/admin/role/add")
		return
	}
	role := models.Role{
		Title:       title,
		Description: description,
		Status:      1,
		AddTime:     int(models.GetUnix()),
	}
	err := models.DB.Create(&role).Error
	if err != nil {
		con.Error(ctx, "error", "/admin/role/add")
	} else {
		con.Success(ctx, "add success", "/admin/role")
	}
}

func (con RoleController) Edit(ctx *gin.Context) {
	id := ctx.Query("id")
	idInt, e := models.String2Int(id)
	if e != nil {
		con.Error(ctx, "data error", "/admin/role")
	} else {
		id4Role := models.Role{
			Id: idInt,
		}
		models.DB.Find(&id4Role)
		ctx.HTML(http.StatusOK, "admin/role/edit.html", gin.H{
			"role": id4Role,
		})
	}
}

func (con RoleController) DoEdit(ctx *gin.Context) {
	title := strings.Trim(ctx.PostForm("title"), " ")
	description := strings.Trim(ctx.PostForm("description"), " ")
	if title == "" {
		con.Error(ctx, "title is none", "/admin/role/edit")
		return
	}
	// 查询数据
	id, err := models.String2Int(ctx.PostForm("id"))
	if err != nil {
		con.Error(ctx, "data error", "/admin/edit")
	}
	role := models.Role{Id: id}
	models.DB.Find(&role)
	role.Title = title
	role.Description = description
	err = models.DB.Save(&role).Error
	if err != nil {
		con.Error(ctx, "edit error", "/admin/role/edit?id="+models.Int2String(id))
	} else {
		con.Success(ctx, "edit success", "/admin/role")
	}
}

func (con RoleController) Delete(ctx *gin.Context) {
	id, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/role")
		return
	}
	role := models.Role{Id: id}
	err = models.DB.Delete(&role).Error
	if err != nil {
		con.Error(ctx, "delete error", "/admin/role")
	} else {
		con.Success(ctx, "delete success", "/admin/role")
	}
}

func (con RoleController) Auth(ctx *gin.Context) {
	roleId, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/role")
		return
	}
	// 授权页面显示所有权限
	accessList := []models.Access{}
	err = models.DB.Where("module_id=?", 0).Preload("AccessItem").Find(&accessList).Error
	if err != nil {
		con.Error(ctx, "find access error", "/admin/role")
		return
	}
	// 当前角色拥有权限显示在页面 将权限id放入map对象
	roleAccessList := []models.RoleAccess{}
	models.DB.Where("role_id=?", roleId).Find(&roleAccessList)
	roleId4AccessIdMap := make(map[int]int)
	for _, v := range roleAccessList {
		roleId4AccessIdMap[v.AccessId] = v.AccessId
	}
	// 循环遍历accessList 判断access是否在map里
	// 使用for range无法改变属性
	// for _, value := range accessList {
	// 	_, ok := roleId4AccessIdMap[value.Id]
	// 	value.Checked = ok
	// 	for _, v := range value.AccessItem {
	// 		_, ok = roleId4AccessIdMap[v.Id]
	// 		v.Checked = ok
	// 	}
	// }
	for i := 0; i < len(accessList); i++ {
		_, ok := roleId4AccessIdMap[accessList[i].Id]
		accessList[i].Checked = ok
		for j := 0; j < len(accessList[i].AccessItem); j++ {
			_, ok = roleId4AccessIdMap[accessList[i].AccessItem[j].Id]
			accessList[i].AccessItem[j].Checked = ok
		}
	}
	// fmt.Println(accessList)
	ctx.HTML(http.StatusOK, "admin/role/auth.html", gin.H{
		"roleId":     roleId,
		"accessList": accessList,
	})
}

func (con RoleController) DoAuth(ctx *gin.Context) {
	roleIdString := ctx.PostForm("roleId")
	roleId, err := models.String2Int(roleIdString)
	if err != nil {
		con.Error(ctx, "role id miss", "/admin/role")
	}
	role := models.Role{Id: roleId}
	models.DB.Find(&role)
	// 获得checkbox使用PostFormArray获得多选的所有数据
	accessIds := ctx.PostFormArray("access_node[]")
	// 增加数据 将对应角色和选择权限放入数据库表中
	// 需要先删除对应角色拥有的权限在进行增加
	rx := models.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			rx.Rollback()
		}
	}()
	roleAccess := models.RoleAccess{}
	err = rx.Where("role_id=?", roleId).Delete(&roleAccess).Error
	if err != nil {
		rx.Rollback()
		con.Error(ctx, "delete error", "/admin/role")
		return
	}
	for _, v := range accessIds {
		accessId, _ := models.String2Int(v)
		roleAccess.RoleId = roleId
		roleAccess.AccessId = accessId
		// rx.Exec("INSERT role_access VALUES(?, ?)", roleId, accessId)
		err := rx.Create(&roleAccess).Error
		if err != nil {
			rx.Rollback()
			con.Error(ctx, "add error", "/admin/role")
			return
		}
	}
	err = rx.Commit().Error
	if err != nil {
		con.Error(ctx, "meet error", "/admin/role/auth?id="+roleIdString)
		return
	}
	con.Success(ctx, "change access success", "/admin/role")
}
