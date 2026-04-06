package mian_test

import (
	"context"
	"fmt"
	"math"
	"testing"
)

var ctx = context.Background()

// func Test(t *testing.T) {
// 	// 链接redis数据库
// 	rdb := redis.NewClient(&redis.Options{
// 		Addr:     "localhost:6379",
// 		Password: "",
// 		DB:       0,
// 	})
// 	_, err := rdb.Ping(ctx).Result()
// 	if err != nil {
// 		fmt.Println("redis connection error")
// 	}
// 	// 操作字符串
// 	err = rdb.Set(ctx, "name", "zsss", time.Second*60).Err()
// 	if err != nil {
// 		fmt.Println("set data error")
// 	}
// 	username, err1 := rdb.Get(ctx, "name").Result()
// 	fmt.Println(username, err1)

// 	// 操作列表
// 	rdb.LPush(ctx, "hobby", "eat", "run")
// 	rdb.Expire(ctx, "hobby", 30*time.Second)
// 	hobby, _ := rdb.LRange(ctx, "hobby", 0, -1).Result()
// 	fmt.Println(hobby)

// 	// 操作集合
// 	rdb.SAdd(ctx, "h1", "eee", "aaaa", "ccc")
// 	rdb.Expire(ctx, "h1", 30*time.Second)
// 	h1, _ := rdb.SMembers(ctx, "h1").Result()
// 	fmt.Println(h1)
// 	// 操作hash对象
// 	rdb.HMSet(ctx, "testhash", map[string]string{
// 		"username": "zss",
// 		"age":      "20",
// 	})
// 	rdb.Expire(ctx, "testhash", 30*time.Second)
// 	testHash, _ := rdb.HGetAll(ctx, "testhash").Result()
// 	fmt.Println(testHash)
// 	fmt.Println(testHash["username"])
// 	rdb.Del(ctx, "name", "hobby")

// 	// pubsub := rdb.Subscribe(ctx, "ch1")
// 	// go func() {
// 	// 	rdb.Publish(ctx, "ch1", time.Now())
// 	// 	time.Sleep(5 * time.Second)
// 	// }()
// 	// ch := pubsub.Channel()
// 	// for msg := range ch {
// 	// 	fmt.Println(msg.Channel, msg.Payload)
// 	// }
// }

func Test(t *testing.T) {
	// md := []byte("###test")
	// str := markdown.ToHTML(md, nil, nil)
	// fmt.Println(string(str))
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	res := [][]string{}
	wordMap := map[int]int{}
	for _, str := range strs {
		var tmpRes float64 = 0
		for _, c := range []byte(str) {
			tmpRes += math.Pow(2.0, float64(c-'a'))
			_, ok := wordMap[int(tmpRes)]
			if ok {
				res[wordMap[int(tmpRes)]] = append(res[wordMap[int(tmpRes)]], str)
			} else {
				tmpSlice := []string{str}
				wordMap[int(tmpRes)] = len(res)
				res = append(res, tmpSlice)
			}
		}
	}
	fmt.Println(res)

}
