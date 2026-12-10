package platform

import "testing"

func TestParseScanScene(t *testing.T) {
	cases := map[string]string{
		"room=ABC234":            "ABC234",
		"room=abc234":            "ABC234", // 小写规范化
		"room%3DABC234":          "ABC234", // url encode
		"from=share&room=HJKMPQ": "HJKMPQ",
		" room=ABC234 ":          "ABC234",
		"room=AB0234":            "",       // 含易混字符 0
		"room=SHORT":             "",       // 长度不足
		"other=ABC234":           "",       // 没有 room 键
		"":                       "",
		"garbage":                "",
	}
	for scene, want := range cases {
		if got := ParseScanScene(scene); got != want {
			t.Errorf("ParseScanScene(%q) = %q, want %q", scene, got, want)
		}
	}
}
