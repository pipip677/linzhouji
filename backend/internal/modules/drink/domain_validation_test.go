package drink

import "testing"

func TestValidateDelta(t *testing.T) {
	cases := []struct {
		delta int32
		ok    bool
	}{
		{1, true},
		{-1, true},
		{100, true},
		{-100, true},
		{0, false},
		{101, false},
		{-101, false},
	}
	for _, tc := range cases {
		err := ValidateDelta(tc.delta)
		if tc.ok && err != nil {
			t.Errorf("delta=%d 应合法，实际 err=%v", tc.delta, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("delta=%d 应非法", tc.delta)
		}
	}
}

func TestAggregate(t *testing.T) {
	records := []RecordDelta{
		{TargetUserID: 1, Delta: 3},
		{TargetUserID: 1, Delta: -20, Kind: RecordBottle},
		{TargetUserID: 2, Delta: 5},
		{TargetUserID: 1, Delta: -1}, // 冲减，影响余额不影响累计
		{TargetUserID: 2, Delta: 2},
	}
	got := Aggregate(records, 0)

	u1 := got[1]
	if u1.Balance != -18 || u1.DrunkTotal != 3 || u1.ClearedBottles != 1 {
		t.Fatalf("用户1 聚合错误: %+v", u1)
	}
	u2 := got[2]
	if u2.Balance != 7 || u2.DrunkTotal != 7 || u2.ClearedBottles != 0 {
		t.Fatalf("用户2 聚合错误: %+v", u2)
	}
}

func TestAggregateWithInitialScore(t *testing.T) {
	got := Aggregate([]RecordDelta{{TargetUserID: 1, Delta: 4}}, 10)
	if got[1].Balance != 14 {
		t.Fatalf("初始余额应计入余额，实际 %d", got[1].Balance)
	}
	if got[1].DrunkTotal != 4 {
		t.Fatalf("初始余额不应计入累计喝酒，实际 %d", got[1].DrunkTotal)
	}
}

func TestAggregateEmpty(t *testing.T) {
	got := Aggregate(nil, 0)
	if len(got) != 0 {
		t.Fatalf("空流水聚合应为空 map，实际 %v", got)
	}
}
