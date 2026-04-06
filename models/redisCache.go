package models

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gopkg.in/ini.v1"
)

var RedisDB *redis.Client
var ctx1 = context.Background()

func init() {
	config, _ := ini.Load("./conf/app.ini")
	ip := config.Section("redis").Key("ip").String()
	port := config.Section("redis").Key("port").String()
	redisEnable := config.Section("redis").Key("redisEnable").String()
	if redisEnable == "true" {
		RedisDB = redis.NewClient(&redis.Options{
			Addr:     ip + ":" + port,
			Password: "",
			DB:       0,
		})
		_, err := RedisDB.Ping(ctx1).Result()
		if err != nil {
			fmt.Println(err)
		}
	}
}

type cacheDB struct{}

func (cacheDB) Set(key string, value any, expiration int) {
	v, err := json.Marshal(value)
	if err != nil {
		fmt.Println(err)
	}
	RedisDB.Set(ctx1, key, string(v), time.Duration(expiration)*time.Second)
}

func (cacheDB) Get(key string, obj any) bool {
	v, err := RedisDB.Get(ctx1, key).Result()
	if err == nil && v != "" {
		err1 := json.Unmarshal([]byte(v), obj)
		return err1 == nil
	}
	return false
}

func (cacheDB) Clear() bool {
	_, err := RedisDB.FlushAll(ctx1).Result()
	return err == nil
}

var CacheDB = &cacheDB{}
