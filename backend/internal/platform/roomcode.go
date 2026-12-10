// Package platform 提供跨模块的平台基础能力：用户、房间、成员、房间号。
package platform

import (
	"crypto/rand"
	"io"
)

// 剔除易混字符 0/O、1/I/L 后的 31 字符集。
// 人工口头报房号、手机输错率都更低。
const roomCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

const RoomCodeLength = 6

// GenerateRoomCode 生成 6 位房间号。生产环境传 crypto/rand.Reader；
// 测试可注入确定性 reader。
func GenerateRoomCode(reader io.Reader) (string, error) {
	if reader == nil {
		reader = rand.Reader
	}
	buf := make([]byte, RoomCodeLength)
	if _, err := io.ReadFull(reader, buf); err != nil {
		return "", err
	}
	out := make([]byte, RoomCodeLength)
	for i, b := range buf {
		out[i] = roomCodeAlphabet[int(b)%len(roomCodeAlphabet)]
	}
	return string(out), nil
}

// ValidRoomCode 校验外部输入的房间号（手输场景），大小写不敏感。
func ValidRoomCode(code string) bool {
	if len(code) != RoomCodeLength {
		return false
	}
	seen := map[byte]bool{}
	for _, c := range []byte(roomCodeAlphabet) {
		seen[c] = true
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if !seen[c] {
			return false
		}
	}
	return true
}

// NormalizeRoomCode 把手输房间号统一为大写规范形式，非法时返回空串。
func NormalizeRoomCode(code string) string {
	if !ValidRoomCode(code) {
		return ""
	}
	out := make([]byte, RoomCodeLength)
	for i := 0; i < RoomCodeLength; i++ {
		c := code[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}
