package models

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

type ginCookie struct{}

func (ginCookie) Set(ctx *gin.Context, key string, value any) {
	val, _ := json.Marshal(value)
	ctx.SetCookie(key, string(val), 3600, "/", "localhost", false, true)
}

func (ginCookie) Get(ctx *gin.Context, key string, obj any) bool {
	value, err := ctx.Cookie(key)
	if err == nil && value != "" && value != "[]" {
		err2 := json.Unmarshal([]byte(value), obj)
		return err2 == nil
	}
	return false
}

var Cookie = &ginCookie{}
