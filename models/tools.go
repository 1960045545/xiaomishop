package models

import (
	"crypto/md5"
	"errors"
	"fmt"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"
	"time"

	"context"
	"flag"
	"log"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
	"github.com/gomarkdown/markdown"
	"gopkg.in/ini.v1"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
)

// 时间戳转换成日期
func UnixToTime(timestamp int) string {
	t := time.Unix(int64(timestamp), 0)
	return t.Format("2006-01-02 15:04:05")
}

// 日期转换成时间戳 2020-05-02 15:04:05
func DateToUnix(str string) int64 {
	template := "2006-01-02 15:04:05"
	t, err := time.ParseInLocation(template, str, time.Local)
	if err != nil {
		return 0
	}
	return t.Unix()
}

// 获取时间戳
func GetUnix() int64 {
	return time.Now().Unix()
}

func GetUnixNano() int64 {
	return time.Now().UnixNano()
}

// 获取当前的日期
func GetDate() string {
	template := "2006-01-02 15:04:05"
	return time.Now().Format(template)
}

// 获取年月日
func GetDay() string {
	template := "20060102"
	return time.Now().Format(template)
}

func Md5(str string) string {
	h := md5.New()
	io.WriteString(h, str)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// 字符串解析HTML
func Str2HTML(str string) template.HTML {
	return template.HTML(str)
}

func String2Int(str string) (int, error) {
	n, err := strconv.Atoi(str)
	return n, err
}

func Int2String(n int) string {
	str := strconv.Itoa(n)
	return str
}

func String2Float(str string) (float64, error) {
	n, err := strconv.ParseFloat(str, 64)
	return n, err
}

func Float2String(n float64) string {
	str := strconv.FormatFloat(n, 'f', 2, 64)
	return str
}

// 格式化图片
func FormatImage(str string) string {
	if GetOssStatus() == 1 {
		config, err := ini.Load("./config/app.ini")
		if err != nil {
			fmt.Println("error")
			os.Exit(1)
		}
		domain := config.Section("oss").Key("oss_domain").String()
		return domain + str
	}
	if str[0] != '/' {
		return "/" + str
	}
	return str
}

// 通过列名获得设置的值 columnName即属性名
func GetSettingFromColumn(columnName string) string {
	setting := Setting{}
	DB.First(&setting)
	v := reflect.ValueOf(setting)
	val := v.FieldByName(columnName).String()
	return val
}

// 获取oss的状态
func GetOssStatus() int {
	cofig, iniErr := ini.Load("./conf/app.ini")
	if iniErr != nil {
		fmt.Println("err")
		os.Exit(1)
	}
	ossStatusStr := cofig.Section("oss").Key("status").String()
	ossStatus, _ := String2Int(ossStatusStr)
	return ossStatus
}

func SaveImgFile(ctx *gin.Context, picName string) (string, error) {
	if GetOssStatus() == 0 {
		return LocalSaveImgFile(ctx, picName)
	}
	return OssSaveImgFile(ctx, picName)
}

func LocalSaveImgFile(ctx *gin.Context, picName string) (string, error) {
	file, err := ctx.FormFile(picName)
	if err != nil {
		// 不上传文件默认为空
		if err.Error() == "http: no such file" {
			return "", nil
		}
		ctx.String(http.StatusOK, "file error")
		return "file error", err
	}
	fileName := file.Filename
	// 判断文件是否合法
	sufMap := map[string]bool{
		"jpg":  true,
		"png":  true,
		"gif":  true,
		"jpeg": true,
	}
	spliteFileName := strings.Split(fileName, ".")
	if _, ok := sufMap[spliteFileName[1]]; !ok {
		ctx.String(http.StatusOK, "type error")
		return "type error", errors.New("type error")
	}
	todayFolder := "./static/upload/" + picName + "/" + GetDay()
	err5 := os.MkdirAll(todayFolder, 0666)
	if err5 != nil {
		ctx.String(http.StatusOK, "create dir error")
		return "error", err5
	}
	focusImg := strconv.FormatInt(GetUnixNano(), 10) + "." + spliteFileName[1]
	dst := path.Join(todayFolder, focusImg)
	ctx.SaveUploadedFile(file, dst)
	return dst, nil
}

func OssUpload(file *multipart.FileHeader, dst string) (string, error) {
	var (
		region     string // 存储区域
		bucketName string // 存储空间名称
		objectName string // 对象名称
	)

	// init函数用于初始化命令行参数
	func() {
		flag.StringVar(&region, "region", "", "The region in which the bucket is located.")
		flag.StringVar(&bucketName, "bucket", "", "The name of the bucket.")
		flag.StringVar(&objectName, "object", "", "The name of the object.")
	}()

	// 解析命令行参数
	flag.Parse()

	// 检查bucket名称是否为空
	if len(bucketName) == 0 {
		flag.PrintDefaults()
		log.Fatalf("invalid parameters, bucket name required")
	}

	// 检查region是否为空
	if len(region) == 0 {
		flag.PrintDefaults()
		log.Fatalf("invalid parameters, region required")
	}

	// 检查object名称是否为空
	if len(objectName) == 0 {
		flag.PrintDefaults()
		log.Fatalf("invalid parameters, object name required")
	}

	// 加载默认配置并设置凭证提供者和区域
	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider()).
		WithRegion(region)

	// 创建OSS客户端
	client := oss.NewClient(cfg)

	// 填写要上传的本地文件路径和文件名称，例如 /Users/localpath/exampleobject.txt
	localFile := file.Filename

	// 创建上传对象的请求
	putRequest := &oss.PutObjectRequest{
		Bucket:       oss.Ptr(bucketName),      // 存储空间名称
		Key:          oss.Ptr(objectName),      // 对象名称
		StorageClass: oss.StorageClassStandard, // 指定对象的存储类型为标准存储
		Acl:          oss.ObjectACLPrivate,     // 指定对象的访问权限为私有访问
		Metadata: map[string]string{
			"yourMetadataKey1": "yourMetadataValue1", // 设置对象的元数据
		},
	}

	// 执行上传对象的请求
	result, err := client.PutObjectFromFile(context.TODO(), putRequest, localFile)
	if err != nil {
		log.Fatalf("failed to put object from file %v", err)
	}

	// 打印上传对象的结果
	log.Printf("put object from file result:%#v\n", result)

	return dst, nil
}

// 上传oss服务器
func OssSaveImgFile(ctx *gin.Context, picName string) (string, error) {
	file, err := ctx.FormFile(picName)
	if err != nil {
		// 不上传文件默认为空
		if err.Error() == "http: no such file" {
			return "", nil
		}
		ctx.String(http.StatusOK, "file error")
		return "file error", err
	}
	fileName := file.Filename
	// 判断文件是否合法
	sufMap := map[string]bool{
		"jpg":  true,
		"png":  true,
		"gif":  true,
		"jpeg": true,
	}
	spliteFileName := strings.Split(fileName, ".")
	if _, ok := sufMap[spliteFileName[1]]; !ok {
		ctx.String(http.StatusOK, "type error")
		return "type error", errors.New("type error")
	}
	todayFolder := "static/upload/" + picName + "/" + GetDay()

	// 生成文件名称和文件保存目录
	focusImg := strconv.FormatInt(GetUnixNano(), 10) + "." + spliteFileName[1]

	// 执行上传
	dst := path.Join(todayFolder, focusImg)
	OssUpload(file, dst)
	return dst, nil
}

// 生成商品缩略图
func ResizeImage(filepath string) []string {
	pathList := strings.Split(filepath, ".")
	sizeStrList := strings.Split(GetSettingFromColumn("ThumbnailSize"), ",")
	image, err1 := imaging.Open(filepath)
	if err1 != nil {
		fmt.Println(err1)
		return []string{}
	}
	savePathList := []string{}
	for _, str := range sizeStrList {
		size, _ := String2Int(str)
		img := imaging.Resize(image, size, 0, imaging.Lanczos)
		savePath := pathList[0] + "_" + str + "x" + str + "." + pathList[1]
		err2 := imaging.Save(img, savePath)
		savePathList = append(savePathList, savePath)
		if err2 != nil {
			fmt.Println(err2.Error())
			return []string{}
		}
	}
	return savePathList
}

// 生成商品裁剪图
func ThumbnailImage(filepath string) []string {
	pathList := strings.Split(filepath, ".")
	sizeStrList := strings.Split(GetSettingFromColumn("ThumbnailSize"), ",")
	image, err1 := imaging.Open(filepath)
	if err1 != nil {
		fmt.Println(err1)
		return []string{}
	}
	savePathList := []string{}
	for _, str := range sizeStrList {
		size, _ := String2Int(str)
		img := imaging.Thumbnail(image, size, size-100, imaging.Lanczos)
		savePath := pathList[0] + "_" + str + "x" + str + "." + pathList[1]
		err2 := imaging.Save(img, savePath)
		savePathList = append(savePathList, savePath)
		if err2 != nil {
			fmt.Println(err2.Error())
			return []string{}
		}
	}
	return savePathList
}

func Sub(num1 int, num2 int) int {
	return num1 - num2
}

func SubString(str string, start int, end int) string {
	rs := []rune(str)
	if start > end {
		start, end = end, start
	}
	if start < 0 || start > len(rs) {
		start = 0
	}
	if end < 0 || end > len(rs) {
		end = len(rs)
	}
	if start > 0 && end < len(rs) {
		return "..." + string(rs[start:end]) + "..."
	} else if start > 0 && end == len(rs) {
		return "..." + string(rs[start:end])
	}
	return string(rs[start:end+1]) + "..."
}

// 使用商品分类进行数据库查找时进行判断是否为顶级分类
// 若为顶级分类则把二级分类的商品也一并找出
func GetAllCateId(cateId int) ([]int, bool, GoodsCate) {
	goodsCate := GoodsCate{Id: cateId}
	flag := false
	DB.Find(&goodsCate)
	cateSlice := []int{}
	if goodsCate.Pid == 0 {
		flag = true
		goodsCateList := []GoodsCate{}
		DB.Where("pid=?", cateId).Find(&goodsCateList)
		for _, cate := range goodsCateList {
			cateSlice = append(cateSlice, cate.Id)
		}
	}
	cateSlice = append(cateSlice, cateId)
	return cateSlice, flag, goodsCate
}

func FormatMarkdown(str string) string {
	tmpSlice := strings.Split(str, "\n")
	var s strings.Builder
	for _, tmp := range tmpSlice {
		md := []byte(tmp)
		s.WriteString(string(markdown.ToHTML(md, nil, nil)))
	}
	return string(s.String())
}

func Mul(price float64, num int) float64 {
	return price * float64(num)
}
