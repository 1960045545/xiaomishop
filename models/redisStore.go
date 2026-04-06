package models

import (
	"context"
	"fmt"
	"time"
)

var ctx2 = context.Background()

const CAPTCHA = "captcha"

type RedisStore struct {
}

func (RedisStore) Set(id string, value string) error {
	key := CAPTCHA + id
	err := RedisDB.Set(ctx2, key, value, time.Minute*2).Err()
	return err
}

func (RedisStore) Get(id string, clear bool) string {
	key := CAPTCHA + id
	val, err := RedisDB.Get(ctx2, key).Result()
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if clear {
		err = RedisDB.Del(ctx2, key).Err()
		if err != nil {
			fmt.Println(err)
			return ""
		}
	}
	return val
}

func (RedisStore) Verify(id, answer string, clear bool) bool {
	v := RedisStore{}.Get(id, clear)
	return v == answer
}
