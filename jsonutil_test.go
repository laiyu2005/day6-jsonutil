package main

import (
	"testing"
)

func TestSafeParseJSON(t *testing.T) {
	_, err := safeParseJSON([]byte(`{"age":-5}`))
	if err == nil {
		t.Fatal("期望错误，却成功")
	}
	t.Log("收到预期错误:", err)
}

func TestDivideWithRecover(t *testing.T) {
	res, err := divideWithRecover(10, 0)
	if err == nil {
		t.Fatal("期望 panic 被捕获")
	}
	t.Log("捕获 panic:", err)
	t.Log("结果值:", res)
}
