package drink

import "testing"

func TestFormatBottleUnits(t *testing.T) {
	cases := []struct {
		name       string
		total      int64
		bottleSize int32
		want       BottleUnits
	}{
		{"零", 0, 20, BottleUnits{0, 0, false}},
		{"不足一瓶", 13, 20, BottleUnits{0, 13, false}},
		{"整瓶", 20, 20, BottleUnits{1, 0, false}},
		{"一瓶零三个", 23, 20, BottleUnits{1, 3, false}},
		{"两瓶", 40, 20, BottleUnits{2, 0, false}},
		{"欠五个", -5, 20, BottleUnits{0, 5, true}},
		{"欠一瓶零三个", -23, 20, BottleUnits{1, 3, true}},
		{"欠整瓶", -40, 20, BottleUnits{2, 0, true}},
		{"自定义换算率", 25, 10, BottleUnits{2, 5, false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatBottleUnits(tc.total, tc.bottleSize); got != tc.want {
				t.Fatalf("FormatBottleUnits(%d,%d) = %+v, want %+v",
					tc.total, tc.bottleSize, got, tc.want)
			}
		})
	}
}

func TestFormatBottleUnitsPanicsOnBadSize(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("非法换算率应 panic")
		}
	}()
	FormatBottleUnits(10, 0)
}

func TestCanApply(t *testing.T) {
	// 5 + (-10) = -5，关闭欠账时必须拒绝。
	if CanApply(5, -10, false) {
		t.Error("余额会变负且禁止欠账，应拒绝")
	}
	if !CanApply(5, -3, false) {
		t.Error("5-3=2 非负，应允许")
	}
	if !CanApply(0, -99, true) {
		t.Error("允许欠账时任何 delta 都合法")
	}
}

func TestBuildRankCards(t *testing.T) {
	members := []MemberTotals{
		{UserID: 1, Nickname: "张三", Balance: 43, DrunkTotal: 50, ClearedBottles: 2},
		{UserID: 2, Nickname: "李四", Balance: -23, DrunkTotal: 30, ClearedBottles: 4},
		{UserID: 3, Nickname: "王五", Balance: 10, DrunkTotal: 20, ClearedBottles: 3},
	}
	cards := BuildRankCards(members, 20)

	byKind := map[string]RankCard{}
	for _, c := range cards {
		byKind[c.Kind] = c
	}

	if _, ok := byKind[RankDrunkMost]; ok {
		t.Fatalf("不应再按未结算的总量生成喝酒最多卡片: %+v", byKind[RankDrunkMost])
	}
	if got := byKind[RankDebtMost]; got.UserID != 2 || got.ValueText != "欠 1 瓶 3 个" {
		t.Fatalf("欠得最多卡片错误: %+v", got)
	}
	if got := byKind[RankTopBalance]; got.UserID != 2 || got.ValueText != "4 瓶" {
		t.Fatalf("场上酒王应按手动划瓶数选出李四: %+v", got)
	}
	if got := byKind[RankTotalBottles]; got.ValueText != "共 9 瓶" {
		t.Fatalf("本轮进度应按有效划瓶总数 9 瓶: %+v", got)
	}
}

func TestBuildRankCardsHidesEmptyCards(t *testing.T) {
	// 全员无欠账、无划瓶：没有可展示的统计卡片。
	cards := BuildRankCards([]MemberTotals{
		{UserID: 1, Nickname: "张三", Balance: 0, DrunkTotal: 0},
	}, 20)
	if len(cards) != 0 {
		t.Fatalf("无任何数据时不应有统计卡片，实际: %+v", cards)
	}
}

func TestBuildRankCardsTieKeepsFirst(t *testing.T) {
	members := []MemberTotals{
		{UserID: 1, Nickname: "先到者", Balance: 20, ClearedBottles: 2},
		{UserID: 2, Nickname: "后到者", Balance: 20, ClearedBottles: 2},
	}
	cards := BuildRankCards(members, 20)
	for _, c := range cards {
		if c.Kind == RankTopBalance && c.UserID != 1 {
			t.Fatalf("并列时应保留传入顺序（先到者在前），实际: %d", c.UserID)
		}
	}
}
