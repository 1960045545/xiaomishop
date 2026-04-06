package admincontrollers

import (
	"net/http"
	"os"
	"path"
	"xiaomishop/models"

	"github.com/gin-gonic/gin"
)

type GoodsCateController struct {
	BaseController
}

func (con GoodsCateController) Index(ctx *gin.Context) {
	goodsCateList := []models.GoodsCate{}
	err := models.DB.Preload("GoodsCateItems").Where("pid=?", 0).Find(&goodsCateList).Error
	if err != nil {
		con.Error(ctx, "get error", "/admin")
		return
	}
	ctx.HTML(http.StatusOK, "admin/goodsCate/index.html",
		gin.H{
			"goodsCateList": goodsCateList,
		})
}

func (con GoodsCateController) Add(ctx *gin.Context) {
	// 模板需要顶级分类因此需要返回pid=0的分类名称
	goodsCateList := []models.GoodsCate{}
	models.DB.Where("pid=?", 0).Find(&goodsCateList)
	ctx.HTML(http.StatusOK, "admin/goodsCate/add.html",
		gin.H{
			"goodsCateList": goodsCateList,
		})
}

func (con GoodsCateController) DoAdd(ctx *gin.Context) {
	// 获取表单传入数据进行增加
	title := ctx.PostForm("title")
	pid, err1 := models.String2Int(ctx.PostForm("pid"))
	cateImg, err2 := models.SaveImgFile(ctx, "cate_img")
	if len(cateImg) > 0 {
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage(cateImg)
			})
		}
	}
	link := ctx.PostForm("link")
	template := ctx.PostForm("template")
	subTitle := ctx.PostForm("sub_title")
	keywords := ctx.PostForm("keywords")
	description := ctx.PostForm("description")
	cateSort, err3 := models.String2Int(ctx.PostForm("sort"))
	status, err4 := models.String2Int(ctx.PostForm("status"))
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		con.Error(ctx, "get attribute error", "/admin/goodsCate/add")
		return
	}
	tempList := []models.GoodsCate{}
	models.DB.Where("pid=? and title=?", pid, title).Find(&tempList)
	if len(tempList) >= 1 {
		con.Error(ctx, "duplicate add", "/admin/goodsCate/add")
		return
	}
	goodCate := models.GoodsCate{
		Title:       title,
		Pid:         pid,
		CateImg:     cateImg,
		Link:        link,
		Template:    template,
		SubTitle:    subTitle,
		Keywords:    keywords,
		Description: description,
		Sort:        cateSort,
		Status:      status,
		AddTime:     int(models.GetUnix()),
	}
	err5 := models.DB.Create(&goodCate).Error
	if err5 != nil {
		con.Error(ctx, "add Error", "/admin/goodsCate/add")
		return
	}
	con.Success(ctx, "add Success", "/admin/goodsCate")
}

func (con GoodsCateController) Edit(ctx *gin.Context) {
	id, err1 := models.String2Int(ctx.Query("id"))
	if err1 != nil {
		con.Error(ctx, "id miss", "/admin/goodsCate")
		return
	}
	goodsCate := models.GoodsCate{Id: id}
	err2 := models.DB.Find(&goodsCate).Error
	if err2 != nil {
		con.Error(ctx, "goods category miss", "/admin/goodsCate")
		return
	}
	goodsCateList := []models.GoodsCate{}
	err3 := models.DB.Where("pid=?", 0).Find(&goodsCateList).Error
	if err3 != nil {
		con.Error(ctx, "get category error", "/admin/goodsCate")
		return
	}
	ctx.HTML(http.StatusOK, "admin/goodsCate/edit.html",
		gin.H{
			"goodsCate":     goodsCate,
			"goodsCateList": goodsCateList,
		})
}

func (con GoodsCateController) DoEdit(ctx *gin.Context) {
	id, err := models.String2Int(ctx.PostForm("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/goodsCate")
		return
	}
	goodsCate := models.GoodsCate{Id: id}
	err = models.DB.Find(&goodsCate).Error
	if err != nil {
		con.Error(ctx, "get goods category error", "/admin/goodsCate/edit?id="+models.Int2String(id))
		return
	}
	title := ctx.PostForm("title")
	pid, err1 := models.String2Int(ctx.PostForm("pid"))
	cateImg, err2 := models.SaveImgFile(ctx, "cate_img")
	if len(cateImg) > 0 {
		if len(goodsCate.GoodsCateItems) > 0 {
			os.Remove(goodsCate.CateImg)
		}
		goodsCate.CateImg = cateImg
		if models.GetOssStatus() == 0 {
			wg.Go(func() {
				models.ResizeImage(cateImg)
			})
		}
	}
	link := ctx.PostForm("link")
	template := ctx.PostForm("template")
	subTitle := ctx.PostForm("sub_title")
	keywords := ctx.PostForm("keywords")
	description := ctx.PostForm("description")
	cateSort, err3 := models.String2Int(ctx.PostForm("sort"))
	status, err4 := models.String2Int(ctx.PostForm("status"))
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		con.Error(ctx, "get attribute error", "/admin/goodsCate/edit?id="+models.Int2String(id))
		return
	}
	tempList := []models.GoodsCate{}
	models.DB.Where("pid=? and title=?", pid, title).Find(&tempList)
	if len(tempList) > 1 || (len(tempList) == 1 && tempList[0].Id != id) {
		con.Error(ctx, "duplicate name", "/admin/goodsCate/edit?id="+models.Int2String(id))
		return
	}
	goodsCate.Title = title
	goodsCate.Pid = pid
	goodsCate.Link = link
	goodsCate.Template = template
	goodsCate.SubTitle = subTitle
	goodsCate.Keywords = keywords
	goodsCate.Description = description
	goodsCate.Sort = cateSort
	goodsCate.Status = status
	err5 := models.DB.Save(&goodsCate).Error
	if err5 != nil {
		con.Error(ctx, "edit Error", "/admin/goodsCate/edit?id="+models.Int2String(id))
		return
	}
	con.Success(ctx, "edit Success", "/admin/goodsCate")
}

func (con GoodsCateController) Delete(ctx *gin.Context) {
	id, err := models.String2Int(ctx.Query("id"))
	if err != nil {
		con.Error(ctx, "id miss", "/admin/goodsCate")
		return
	}
	goodsCate := models.GoodsCate{Id: id}
	err = models.DB.Preload("").Find(&goodsCate).Error
	filePath := goodsCate.CateImg
	err1 := models.DB.Delete(&goodsCate).Error
	if err1 != nil {
		con.Error(ctx, "delete error", "/admin/goodsCate")
		return
	}
	err2 := os.Remove(path.Join("./", filePath))
	if err2 != nil {
		con.Error(ctx, "delete local error", "/admin/goodsCate")
		return
	}
	con.Success(ctx, "delete success", "/admin/goodsCate")
}
