package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"runtime/debug"
)

// 全局日志记录器
var logger *log.Logger

// Person 结构体：定义JSON解析的目标类型（带JSON标签）
type Person struct {
	Name string `jSON:"name"` // JSON字段名映射（小写）
	Age  int    `json:"age"`  // JSON字段名映射（小写）
}

// safeParseJSON 使用 error 返回，不 panic
func safeParseJSON(data []byte) (Person, error) {
	var p Person
	if err := json.Unmarshal(data, &p); err != nil {
		return Person{}, fmt.Errorf("JSON 解析失败: %w", err)
	}
	if p.Name == "" {
		return Person{}, errors.New("name 不能为空")
	}
	if p.Age < 0 || p.Age > 150 {
		return Person{}, errors.New("age 范围错误")
	}
	return p, nil
}

func initLogger() {
	logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("打开日志文件失败: %v", err)
	}
	// 同时写到 stdout 和文件
	logger = log.New(os.Stdout, "[JSONUTIL] ", log.LstdFlags|log.Lshortfile)
	logger.SetOutput(logFile) // 也可改为 MultiWriter
	// 真正同时写：
	multi := io.MultiWriter(os.Stdout, logFile)
	logger = log.New(multi, "[JSONUTIL] ", log.LstdFlags|log.Lshortfile)
}

// riskyDivide 故意除 0 触发 panic
func riskyDivide(a, b int) int {
	return a / b
}

// divideWithRecover 使用 recover 捕获
func divideWithRecover(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("捕获 panic: %v\n堆栈:\n%s", r, debug.Stack())
		}
	}()
	result = riskyDivide(a, b)
	return
}
func main() {
	initLogger()
	logger.Println("程序启动")

	// 1. JSON 解析演示
	fmt.Println("请输入 JSON 字符串 (例如 {\"name\":\"Alice\",\"age\":30}):")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		data := scanner.Bytes()
		p, err := safeParseJSON(data)
		if err != nil {
			logger.Printf("解析错误: %v", err)
			fmt.Println("错误:", err)
		} else {
			logger.Printf("解析成功: %+v", p)
			fmt.Printf("解析成功: %+v\n", p)
		}
	}

	// 2. panic/recover 演示
	fmt.Println("\n演示 panic/recover：计算 10/0...")
	res, err := divideWithRecover(10, 0)
	if err != nil {
		logger.Printf("除法 panic: %v", err)
		fmt.Println("除法异常:", err)
	} else {
		fmt.Println("结果:", res)
	}

	logger.Println("程序结束")
}
