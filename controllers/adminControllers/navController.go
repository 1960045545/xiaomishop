package admincontrollers

import (
	"math"
	"net/http"
	"strings"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type NavController struct {
	BaseController
}

func (con NavController) Index(ctx *gin.Context) {
	page, _ := models.String2Int(ctx.Query("page"))
	if page == 0 {
		page = 1
	}
	pageSize := 8
	var totalNav int64
	models.DB.Table("nav").Count(&totalNav)
	totalPages := math.Ceil(float64(totalNav) / float64(pageSize))

	navList := []models.Nav{}
	models.DB.Offset((page - 1) * pageSize).Limit(pageSize).Find(&navList)
	if len(navList) == 0 && page > 1 {
		for ; page*pageSize > int(totalNav); page-- {
		}
		ctx.Redirect(http.StatusTemporaryRedirect, "/admin/nav?page="+models.Int2String(page))
	}
	ctx.HTML(http.StatusOK, "admin/nav/index.html",
		gin.H{
			"navList":    navList,
			"totalPages": totalPages,
			"page":       page,
		})

}

func (NavController) Add(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin/nav/add.html", gin.H{})
}

func (con NavController) DoAdd(ctx *gin.Context) {
	title := ctx.PostForm("title")
	position, _ := models.String2Int(ctx.PostForm("position"))
	relation := ctx.PostForm("relation")
	isOpenNew, _ := models.String2Int(ctx.PostForm("is_opennew"))
	navSort, _ := models.String2Int(ctx.PostForm("sort"))
	navStatus, _ := models.String2Int(ctx.PostForm("status"))
	title = strings.Trim(title, " ")

	if title == "" {
		con.Error(ctx, "title is none", "/admin/nav/add")
		return
	}
	nav := models.Nav{
		Title:     title,
		Relation:  relation,
		IsOpennew: isOpenNew,
		Position:  position,
		Sort:      navSort,
		Status:    navStatus,
		AddTime:   int(models.GetUnix()),
	}
	err := models.DB.Create(&nav).Error
	if err != nil {
		con.Error(ctx, "error", "/admin/nav/add")
	} else {
		con.Success(ctx, "add success", "/admin/nav")
	}
}

func (con NavController) Edit(ctx *gin.Context) {
	id := ctx.Query("id")
	idInt, e := models.String2Int(id)
	if e != nil {
		con.Error(ctx, "data error", "/admin/nav")
		return
	}
	id4Nav := models.Nav{
		Id: idInt,
	}
	models.DB.Find(&id4Nav)
	ctx.HTML(http.StatusOK, "admin/nav/edit.html", gin.H{
		"nav": id4Nav,
	})

}

func (con NavController) DoEdit(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.PostForm("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/nav")
		return
	}
	nav := models.Nav{Id: id}
	err2 := models.DB.Find(&nav).Error
	if err2 != nil {
		con.Error(ctx, "nav miss", "/admin/nav/edit?id="+models.Int2String(id))
		return
	}
	title := ctx.PostForm("title")
	position, _ := models.String2Int(ctx.PostForm("position"))
	relation := ctx.PostForm("relation")
	isOpenNew, _ := models.String2Int(ctx.PostForm("is_opennew"))
	navSort, _ := models.String2Int(ctx.PostForm("sort"))
	navStatus, _ := models.String2Int(ctx.PostForm("status"))
	title = strings.Trim(title, " ")

	if title == "" {
		con.Error(ctx, "title is none", "/admin/nav/edit?id="+models.Int2String(id))
		return
	}
	nav.Title = title
	nav.Position = position
	nav.Relation = relation
	nav.IsOpennew = isOpenNew
	nav.Sort = navSort
	nav.Status = navStatus

	err := models.DB.Save(&nav).Error
	if err != nil {
		con.Error(ctx, "error", "/admin/nav/edit?id="+models.Int2String(id))
	} else {
		con.Success(ctx, "edit success", "/admin/nav")
	}

}

func (con NavController) Delete(ctx *gin.Context) {
	id, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/nav")
		return
	}
	nav := models.Nav{Id: id}
	err = models.DB.Delete(&nav).Error
	if err != nil {
		con.Error(ctx, "delete error", "/admin/nav")
	} else {
		con.Success(ctx, "delete success", "/admin/nav")
	}
}
