package main

import (
	"fmt"
	"math/rand"
	"regexp"
	"sync"
	"time"
)

func checkMobileNumber(number string) bool {
	regRuler := "^1[3-9]{1}\\d{9}$"

	reg := regexp.MustCompile(regRuler)

	return reg.MatchString(number)
}
func checkInterval(t time.Time) {
	remain := int(60 - time.Since(t).Seconds())
	if remain > 0 {
		fmt.Printf("请在%d秒后重新获取验证码", remain)
	}
}

type UserRequest struct {
	Count int
	Date  time.Time
}

var (
	mu           sync.Mutex
	userRequests = make(map[string]*UserRequest)
)

func getCode(number string) (string, error) {
	mu.Lock()
	defer mu.Unlock()

	today := time.Now().Truncate(24 * time.Hour)
	if _, exists := userRequests[number]; !exists {
		userRequests[number] = &UserRequest{Count: 0, Date: today}
	}
	userReq := userRequests[number]

	if userReq.Date.Before(today) {
		userReq.Count = 0
		userReq.Date = today
	}

	if userReq.Count >= 5 {
		return "", fmt.Errorf("今日获取验证码次数已达上限")
	}
	userReq.Count++
	return fmt.Sprintf("%06v", rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000000)), nil

}

func main() {
	var mobilenumber string
	var number string
	var generatedCode string
	fmt.Println("请输入手机号：")
	fmt.Scanln(&mobilenumber)
	for {
		if checkMobileNumber(mobilenumber) {
			fmt.Println("1.输入验证码进行登录 2.获取验证码")
			break
		} else {
			fmt.Println("手机号格式错误,请重新输入：")
			fmt.Scanln(&mobilenumber)
			continue
		}
	}
	for {
		generatedCode = fmt.Sprintf("%06v", rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000000))
		fmt.Println("验证码为:", generatedCode)
		getCode(number)
		t1 := time.Now()
		fmt.Println("请输入验证码登录：")
		fmt.Scanln(&number)
		if time.Since(t1) >= 5*time.Minute {
			fmt.Println("验证码已过期，请重新获取")
			generatedCode = ""
			continue
		}
		if number == generatedCode {
			fmt.Println("登录成功")
			generatedCode = ""
			break
		} else {
			fmt.Println("验证码错误")
			if time.Since(t1) <= 60*time.Second {
				checkInterval(t1)
			}
			continue
		}

	}

}
