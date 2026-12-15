// Package config 集中管理环境变量配置，所有可调项不允许散落在业务代码里。
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr      string
	DBPath        string
	AvatarDir     string
	PublicAPIURL  string
	JWTSecret     string
	JWTTTL        time.Duration
	WxAppID       string
	WxAppSecret   string
	WxJoinPage    string
	RoomMaxMember int
	DevLogin      bool
}

// Load 从环境变量读取，缺失关键项时返回错误由 main 决定是否退出。
func Load() Config {
	return Config{
		HTTPAddr:      getenv("LINZHOUJI_HTTP_ADDR", ":8090"),
		DBPath:        getenv("LINZHOUJI_DB_PATH", "./data/app.db"),
		AvatarDir:     getenv("LINZHOUJI_AVATAR_DIR", ""),
		PublicAPIURL:  getenv("LINZHOUJI_PUBLIC_API_URL", "https://mingli.bond/linzhouji/api"),
		JWTSecret:     getenv("LINZHOUJI_JWT_SECRET", ""),
		JWTTTL:        time.Duration(getenvInt("LINZHOUJI_JWT_TTL_HOURS", 24*7)) * time.Hour,
		WxAppID:       getenv("LINZHOUJI_WX_APPID", ""),
		WxAppSecret:   getenv("LINZHOUJI_WX_APP_SECRET", getenv("LINZHOUJI_WX_APPSECRET", "")),
		WxJoinPage:    getenv("LINZHOUJI_WX_JOIN_PAGE", "pages/room/join"),
		RoomMaxMember: getenvInt("LINZHOUJI_ROOM_MAX_MEMBER", 50),
		DevLogin:      getenv("LINZHOUJI_DEV_LOGIN", "") == "1",
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
