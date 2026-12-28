package drink

// Record 一条记分流水，对应 proto DrinkRecord，JSON 字段 camelCase。
type Record struct {
	ID             int64  `json:"id"`
	RoomCode       string `json:"roomCode"`
	TargetUserID   int64  `json:"targetUserId"`
	TargetNickname string `json:"targetNickname"`
	Delta          int32  `json:"delta"`
	OperatorUserID int64  `json:"operatorUserId"`
	OperatorName   string `json:"operatorNickname"`
	Remark         string `json:"remark"`
	Revoked        bool   `json:"revoked"`
	CreatedAt      int64  `json:"createdAt"`
	Kind           string `json:"kind"`
}

// MemberScore 成员记分汇总行，对应 proto MemberScore。
type MemberScore struct {
	UserID         int64       `json:"userId"`
	Nickname       string      `json:"nickname"`
	AvatarURL      string      `json:"avatarUrl"`
	Role           string      `json:"role"`
	Balance        int64       `json:"balance"`
	DrunkTotal     int64       `json:"drunkTotal"`
	ClearedBottles int64       `json:"clearedBottles"`
	Display        BottleUnits `json:"display"`
	IsGuest        bool        `json:"isGuest"`
}

// ScoreView 房间记分视图：成员汇总 + 统计卡片。
type ScoreView struct {
	Members   []MemberScore `json:"members"`
	RankCards []RankCard    `json:"rankCards"`
}

// 流水类型区分普通记分与划瓶扣减
const (
	RecordScore  = "score"
	RecordBottle = "bottle"
)

// CreateRecordInput service 层记分入参
type CreateRecordInput struct {
	Kind         string
	TargetUserID int64
	Delta        int32
	Remark       string
}

// PreviousSession 上次酒局与同桌成员结余，仅用于提醒
type PreviousSession struct {
	RoomCode   string           `json:"roomCode"`
	Title      string           `json:"title"`
	ClosedAt   int64            `json:"closedAt"`
	BottleSize int32            `json:"bottleSize"`
	UnitName   string           `json:"unitName"`
	CanRestart bool             `json:"canRestart"`
	Members    []PreviousMember `json:"members"`
}
type PreviousMember struct {
	UserID   int64  `json:"userId"`
	Nickname string `json:"nickname"`
	Balance  int64  `json:"balance"`
	IsGuest  bool   `json:"isGuest"`
}
type PreviousSessionResponse struct {
	Session *PreviousSession `json:"session"`
}
