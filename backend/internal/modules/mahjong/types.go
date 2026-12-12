package mahjong

// 模块对外类型，JSON 字段与 proto/linzhouji/v1/mahjong.proto 对齐（camelCase）。

// Status 房间状态机。
type Status string

const (
	StatusWaiting Status = "waiting"
	StatusPlaying Status = "playing"
	StatusSettled Status = "settled"
	StatusEnded   Status = "ended"
)

// 流水类型：normal 为普通给分，其余为带全屏特效的「大胡」类给分。
const (
	TransferNormal    = "normal"
	TransferDragon    = "dragon"
	TransferPersimmon = "persimmon"
	TransferBomb      = "bomb"
	TransferWealth    = "wealth"
)

// TransferStatus 转账确认状态。
// pending=待收款方确认（未改分）；confirmed=已确认（已改分）；rejected=已拒收。
type TransferStatus string

const (
	TransferPending   TransferStatus = "pending"
	TransferConfirmed TransferStatus = "confirmed"
	TransferRejected  TransferStatus = "rejected"
)

// Player 房间玩家。
type Player struct {
	UserID   int64  `json:"userId"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatarUrl"`
	Score    int64  `json:"score"`
	Seat     int32  `json:"seat"`
	IsHost   bool   `json:"isHost"`
	JoinedAt int64  `json:"joinedAt"`
}

// Transfer 转分流⽔。
type Transfer struct {
	ID          int64          `json:"id"`
	FromUserID  int64          `json:"fromUserId"`
	ToUserID    int64          `json:"toUserId"`
	Amount      int64          `json:"amount"`
	Type        string         `json:"type"`
	ReverseOfID int64          `json:"reverseOfId"`
	Status      TransferStatus `json:"status"`
	CreatedAt   int64          `json:"createdAt"`
}

// PendingSettlement 房主发起、待其他玩家确认的结算预览。
type PendingSettlement struct {
	RequestedBy int64      `json:"requestedBy"`
	RequestedAt int64      `json:"requestedAt"`
	Settlement  Settlement `json:"settlement"`
}

// Room 麻将房间聚合。
type Room struct {
	ID         int64              `json:"-"`
	Code       string             `json:"code"`
	HostID     int64              `json:"hostUserId"`
	Capacity   int32              `json:"capacity"`
	StartScore int64              `json:"startScore"`
	Status     Status             `json:"status"`
	Players    []Player           `json:"players"`
	Pending    *PendingSettlement `json:"pendingSettlement,omitempty"`
	Settlement *Settlement        `json:"settlement,omitempty"`
	Version    int64              `json:"version"`
	CreatedAt  int64              `json:"createdAt"`
	StartedAt  int64              `json:"startedAt"`
	SettledAt  int64              `json:"settledAt"`
	EndedAt    int64              `json:"endedAt"`
}

// RoomHistory 我的麻将房间历史摘要，只读聚合到通用历史页
type RoomHistory struct {
	Code        string `json:"code"`
	Status      Status `json:"status"`
	MyRole      string `json:"myRole"`
	Capacity    int32  `json:"capacity"`
	MemberCount int32  `json:"memberCount"`
	StartScore  int64  `json:"startScore"`
	MyScore     int64  `json:"myScore"`
	CreatedAt   int64  `json:"createdAt"`
	ClosedAt    int64  `json:"closedAt"`
}

// 给前端的待确认结算透传结构（含 pending 标记）。
type RoomWithPending struct {
	Room
	Pending *PendingSettlement `json:"pendingSettlement,omitempty"`
}
