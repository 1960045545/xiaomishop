package models

import (
	"image/color"

	"github.com/mojocn/base64Captcha"
)

// 保存至内存
// var store = base64Captcha.DefaultMemStore
// 保存至redis进行分布式处理
var store base64Captcha.Store = RedisStore{}

// 获取验证码
func GenerateCapture() (id string, b64s string, answer string, err error) {
	var driver base64Captcha.Driver
	driverString := base64Captcha.DriverString{
		Height:          40,
		Width:           100,
		NoiseCount:      0,
		ShowLineOptions: 2 | 4,
		Length:          4,
		Source:          "1234567890qwertyuioplkjhgfdsazxcvbnm",
		BgColor: &color.RGBA{
			R: 3,
			G: 102,
			B: 214,
			A: 125,
		},
		Fonts: []string{"wqy-microhei.ttc"},
	}
	driver = driverString.ConvertFonts()

	c := base64Captcha.NewCaptcha(driver, store)
	id, b64s, answer, err = c.Generate()
	return id, b64s, answer, err
}

// 验证验证码
func VerifyCapture(id string, verifyValue string) bool {
	if store.Verify(id, verifyValue, true) {
		return true
	}
	return false
}
