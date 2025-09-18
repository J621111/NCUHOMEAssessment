package main

import (
	"fmt"
	"math/rand"
	"regexp"
	"sync"
	"time"
)

type UserRequest struct {
	Count       int
	LastReqTime time.Time
	Code        string
}

var (
	mu           sync.Mutex
	randMu       sync.Mutex
	userRequests = make(map[string]*UserRequest)
)

const (
	codeValidityDuration = 5 * time.Minute
	getCodeInterval      = 60 * time.Second
	maxDailyAttempts     = 5
)

func checkMobileNumber(number string) bool {
	regRuler := "^1[3-9]\\d{9}$"
	reg := regexp.MustCompile(regRuler)
	return reg.MatchString(number)
}

func generateVerificationCode() string {
	randMu.Lock()
	defer randMu.Unlock()
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func sendCode(mobileNumber string) (string, error) {
	mu.Lock()
	defer mu.Unlock()

	userReq, exists := userRequests[mobileNumber]
	if !exists {
		userReq = &UserRequest{}
		userRequests[mobileNumber] = userReq
	}

	today := time.Now().Truncate(24 * time.Hour)
	if userReq.LastReqTime.IsZero() || userReq.LastReqTime.Truncate(24*time.Hour).Before(today) {
		userReq.Count = 0
		userReq.Code = ""
	}

	if userReq.Count >= maxDailyAttempts {
		return "", fmt.Errorf("今日获取验证码次数已达上限，请明天再试")
	}

	if !userReq.LastReqTime.IsZero() && time.Since(userReq.LastReqTime) < getCodeInterval {
		remainingTime := getCodeInterval - time.Since(userReq.LastReqTime)
		return "", fmt.Errorf("请在 %d 秒后重新获取验证码", int(remainingTime.Seconds()))
	}

	newCode := generateVerificationCode()
	userReq.Code = newCode
	userReq.LastReqTime = time.Now()
	userReq.Count++

	fmt.Printf("【模拟发送】验证码已发送至 %s,验证码为：%s\n", mobileNumber, newCode) // 实际应用中不应打印验证码
	return newCode, nil
}

func verifyCode(mobileNumber, inputCode string) error {
	mu.Lock()
	defer mu.Unlock()

	userReq, exists := userRequests[mobileNumber]
	if !exists || userReq.Code == "" {
		return fmt.Errorf("请先获取验证码")
	}

	if time.Since(userReq.LastReqTime) > codeValidityDuration {
		userReq.Code = ""
		return fmt.Errorf("验证码已过期，请重新获取")
	}

	if inputCode != userReq.Code {
		return fmt.Errorf("验证码错误")
	}

	userReq.Code = ""
	return nil
}

func main() {
	var mobileNumber string
	var choice string

	for {
		fmt.Print("请输入手机号：")
		fmt.Scanln(&mobileNumber)
		if checkMobileNumber(mobileNumber) {
			break
		}
		fmt.Println("手机号格式错误，请重新输入。")
	}

	for {
		fmt.Println("\n请选择操作：")
		fmt.Println("1. 输入验证码登录")
		fmt.Println("2. 获取验证码")
		fmt.Println("3. 退出")
		fmt.Print("您的选择是：")
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			var inputCode string
			fmt.Print("请输入您收到的验证码：")
			fmt.Scanln(&inputCode)

			err := verifyCode(mobileNumber, inputCode)
			if err != nil {
				fmt.Printf("登录失败：%v\n", err)
			} else {
				fmt.Println("登录成功！欢迎回来。")
				return
			}
		case "2":
			_, err := sendCode(mobileNumber)
			if err != nil {
				fmt.Printf("获取验证码失败：%v\n", err)
			}

		case "3":
			fmt.Println("感谢使用，再见！")
			return
		default:
			fmt.Println("无效的选择，请重新输入。")
		}
	}
}
