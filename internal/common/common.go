package common

import (
	"log"
)

// SafeGoRoutine 安全地在独立 goroutine 中执行函数，捕获并记录 panic。
func SafeGoRoutine(fn func()) {
	go func() {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
			}
		}()
		fn()
	}()
}
