package auth

import "strconv"

// User 对应 users 表，JSON 字段与 proto/linzhouji/v1/platform.proto 的 User 同名。
type User struct {
	ID        int64  `json:"id"`
	OpenID    string `json:"-"` // 内部字段不下发客户端
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatarUrl"`
	// ProfileCompleted 是派生字段、不入库：有自定义头像且昵称非系统默认值。
	ProfileCompleted bool  `json:"profileCompleted"`
	IsTemp           bool  `json:"-"` // H5 临时账号，不可当房主
	CreatedAt        int64 `json:"createdAt"`
}

func formatUserID(id int64) string {
	return strconv.FormatInt(id, 10)
}

func parseUserID(sub string) (int64, error) {
	return strconv.ParseInt(sub, 10, 64)
}
