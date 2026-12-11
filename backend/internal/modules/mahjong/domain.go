// Package mahjong 麻将记账模块：同桌玩家相互转分，结束按净分结算。
// 本文件为领域纯函数，不依赖 DB/HTTP，规则移植自原 uniCloud 云函数。
package mahjong

import (
	"crypto/rand"
	"errors"
	"io"
	"sort"
)

const (
	// CodeLength 麻将房号 4 位（独立房号空间，区别于 platform 的 6 位房间）。
	CodeLength = 4
	// DefaultStartScore 每人默认起始分。
	DefaultStartScore int64 = 100
	// MinStartScore / MaxStartScore 起始分合法区间。
	MinStartScore int64 = 1
	MaxStartScore int64 = 100000
	// MaxGiveAmount 单笔转分上限。
	MaxGiveAmount int64 = 10000
	// MinCapacity / MaxCapacity 同桌人数区间。
	MinCapacity = 2
	MaxCapacity = 6
	// codeAlphabet 与 platform 房号同一套去易混字符集。
	codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
)

// 领域错误，server 层映射到 apperr 错误码。
var (
	ErrStartScoreRange = errors.New("起始分数必须是 1~100000 的整数")
	ErrAmountRange     = errors.New("转分必须是 1~10000 的正整数")
	ErrSelfTransfer    = errors.New("不能给自己转分")
	ErrCodeGenerate    = errors.New("房号生成失败")
)

// PlayerScore 结算算法的输入：某个玩家的最终分数快照。
type PlayerScore struct {
	UserID   int64
	Nickname string
	Score    int64
}

// SettlementItem 单个玩家的结算行。
type SettlementItem struct {
	UserID   int64  `json:"userId"`
	Nickname string `json:"nickname"`
	Score    int64  `json:"score"`
	Net      int64  `json:"net"`
}

// SettlementPair 一笔转账配对：付款人 → 收款人。
type SettlementPair struct {
	PayerUserID   int64  `json:"payerUserId"`
	PayerNickname string `json:"payerNickname"`
	PayeeUserID   int64  `json:"payeeUserId"`
	PayeeNickname string `json:"payeeNickname"`
	Points        int64  `json:"points"`
}

// Settlement 结算结果。
type Settlement struct {
	StartScore int64            `json:"startScore"`
	Items      []SettlementItem `json:"items"`
	Pairs      []SettlementPair `json:"pairs"`
	NetSum     int64            `json:"netSum"`
}

// NormalizeStartScore 校验并归一化起始分，零值取默认。
func NormalizeStartScore(v int64) (int64, error) {
	if v == 0 {
		return DefaultStartScore, nil
	}
	if v < MinStartScore || v > MaxStartScore {
		return 0, ErrStartScoreRange
	}
	return v, nil
}

// NormalizeCapacity 容量归一化到 2~6，零值取 4。
func NormalizeCapacity(c int) int {
	if c == 0 {
		return 4
	}
	if c < MinCapacity {
		return MinCapacity
	}
	if c > MaxCapacity {
		return MaxCapacity
	}
	return c
}

// ValidateGiveAmount 转分金额必须是 1~10000 的正整数。
func ValidateGiveAmount(amount int64) error {
	if amount <= 0 || amount > MaxGiveAmount {
		return ErrAmountRange
	}
	return nil
}

// NormalizeTransferType 只接受已知的特效类型，其余一律按普通给分处理。
func NormalizeTransferType(t string) string {
	switch t {
	case TransferDragon, TransferPersimmon, TransferBomb, TransferWealth:
		return t
	default:
		return TransferNormal
	}
}

// GenerateCode 生成 4 位房号；exists 用于查重，返回 true 表示房号已占用。
// 与 platform.GenerateRoomCode 同思路，但长度是麻将领域规则。
func GenerateCode(r io.Reader, exists func(code string) bool) (string, error) {
	if r == nil {
		r = rand.Reader
	}
	buf := make([]byte, CodeLength)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	code := make([]byte, CodeLength)
	for i, b := range buf {
		code[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	c := string(code)
	if exists != nil && exists(c) {
		return "", ErrCodeGenerate
	}
	return c, nil
}

// BuildSettlement 按最终分差计算净分并贪心配对出转账明细。
// 纯函数：净分守恒（所有 net 之和恒为 0），不修改入参。
func BuildSettlement(startScore int64, players []PlayerScore) Settlement {
	items := make([]SettlementItem, 0, len(players))
	var netSum int64
	for _, p := range players {
		net := p.Score - startScore
		netSum += net
		items = append(items, SettlementItem{
			UserID: p.UserID, Nickname: p.Nickname, Score: p.Score, Net: net,
		})
	}
	// 结算行按净分降序，赢得多的在前。
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Net > items[j].Net
	})

	// 赢家与输家各自带「待分配额度」。
	type slot struct {
		item SettlementItem
		rest int64
	}
	wins := make([]slot, 0)
	losses := make([]slot, 0)
	for _, it := range items {
		switch {
		case it.Net > 0:
			wins = append(wins, slot{item: it, rest: it.Net})
		case it.Net < 0:
			losses = append(losses, slot{item: it, rest: -it.Net})
		}
	}

	pairs := make([]SettlementPair, 0)
	for len(wins) > 0 && len(losses) > 0 {
		// 每轮重新按剩余额度降序，先清最大的两头。
		sort.SliceStable(wins, func(i, j int) bool { return wins[i].rest > wins[j].rest })
		sort.SliceStable(losses, func(i, j int) bool { return losses[i].rest > losses[j].rest })
		w, l := wins[0], losses[0]
		amt := minInt64(w.rest, l.rest)
		if amt > 0 {
			pairs = append(pairs, SettlementPair{
				PayerUserID:   l.item.UserID,
				PayerNickname: l.item.Nickname,
				PayeeUserID:   w.item.UserID,
				PayeeNickname: w.item.Nickname,
				Points:        amt,
			})
		}
		w.rest -= amt
		l.rest -= amt
		wins[0], losses[0] = w, l
		if wins[0].rest == 0 {
			wins = wins[1:]
		}
		if losses[0].rest == 0 {
			losses = losses[1:]
		}
	}

	return Settlement{
		StartScore: startScore,
		Items:      items,
		Pairs:      pairs,
		NetSum:     netSum,
	}
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
