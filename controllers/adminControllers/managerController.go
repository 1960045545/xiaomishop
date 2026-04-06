package admincontrollers

import (
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type ManagerController struct {
	BaseController
}

func (ManagerController) Index(ctx *gin.Context) {
	managerList := []models.Manager{}
	models.DB.Preload("Role").Find(&managerList)
	// fmt.Printf("%#v", managerList)
	ctx.HTML(http.StatusOK, "admin/manager/index.html", gin.H{
		"managerList": managerList,
	})
}

func (ManagerController) Add(ctx *gin.Context) {
	// 获取所有角色
	roleList := []models.Role{}
	models.DB.Find(&roleList)
	ctx.HTML(http.StatusOK, "admin/manager/add.html", gin.H{
		"roleList": roleList,
	})
}

func (con ManagerController) DoAdd(ctx *gin.Context) {
	role_id := ctx.PostForm("role_id")
	roleId, err := models.String2Int(role_id)
	if err != nil {
		con.Error(ctx, "id Error", "/admin/manager/add")
		return
	}

	username := strings.Trim(ctx.PostForm("username"), "")
	password := strings.Trim(ctx.PostForm("password"), "")
	email := strings.Trim(ctx.PostForm("email"), "")
	mobile := strings.Trim(ctx.PostForm("mobile"), "")
	if len(username) < 2 || len(password) < 6 {
		con.Error(ctx, "username or passwordlen is faile", "/admin/manager")
		return
	}
	password = models.Md5(password)

	tempManager := []models.Manager{}
	models.DB.Where("username=?", username).Find(&tempManager)
	if len(tempManager) >= 1 {
		con.Error(ctx, "manager exist", "/admin/manager/add")
		return
	}

	manager := models.Manager{
		Username: username,
		Password: password,
		Email:    email,
		Mobile:   mobile,
		RoleId:   roleId,
		Status:   1,
		AddTime:  int(models.GetUnix()),
	}
	err = models.DB.Create(&manager).Error
	if err != nil {
		con.Error(ctx, "add fail", "/admin/manager")
		return
	}
	con.Success(ctx, "add success", "/admin/manager")

}

func (con ManagerController) Edit(ctx *gin.Context) {
	// 获取管理员
	id, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "get id error", "/admin/manager")
		return
	}
	manager := models.Manager{Id: id}
	models.DB.Find(&manager)
	roleList := []models.Role{}
	models.DB.Find(&roleList)
	ctx.HTML(http.StatusOK, "admin/manager/edit.html", gin.H{
		"manager":  manager,
		"roleList": roleList,
	})
}

func (con ManagerController) DoEdit(ctx *gin.Context) {
	username := strings.Trim(ctx.PostForm("username"), " ")
	password := strings.Trim(ctx.PostForm("password"), " ")
	mobile := strings.Trim(ctx.PostForm("mobile"), " ")
	email := strings.Trim(ctx.PostForm("email"), " ")
	role_id := strings.Trim(ctx.PostForm("role_id"), " ")
	id, err := models.String2Int(ctx.PostForm("id"))
	// fmt.Println(id)
	if err != nil {
		con.Error(ctx, "id miss", "/admin/manager/edit?id="+models.Int2String(id))
		return
	}
	manager := models.Manager{Id: id}
	models.DB.Find(&manager)
	roleId, err1 := models.String2Int(role_id)
	if err1 != nil {
		con.Error(ctx, "roleid error", "/admin/manager/edit?id="+models.Int2String(id))
		return
	}
	if password != "" && len(password) < 6 {
		con.Error(ctx, "password too short", "/admin/manager/edit?id="+models.Int2String(id))
		return
	}
	manager.Username = username
	manager.Mobile = mobile
	manager.Email = email
	manager.RoleId = roleId
	if password != "" {
		manager.Password = models.Md5(password)
	}
	err = models.DB.Save(&manager).Error
	if err != nil {
		con.Error(ctx, "edit error", "/admin/manager/edit?id="+models.Int2String(id))
		return
	}
	con.Success(ctx, "edit success", "/admin/manager")
}

func (con ManagerController) Delete(ctx *gin.Context) {
	id, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/manager")
		return
	}
	manager := models.Manager{Id: id}
	err = models.DB.Delete(&manager).Error
	if err != nil {
		con.Error(ctx, "delete error", "/admin/manager")
		return
	}
	con.Success(ctx, "delete success", "/admin/manager")
	// ctx.String(200, "delete")
}
