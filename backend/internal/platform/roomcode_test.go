package platform

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateRoomCode(t *testing.T) {
	// 确定性随机源：字节序列 0,1,2,...
	code, err := GenerateRoomCode(bytes.NewReader([]byte{0, 1, 2, 3, 4, 5}))
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != RoomCodeLength {
		t.Fatalf("房间号长度应为 %d，实际 %d", RoomCodeLength, len(code))
	}
	for _, c := range code {
		if !strings.ContainsRune(roomCodeAlphabet, rune(c)) {
			t.Fatalf("房间号含非法字符 %q: %s", c, code)
		}
	}
	// 同样输入应产生同样结果（纯函数性质）。
	again, _ := GenerateRoomCode(bytes.NewReader([]byte{0, 1, 2, 3, 4, 5}))
	if code != again {
		t.Fatal("确定性输入应生成相同房间号")
	}
}

func TestGenerateRoomCodeProp(t *testing.T) {
	// 用 crypto/rand 批量生成，检查长度与字符集。
	for i := 0; i < 200; i++ {
		code, err := GenerateRoomCode(nil)
		if err != nil {
			t.Fatal(err)
		}
		if !ValidRoomCode(code) {
			t.Fatalf("生成结果未通过自身校验: %s", code)
		}
	}
}

func TestValidRoomCode(t *testing.T) {
	cases := map[string]bool{
		"ABC234": true,
		"abc234": true, // 小写转大写后合法
		"AB0234": false, // 含 0
		"ABO234": false, // 含 O
		"AB1234": false, // 含 1
		"ABIL34": false, // 含 I、L
		"ABC23":  false, // 长度不足
		"ABC2345": false, // 过长
		"":       false,
	}
	for code, want := range cases {
		if got := ValidRoomCode(code); got != want {
			t.Errorf("ValidRoomCode(%q) = %v, want %v", code, got, want)
		}
	}
}

func TestNormalizeRoomCode(t *testing.T) {
	if got := NormalizeRoomCode("abc234"); got != "ABC234" {
		t.Fatalf("小写应规范化为大写，实际 %q", got)
	}
	if got := NormalizeRoomCode("ab0234"); got != "" {
		t.Fatalf("非法输入应返回空串，实际 %q", got)
	}
}
