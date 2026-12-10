package platform

import "testing"

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.BottleSize != 20 || s.UnitName != "个" || !s.AllowDebt || s.InitialScore != 0 {
		t.Fatalf("默认设置与领域文档不符: %+v", s)
	}
}

func TestSettingsNormalize(t *testing.T) {
	// 零值补默认。
	got, ok := RoomSettings{}.Normalize()
	if !ok || got.BottleSize != 20 || got.UnitName != "个" || !got.AllowDebt {
		t.Fatalf("零值应补默认: %+v ok=%v", got, ok)
	}

	// 合法自定义值保留。
	got, ok = RoomSettings{BottleSize: 10, UnitName: "盅", AllowDebt: false, InitialScore: 3, Title: "生日局"}.Normalize()
	if !ok || got.BottleSize != 10 || got.UnitName != "盅" || got.AllowDebt || got.InitialScore != 3 || got.Title != "生日局" {
		t.Fatalf("合法值应原样保留: %+v", got)
	}

	// 非法换算率拒绝（0 视为没传，补默认，不在拒绝之列）。
	for _, bad := range []int32{-1, 1001} {
		if _, ok := (RoomSettings{BottleSize: bad, UnitName: "个"}).Normalize(); ok {
			t.Fatalf("换算率 %d 应拒绝", bad)
		}
	}

	// 显式关闭欠账必须被尊重（不能被零值默认吞掉）。
	got, ok = RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: false}.Normalize()
	if !ok || got.AllowDebt {
		t.Fatalf("显式 AllowDebt=false 应保留: %+v", got)
	}

	// 负初始余额归零。
	got, _ = RoomSettings{InitialScore: -5}.Normalize()
	if got.InitialScore != 0 {
		t.Fatalf("负初始余额应归零，实际 %d", got.InitialScore)
	}
}
