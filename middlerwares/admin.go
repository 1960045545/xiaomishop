package middlerwares

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"xiaomishop/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gopkg.in/ini.v1"
)

func InitAdminMiddleware(ctx *gin.Context) {
	session := sessions.Default(ctx)
	// 权限判定
	// 1.获取url访问地址去除异常值
	pathName := ctx.Request.URL.String()
	pathName = strings.Split(pathName, "?")[0]
	fmt.Println(pathName)
	// 2.获取sesson保存的信息
	managers := []models.Manager{}
	managersStr, ok := session.Get("managerInfo").(string)
	if !ok { // 不是string表示没有登陆
		if pathName != "/admin/login" && pathName != "/admin/doLogin" && pathName != "/admin/captcha" {
			ctx.Redirect(http.StatusTemporaryRedirect, "/admin/login")
		}
	} else {
		err := json.Unmarshal([]byte(managersStr), &managers)
		if err != nil || !(len(managers) == 1 && managers[0].Username != "") {
			if pathName != "/admin/login" && pathName != "/admin/doLogin" && pathName != "/admin/captcha" {
				ctx.Redirect(http.StatusTemporaryRedirect, "/admin/login")
			}
		} else {
			// 登录成功后检测权限
			accessCheck(ctx)
		}
	}
}

// 判断用户拥有访问菜单的权限 防止使用url直接访问
func accessCheck(ctx *gin.Context) {
	session := sessions.Default(ctx)
	managerInfoList := session.Get("managerInfo")
	list, ok := managerInfoList.(string)
	if !ok {
		ctx.Abort()
		return
	}
	managerInfo := []byte(list)
	managerInfo = managerInfo[1 : len(managerInfo)-1]
	manager := models.Manager{}
	err := json.Unmarshal(managerInfo, &manager)
	if err != nil {
		ctx.Abort()
		return
	}
	// 根据当前角色权限创建map表，通过url确定权限id来确定是否有资格访问
	// 超级管理员不需要判断
	var roleAccessMap = make(map[int]int)
	if manager.IsSuper != 1 {
		// 	accessList := []models.Access{}
		// 	models.DB.Find(&accessList)
		// 	for _, v := range accessList {
		// 		roleAccessMap[v.Id] = 1
		// 	}
		// } else {
		roleAccessList := []models.RoleAccess{}
		err = models.DB.Where("role_id=?", manager.RoleId).Find(&roleAccessList).Error
		if err != nil {
			ctx.Abort()
			return
		}
		for _, v := range roleAccessList {
			roleAccessMap[v.AccessId] = 1
		}
		url := ctx.Request.URL.String()
		url = strings.Replace(url, "/admin/", "", 1)
		url = strings.Split(url, "?")[0]
		access := models.Access{}
		//admin首页谁都能访问
		models.DB.Where("url=?", url).Find(&access)
		_, flag := roleAccessMap[access.Id]
		if !flag && (excludeAuthPath(url)) {
			ctx.String(http.StatusOK, "no access")
			ctx.Abort()
		}
	}
}

// 需要排除/admin /admin/welcome /admin/exitLogin这三个
func excludeAuthPath(url string) bool {
	url = "/" + url
	config, err := ini.Load("./conf/app.ini")
	if err != nil {
		fmt.Println("file misss")
		os.Exit(1)
	}
	exludeUrlStrings := config.Section("").Key("excludeAuthPath").String()
	excludeUrlList := strings.Split(exludeUrlStrings, ",")
	excludeUrlMap := make(map[string]int)
	for _, exUrl := range excludeUrlList {
		excludeUrlMap[exUrl] = 1
	}
	fmt.Println(excludeUrlList)
	_, flag := excludeUrlMap[url]
	return !flag
}
