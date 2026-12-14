package platform

// RoomSettings 对应 proto RoomSettings，JSON 存 rooms.settings_json。
type RoomSettings struct {
	BottleSize   int32  `json:"bottleSize"`
	UnitName     string `json:"unitName"`
	AllowDebt    bool   `json:"allowDebt"`
	InitialScore int32  `json:"initialScore"`
	Title        string `json:"title"`
}

// DefaultSettings 开房缺省设置（DOMAIN-DRINK.md 第 2 节）。
func DefaultSettings() RoomSettings {
	return RoomSettings{
		BottleSize:   20,
		UnitName:     "个",
		AllowDebt:    true,
		InitialScore: 0,
		Title:        "",
	}
}

// Normalize 清洗外部输入：
//   - 全零结构体（开房 body 为空）整体替换为默认设置，AllowDebt 默认 true
//   - 部分输入按字段补默认；AllowDebt 是 bool 无法区分零值，仅全零时取默认，
//     其余情况尊重调用方显式传入的 false
//   - 非法换算率拒绝并返回 false
func (s RoomSettings) Normalize() (RoomSettings, bool) {
	if s == (RoomSettings{}) {
		return DefaultSettings(), true
	}
	def := DefaultSettings()
	out := s
	if out.BottleSize == 0 {
		out.BottleSize = def.BottleSize
	}
	if out.BottleSize < 1 || out.BottleSize > 1000 {
		return RoomSettings{}, false
	}
	if out.UnitName == "" {
		out.UnitName = def.UnitName
	}
	if out.InitialScore < 0 {
		out.InitialScore = 0
	}
	return out, true
}

// Location 酒局地点，对应 proto RoomLocation，经纬度可选。
type Location struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Valid 地点至少要有名字，纯经纬度没有展示意义。
func (l Location) Valid() bool {
	return l.Name != ""
}

// Room 对应 proto Room。
type Room struct {
	PreviousRoomCode string       `json:"previousRoomCode"`
	Code             string       `json:"code"`
	Settings         RoomSettings `json:"settings"`
	OwnerUserID      int64        `json:"ownerUserId"`
	Status           string       `json:"status"`
	Version          int64        `json:"version"`
	CreatedAt        int64        `json:"createdAt"`
	Location         Location     `json:"location"`
	ClosedAt         int64        `json:"closedAt"`
}

// RoomSummary 历史酒局列表项。
type RoomSummary struct {
	Code        string   `json:"code"`
	Title       string   `json:"title"`
	Location    Location `json:"location"`
	Status      string   `json:"status"`
	MemberCount int32    `json:"memberCount"`
	MyRole      string   `json:"myRole"`
	CreatedAt   int64    `json:"createdAt"`
	ClosedAt    int64    `json:"closedAt"`
}

// ShareInfo 酒局分享卡片数据，对应 proto RoomShareInfo。
type ShareInfo struct {
	Code        string   `json:"code"`
	Title       string   `json:"title"`
	Location    Location `json:"location"`
	CreatedAt   int64    `json:"createdAt"`
	ClosedAt    int64    `json:"closedAt"`
	MemberCount int32    `json:"memberCount"`
	PagePath    string   `json:"pagePath"`
	Scene       string   `json:"scene"`
}

// RoomMember 对应 proto RoomMember。
type RoomMember struct {
	UserID   int64  `json:"userId"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatarUrl"`
	Role     string `json:"role"`
	JoinedAt int64  `json:"joinedAt"`
	IsGuest  bool   `json:"isGuest"`
}

// 角色与房间状态常量。
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"

	RoomActive = "active"
	RoomClosed = "closed"
)
