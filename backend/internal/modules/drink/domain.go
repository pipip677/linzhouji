// Package drink 喝酒记分模块：神木酒桌「个/瓶/欠」规则的纯领域逻辑。
// 本文件无任何外部依赖，规则唯一来源是 docs/DOMAIN-DRINK.md。
package drink

import "fmt"

// BottleUnits 余额的瓶/个展示结构。欠账时 InDebt=true，
// Bottles/Units 存绝对值，由展示层加「欠」字，规避负数取模歧义。
type BottleUnits struct {
	Bottles int64 `json:"bottles"`
	Units   int64 `json:"units"`
	InDebt  bool  `json:"inDebt"`
}

// FormatBottleUnits 把「个」余额换算成瓶+零头。
// bottleSize 必须 >0（房间设置校验时保证）。
func FormatBottleUnits(total int64, bottleSize int32) BottleUnits {
	if bottleSize <= 0 {
		panic(fmt.Sprintf("非法换算率: %d", bottleSize))
	}
	size := int64(bottleSize)
	if total < 0 {
		abs := -total
		return BottleUnits{
			Bottles: abs / size,
			Units:   abs % size,
			InDebt:  true,
		}
	}
	return BottleUnits{
		Bottles: total / size,
		Units:   total % size,
		InDebt:  false,
	}
}

// CanApply 校验在当前余额上追加 delta 是否违反欠账规则。
// delta 合法性（非零、范围）由 service 层另校。
func CanApply(balance int64, delta int32, allowDebt bool) bool {
	if allowDebt {
		return true
	}
	return balance+int64(delta) >= 0
}

// MaxDeltaAbs 单笔记分绝对值上限，防误触/刷接口（API.md 约定 100）。
const MaxDeltaAbs = 100

// ValidateDelta 校验记分变化量：非零且绝对值不超过上限。
func ValidateDelta(delta int32) error {
	if delta == 0 {
		return ErrInvalidDelta
	}
	if delta > MaxDeltaAbs || delta < -MaxDeltaAbs {
		return ErrInvalidDelta
	}
	return nil
}

// Aggregate 从有效流水聚合每个目标用户的余额与累计喝酒量。
// 纯函数，撤销（revoked）的记录不应传入；initialScore 为房间初始余额。
func Aggregate(records []RecordDelta, initialScore int32) map[int64]MemberTotals {
	out := make(map[int64]MemberTotals, len(records))
	for _, r := range records {
		t := out[r.TargetUserID]
		t.UserID = r.TargetUserID
		t.Balance += int64(r.Delta)
		if r.Delta > 0 {
			t.DrunkTotal += int64(r.Delta)
		}
		out[r.TargetUserID] = t
	}
	// 初始余额计入余额但不计入累计喝酒。
	if initialScore != 0 {
		for uid, t := range out {
			t.Balance += int64(initialScore)
			out[uid] = t
		}
	}
	return out
}

// RecordDelta 聚合输入的最小结构，避免 domain 依赖存储层完整类型。
type RecordDelta struct {
	TargetUserID int64
	Delta        int32
}

// MemberTotals 排名输入：service 层从流水聚合后传入。
type MemberTotals struct {
	UserID     int64
	Nickname   string
	Balance    int64 // 当前余额（个，可负）
	DrunkTotal int64 // 累计喝酒（正向流水和）
}

// RankCard 房间统计卡片，ValueText 已预格式化，前端直接展示。
type RankCard struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	UserID   int64  `json:"userId"`
	Nickname string `json:"nickname"`
	ValueText string `json:"valueText"`
}

const (
	RankDrunkMost    = "drunk_most"
	RankDebtMost     = "debt_most"
	RankTopBalance   = "top_balance"
	RankTotalBottles = "total_bottles"
)

// BuildRankCards 生成统计卡片。members 的传入顺序即并列时的优先级
// （service 层按首次达到该数值的时间排序）。无人满足的卡片不返回。
func BuildRankCards(members []MemberTotals, bottleSize int32) []RankCard {
	cards := make([]RankCard, 0, 4)
	if len(members) == 0 {
		return cards
	}

	// 喝酒最多：只认真喝进去的量（DrunkTotal），冲减不影响排名。
	if top := maxBy(members, func(m MemberTotals) int64 { return m.DrunkTotal }); top.DrunkTotal > 0 {
		cards = append(cards, RankCard{
			Kind: RankDrunkMost, Title: "喝酒最多",
			UserID: top.UserID, Nickname: top.Nickname,
			ValueText: formatUnits(top.DrunkTotal, bottleSize),
		})
	}

	// 欠得最多：余额最负者；无人欠账则不显示。
	if debt := minBy(members, func(m MemberTotals) int64 { return m.Balance }); debt.Balance < 0 {
		cards = append(cards, RankCard{
			Kind: RankDebtMost, Title: "欠得最多",
			UserID: debt.UserID, Nickname: debt.Nickname,
			ValueText: "欠 " + formatUnits(-debt.Balance, bottleSize),
		})
	}

	// 场上酒王：余额最高者。
	if top := maxBy(members, func(m MemberTotals) int64 { return m.Balance }); top.Balance > 0 {
		cards = append(cards, RankCard{
			Kind: RankTopBalance, Title: "场上酒王",
			UserID: top.UserID, Nickname: top.Nickname,
			ValueText: formatUnits(top.Balance, bottleSize),
		})
	}

	// 本轮进度：全员累计喝酒换算总瓶数。
	var totalDrunk int64
	for _, m := range members {
		totalDrunk += m.DrunkTotal
	}
	if totalDrunk > 0 {
		cards = append(cards, RankCard{
			Kind: RankTotalBottles, Title: "本轮进度",
			ValueText: fmt.Sprintf("共 %s", formatUnits(totalDrunk, bottleSize)),
		})
	}
	return cards
}

func formatUnits(total int64, bottleSize int32) string {
	bu := FormatBottleUnits(total, bottleSize)
	switch {
	case bu.Bottles > 0 && bu.Units > 0:
		return fmt.Sprintf("%d 瓶 %d 个", bu.Bottles, bu.Units)
	case bu.Bottles > 0:
		return fmt.Sprintf("%d 瓶", bu.Bottles)
	default:
		return fmt.Sprintf("%d 个", bu.Units)
	}
}

func maxBy(members []MemberTotals, pick func(MemberTotals) int64) MemberTotals {
	best := members[0]
	bestVal := pick(best)
	for _, m := range members[1:] {
		if v := pick(m); v > bestVal {
			best, bestVal = m, v
		}
	}
	return best
}

func minBy(members []MemberTotals, pick func(MemberTotals) int64) MemberTotals {
	best := members[0]
	bestVal := pick(best)
	for _, m := range members[1:] {
		if v := pick(m); v < bestVal {
			best, bestVal = m, v
		}
	}
	return best
}
