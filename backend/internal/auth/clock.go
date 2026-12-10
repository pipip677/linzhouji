package auth

import "time"

// timeNow 包级时钟，测试可替换；默认走本地时间。
var timeNow = func() int64 {
	return time.Now().Unix()
}
