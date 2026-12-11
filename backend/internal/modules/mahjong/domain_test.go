package mahjong

import (
	"bytes"
	"errors"
	"testing"
)

func TestNormalizeStartScore(t *testing.T) {
	cases := []struct {
		in   int64
		want int64
		err  error
	}{
		{0, DefaultStartScore, nil},
		{100, 100, nil},
		{1, 1, nil},
		{100000, 100000, nil},
		{-1, 0, ErrStartScoreRange},
		{100001, 0, ErrStartScoreRange},
	}
	for _, c := range cases {
		got, err := NormalizeStartScore(c.in)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("NormalizeStartScore(%d) = (%d,%v), want (%d,%v)", c.in, got, err, c.want, c.err)
		}
	}
}

func TestNormalizeCapacity(t *testing.T) {
	cases := map[int]int{0: 4, 1: 2, 2: 2, 4: 4, 6: 6, 9: 6}
	for in, want := range cases {
		if got := NormalizeCapacity(in); got != want {
			t.Errorf("NormalizeCapacity(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestValidateGiveAmount(t *testing.T) {
	if err := ValidateGiveAmount(1); err != nil {
		t.Errorf("1 应合法: %v", err)
	}
	if err := ValidateGiveAmount(MaxGiveAmount); err != nil {
		t.Errorf("上限应合法: %v", err)
	}
	for _, bad := range []int64{0, -5, MaxGiveAmount + 1} {
		if !errors.Is(ValidateGiveAmount(bad), ErrAmountRange) {
			t.Errorf("amount=%d 应报 ErrAmountRange", bad)
		}
	}
}

func TestNormalizeTransferType(t *testing.T) {
	for _, ok := range []string{TransferDragon, TransferPersimmon, TransferBomb, TransferWealth} {
		if got := NormalizeTransferType(ok); got != ok {
			t.Errorf("%s 应保留，实际 %s", ok, got)
		}
	}
	for _, bad := range []string{"", "normal", "unknown", "DRAGON"} {
		if got := NormalizeTransferType(bad); got != TransferNormal {
			t.Errorf("%q 应回落为 normal，实际 %s", bad, got)
		}
	}
}

func TestGenerateCode(t *testing.T) {
	// 固定随机源 → 确定性房号。
	code, err := GenerateCode(bytes.NewReader([]byte{0, 0, 0, 0}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != CodeLength {
		t.Fatalf("房号长度应为 %d，实际 %s", CodeLength, code)
	}
	// 全零字节映射到字符表首字符 A。
	if code != "AAAA" {
		t.Fatalf("全零输入应生成 AAAA，实际 %s", code)
	}

	// 房号被占用时报错。
	_, err = GenerateCode(bytes.NewReader([]byte{0, 0, 0, 0}), func(c string) bool { return true })
	if !errors.Is(err, ErrCodeGenerate) {
		t.Fatalf("撞号应报 ErrCodeGenerate，实际 %v", err)
	}
}

func TestBuildSettlementSimple(t *testing.T) {
	// 起始 100：甲 +30（130），乙 -30（70），应一笔乙→甲 30。
	players := []PlayerScore{
		{UserID: 1, Nickname: "甲", Score: 130},
		{UserID: 2, Nickname: "乙", Score: 70},
	}
	s := BuildSettlement(100, players)

	if s.NetSum != 0 {
		t.Fatalf("净分合计必须守恒为 0，实际 %d", s.NetSum)
	}
	if len(s.Pairs) != 1 {
		t.Fatalf("应只有 1 笔配对，实际 %d", len(s.Pairs))
	}
	p := s.Pairs[0]
	if p.PayerUserID != 2 || p.PayeeUserID != 1 || p.Points != 30 {
		t.Fatalf("配对错误: %+v", p)
	}
}

func TestBuildSettlementMultiPair(t *testing.T) {
	// 起始 100：
	// 甲 140(+40) 乙 110(+10) 丙 80(-20) 丁 70(-30)
	// 赢家待收 40、10；输家待付 20、30，合计 50=50。
	players := []PlayerScore{
		{UserID: 1, Nickname: "甲", Score: 140},
		{UserID: 2, Nickname: "乙", Score: 110},
		{UserID: 3, Nickname: "丙", Score: 80},
		{UserID: 4, Nickname: "丁", Score: 70},
	}
	s := BuildSettlement(100, players)

	if s.NetSum != 0 {
		t.Fatalf("净分合计应为 0，实际 %d", s.NetSum)
	}
	// 校验每笔配对的付款总额等于每个输家的净亏、收款总额等于每个赢家的净赚。
	payOut := map[int64]int64{}
	payIn := map[int64]int64{}
	var total int64
	for _, p := range s.Pairs {
		payOut[p.PayerUserID] += p.Points
		payIn[p.PayeeUserID] += p.Points
		total += p.Points
	}
	wantOut := map[int64]int64{3: 20, 4: 30}
	wantIn := map[int64]int64{1: 40, 2: 10}
	for uid, want := range wantOut {
		if payOut[uid] != want {
			t.Errorf("玩家 %d 应付 %d，实际 %d", uid, want, payOut[uid])
		}
	}
	for uid, want := range wantIn {
		if payIn[uid] != want {
			t.Errorf("玩家 %d 应收 %d，实际 %d", uid, want, payIn[uid])
		}
	}
	if total != 50 {
		t.Errorf("转账总额应 50，实际 %d", total)
	}
}

func TestBuildSettlementNoTransfer(t *testing.T) {
	// 全员保本，无输赢 → 空配对。
	players := []PlayerScore{
		{UserID: 1, Nickname: "甲", Score: 100},
		{UserID: 2, Nickname: "乙", Score: 100},
	}
	s := BuildSettlement(100, players)
	if len(s.Pairs) != 0 || s.NetSum != 0 {
		t.Fatalf("保本局应无配对，实际 pairs=%d netSum=%d", len(s.Pairs), s.NetSum)
	}
}

func TestBuildSettlementItemsSortedByNet(t *testing.T) {
	players := []PlayerScore{
		{UserID: 3, Nickname: "丙", Score: 70},
		{UserID: 1, Nickname: "甲", Score: 130},
	}
	s := BuildSettlement(100, players)
	if len(s.Items) != 2 || s.Items[0].UserID != 1 || s.Items[0].Net != 30 {
		t.Fatalf("结算行应按净分降序，实际 %+v", s.Items)
	}
}
