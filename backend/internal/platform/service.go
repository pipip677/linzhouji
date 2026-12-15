package platform

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/pipip677/linzhouji/internal/auth"
)

// ErrQRUnavailable 未配置微信小程序凭证，无法生成小程序码。
var ErrQRUnavailable = errors.New("小程序码服务未配置")

// Service 房间生命周期用例层。角色校验在本层完成，server 只做协议转换。
type Service struct {
	store      *Store
	users      *auth.Store
	maxMembers int
	randReader io.Reader
	now        func() int64

	qr     WxacodeClient // 可选：未配置微信凭证时为 nil
	qrPage string
	// 房号 → 小程序码字节，房间设置不变，码可长期复用。
	qrCache sync.Map
}

func NewService(store *Store, maxMembers int) *Service {
	return &Service{
		store:      store,
		users:      auth.NewStore(store.DB()),
		maxMembers: maxMembers,
		randReader: rand.Reader,
		now:        func() int64 { return time.Now().Unix() },
	}
}

// withClock/withRand 仅供测试替换。
func (s *Service) withClock(now func() int64) *Service { s.now = now; return s }
func (s *Service) withRand(r io.Reader) *Service       { s.randReader = r; return s }

// WithWxacode 注入小程序码 client 与进房页路径，由统一入口装配。
func (s *Service) WithWxacode(client WxacodeClient, joinPage string) *Service {
	s.qr = client
	s.qrPage = joinPage
	return s
}

// RoomQRCode 生成房间小程序码（JPEG），仅房间成员可请求，结果按房号缓存。
func (s *Service) RoomQRCode(ctx context.Context, code string, userID int64) ([]byte, error) {
	if s.qr == nil {
		return nil, ErrQRUnavailable
	}
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetMemberRoleTx(ctx, s.store.db, row.id, userID); err != nil {
		return nil, err
	}
	if cached, ok := s.qrCache.Load(code); ok {
		return cached.([]byte), nil
	}
	img, err := s.qr.GetUnlimited(ctx, "room="+code, s.qrPage)
	if err != nil {
		return nil, err
	}
	s.qrCache.Store(code, img)
	return img, nil
}

// Snapshot 房间快照（drink 数据由后续模块在自己的用例里补充）。
type Snapshot struct {
	Room    Room         `json:"room"`
	Members []RoomMember `json:"members"`
}

const maxCodeRetries = 5

// CreateRoomParams 开房入参，避免位置参数膨胀。
type CreateRoomParams struct {
	Settings         RoomSettings
	Location         Location
	PreviousRoomCode string
	ReuseGuests      bool
}

// CreateRoom 开房：房号冲突自动重试，房间 + owner 成员 + 审计同事务提交。
func (s *Service) CreateRoom(ctx context.Context, ownerID int64, params CreateRoomParams) (Snapshot, error) {
	norm, ok := params.Settings.Normalize()
	if !ok {
		return Snapshot{}, errors.New("房间设置非法")
	}
	if params.Location.Name != "" && !params.Location.Valid() {
		return Snapshot{}, errors.New("地点信息不完整")
	}
	previousCode := ""
	if params.PreviousRoomCode != "" {
		previousCode = NormalizeRoomCode(params.PreviousRoomCode)
		if previousCode == "" {
			return Snapshot{}, errors.New("上一局房间号格式非法")
		}
	}
	now := s.now()

	var row roomRow
	for attempt := 0; attempt < maxCodeRetries; attempt++ {
		code, err := GenerateRoomCode(s.randReader)
		if err != nil {
			return Snapshot{}, err
		}
		txErr := s.withTx(ctx, func(tx DBTX) error {
			var previousID int64
			var guests []RoomMember
			if previousCode != "" {
				previous, err := s.store.GetRoomByCodeTx(ctx, tx, previousCode)
				if err != nil {
					return err
				}
				role, err := s.store.GetMemberRoleTx(ctx, tx, previous.id, ownerID)
				if err != nil {
					return err
				}
				if previous.status != RoomClosed {
					return errors.New("请先结束上一局")
				}
				previousID = previous.id
				if params.ReuseGuests {
					if role != RoleOwner && role != RoleAdmin {
						return ErrForbidden
					}
					err = json.Unmarshal([]byte(previous.settingsJSON), &norm)
					if err != nil {
						return err
					}
					params.Location = locationFromRow(previous)
					guests, err = s.store.ListMembersTx(ctx, tx, previous.id)
					if err != nil {
						return err
					}
				}
				norm.InitialScore = 0
			}
			settingsJSON, err := json.Marshal(norm)
			if err != nil {
				return err
			}
			id, err := s.store.InsertRoomTx(ctx, tx, roomRow{
				code: code, title: norm.Title, ownerUserID: ownerID, previousRoomID: previousID,
				settingsJSON: string(settingsJSON), createdAt: now,
				locationName: params.Location.Name, locationAddress: params.Location.Address,
				latitude: params.Location.Latitude, longitude: params.Location.Longitude,
			})
			if err != nil {
				return err
			}
			if _, err := s.store.AddMemberTx(ctx, tx, id, ownerID, RoleOwner, now); err != nil {
				return err
			}
			count := 1
			for _, guest := range guests {
				if !guest.IsGuest || guest.UserID == ownerID {
					continue
				}
				if count >= s.maxMembers {
					return ErrRoomFull
				}
				err = s.store.AddGuestTx(ctx, tx, id, guest.UserID, now)
				if err != nil {
					return err
				}
				count++
			}
			if err := s.store.InsertAuditTx(ctx, tx, id, ownerID, "room_created",
				map[string]any{"code": code, "location": params.Location.Name, "previousRoomCode": previousCode}, now); err != nil {
				return err
			}
			r, err := s.store.GetRoomByIDTx(ctx, tx, id)
			if err != nil {
				return err
			}
			row = r
			return nil
		})
		if errors.Is(txErr, ErrCodeConflict) {
			continue
		}
		if txErr != nil {
			return Snapshot{}, txErr
		}
		// 事务已提交，走普通连接读快照。
		return s.snapshotOf(ctx, s.store.db, row)
	}
	return Snapshot{}, errors.New("房号生成连续冲突，请重试")
}

// Close 结束本局并归档，成员与账单保留，重复调用不重复写审计
func (s *Service) Close(ctx context.Context, code string, actorID int64) error {
	return s.withTx(ctx, func(tx DBTX) error {
		room, err := s.store.GetRoomByCodeTx(ctx, tx, code)
		if err != nil {
			return err
		}
		_, err = s.store.RequireRoleTx(ctx, tx, room.id, actorID, RoleOwner, RoleAdmin)
		if err != nil {
			return err
		}
		if room.status == RoomClosed {
			return nil
		}
		now := s.now()
		err = s.store.CloseRoomTx(ctx, tx, room.id, now)
		if err != nil {
			return err
		}
		return s.store.InsertAuditTx(ctx, tx, room.id, actorID, "room_closed", nil, now)
	})
}

// NextRoom 沿用旧局手动成员开新局，旧账仅关联，不计入新局
func (s *Service) NextRoom(ctx context.Context, code string, actorID int64) (Snapshot, error) {
	return s.CreateRoom(ctx, actorID, CreateRoomParams{PreviousRoomCode: code, ReuseGuests: true})
}

// UpdateSettings 在同一事务中鉴权、合并设置、推进版本并写审计。
func (s *Service) UpdateSettings(ctx context.Context, code string, actorID int64, patch SettingsPatch) (Snapshot, error) {
	var result Snapshot
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.store.GetRoomByCodeTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if _, err := s.store.RequireRoleTx(ctx, tx, row.id, actorID, RoleOwner, RoleAdmin); err != nil {
			return err
		}
		if row.status != RoomActive {
			return ErrRoomNotFound
		}
		var current RoomSettings
		if err := json.Unmarshal([]byte(row.settingsJSON), &current); err != nil {
			return err
		}
		next, err := patch.Apply(current)
		if err != nil {
			return err
		}
		if next != current {
			raw, err := json.Marshal(next)
			if err != nil {
				return err
			}
			if err := s.store.UpdateSettingsTx(ctx, tx, row.id, next.Title, string(raw)); err != nil {
				return err
			}
			if err := s.store.InsertAuditTx(ctx, tx, row.id, actorID, "settings_changed",
				map[string]any{"before": current, "after": next}, s.now()); err != nil {
				return err
			}
			row, err = s.store.GetRoomByIDTx(ctx, tx, row.id)
			if err != nil {
				return err
			}
		}
		result, err = s.snapshotOf(ctx, tx, row)
		return err
	})
	return result, err
}

// UpdateLocation 更新房间地点，仅 owner/admin 可操作。
func (s *Service) UpdateLocation(ctx context.Context, code string, actorID int64, loc Location) (Snapshot, error) {
	if !loc.Valid() {
		return Snapshot{}, errors.New("地点至少需要名称")
	}
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return Snapshot{}, err
	}
	role, err := s.store.GetMemberRoleTx(ctx, s.store.db, row.id, actorID)
	if err != nil {
		return Snapshot{}, err
	}
	if role != RoleOwner && role != RoleAdmin {
		return Snapshot{}, ErrForbidden
	}
	now := s.now()
	err = s.withTx(ctx, func(tx DBTX) error {
		if err := s.store.UpdateLocationTx(ctx, tx, row.id, loc); err != nil {
			return err
		}
		return s.store.InsertAuditTx(ctx, tx, row.id, actorID, "location_changed",
			map[string]any{"location": loc.Name}, now)
	})
	if err != nil {
		return Snapshot{}, err
	}
	updated, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return Snapshot{}, err
	}
	return s.snapshotOf(ctx, s.store.db, updated)
}

// ListMyRooms 我参与过的酒局（含已关房），游标分页。
func (s *Service) ListMyRooms(ctx context.Context, userID int64, statusFilter string, cursor int64, limit int) ([]RoomSummary, int64, error) {
	if statusFilter != "" && statusFilter != RoomActive && statusFilter != RoomClosed {
		return nil, 0, errors.New("状态过滤值非法")
	}
	return s.store.ListMyRooms(ctx, userID, statusFilter, cursor, limit)
}

// ShareInfo 生成分享卡片数据，仅房间成员可取（含已关房档案）。
func (s *Service) ShareInfo(ctx context.Context, code string, userID int64) (ShareInfo, error) {
	row, err := s.store.GetRoomAnyStatus(ctx, code)
	if err != nil {
		return ShareInfo{}, err
	}
	if _, err := s.store.GetMemberRoleTx(ctx, s.store.db, row.id, userID); err != nil {
		return ShareInfo{}, err
	}
	count, err := s.store.CountMembersTx(ctx, s.store.db, row.id)
	if err != nil {
		return ShareInfo{}, err
	}
	loc := locationFromRow(row)
	title := row.title
	if title == "" {
		title = "麟州集聚会"
	}
	return ShareInfo{
		Code: row.code, Title: title, Location: loc,
		CreatedAt: row.createdAt, ClosedAt: row.closedAt.Int64,
		MemberCount: int32(count),
		PagePath:    "pages/room/join?room=" + row.code,
		Scene:       "room=" + row.code,
	}, nil
}

// Join 进房，重复进房幂等，不产生重复成员与审计。
func (s *Service) Join(ctx context.Context, code string, userID int64) (Snapshot, error) {
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return Snapshot{}, err
	}
	now := s.now()

	err = s.withTx(ctx, func(tx DBTX) error {
		if _, err := s.store.GetMemberRoleTx(ctx, tx, row.id, userID); err == nil {
			return nil // 已在房间，幂等返回
		} else if !errors.Is(err, ErrNotMember) {
			return err
		}
		count, err := s.store.CountMembersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		if count >= s.maxMembers {
			return ErrRoomFull
		}
		added, err := s.store.AddMemberTx(ctx, tx, row.id, userID, RoleMember, now)
		if err != nil {
			return err
		}
		if added {
			if err := s.store.InsertAuditTx(ctx, tx, row.id, userID, "member_joined", nil, now); err != nil {
				return err
			}
			return s.store.BumpVersionTx(ctx, tx, row.id)
		}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	return s.snapshotOf(ctx, s.store.db, row)
}

// AddGuest 房主手动添加成员，用户、成员、版本与审计同事务提交
func (s *Service) AddGuest(ctx context.Context, code string, actorID int64, nickname string) (RoomMember, error) {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" || utf8.RuneCountInString(nickname) > 24 {
		return RoomMember{}, errors.New("成员名字须为 1–24 个字符")
	}
	var out RoomMember
	err := s.withTx(ctx, func(tx DBTX) error {
		room, err := s.store.GetActiveRoomInfoTx(ctx, tx, code)
		if err != nil {
			return err
		}
		_, err = s.store.RequireRoleTx(ctx, tx, room.ID, actorID, RoleOwner)
		if err != nil {
			return err
		}
		count, err := s.store.CountMembersTx(ctx, tx, room.ID)
		if err != nil {
			return err
		}
		if count >= s.maxMembers {
			return ErrRoomFull
		}
		user, err := s.users.CreateTempTx(ctx, tx, nickname)
		if err != nil {
			return err
		}
		now := s.now()
		err = s.store.AddGuestTx(ctx, tx, room.ID, user.ID, now)
		if err != nil {
			return err
		}
		err = s.store.BumpVersionTx(ctx, tx, room.ID)
		if err != nil {
			return err
		}
		err = s.store.InsertAuditTx(ctx, tx, room.ID, actorID, "guest_added",
			map[string]any{"userId": user.ID, "nickname": nickname}, now)
		if err != nil {
			return err
		}
		out = RoomMember{UserID: user.ID, Nickname: nickname, Role: RoleMember, JoinedAt: now, IsGuest: true}
		return nil
	})
	return out, err
}

// Leave 退房；owner 退房直接关房。
func (s *Service) Leave(ctx context.Context, code string, userID int64) error {
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return err
	}
	now := s.now()

	return s.withTx(ctx, func(tx DBTX) error {
		role, err := s.store.GetMemberRoleTx(ctx, tx, row.id, userID)
		if err != nil {
			return err
		}
		if role == RoleOwner {
			if err := s.store.CloseRoomTx(ctx, tx, row.id, now); err != nil {
				return err
			}
			return s.store.InsertAuditTx(ctx, tx, row.id, userID, "room_closed", nil, now)
		}
		removed, err := s.store.RemoveMemberTx(ctx, tx, row.id, userID)
		if err != nil {
			return err
		}
		if removed {
			if err := s.store.InsertAuditTx(ctx, tx, row.id, userID, "member_left", nil, now); err != nil {
				return err
			}
			return s.store.BumpVersionTx(ctx, tx, row.id)
		}
		return nil
	})
}

// SnapshotOf 成员视角的房间快照，非成员拒绝；已关房的档案成员仍可查看。
func (s *Service) SnapshotOf(ctx context.Context, code string, userID int64) (Snapshot, error) {
	row, err := s.store.GetRoomAnyStatus(ctx, code)
	if err != nil {
		return Snapshot{}, err
	}
	if _, err := s.store.GetMemberRoleTx(ctx, s.store.db, row.id, userID); err != nil {
		return Snapshot{}, err
	}
	return s.snapshotOf(ctx, s.store.db, row)
}

func locationFromRow(row roomRow) Location {
	return Location{
		Name:      row.locationName,
		Address:   row.locationAddress,
		Latitude:  row.latitude,
		Longitude: row.longitude,
	}
}

func (s *Service) snapshotOf(ctx context.Context, tx DBTX, row roomRow) (Snapshot, error) {
	var settings RoomSettings
	if err := json.Unmarshal([]byte(row.settingsJSON), &settings); err != nil {
		return Snapshot{}, err
	}
	members, err := s.store.ListMembersTx(ctx, tx, row.id)
	if err != nil {
		return Snapshot{}, err
	}
	previousCode := ""
	if row.previousRoomID != 0 {
		previous, err := s.store.GetRoomByIDTx(ctx, tx, row.previousRoomID)
		if err != nil {
			return Snapshot{}, err
		}
		previousCode = previous.code
	}
	return Snapshot{
		Room: Room{
			PreviousRoomCode: previousCode,
			Code:             row.code,
			Settings:         settings,
			OwnerUserID:      row.ownerUserID,
			Status:           row.status,
			Version:          row.version,
			CreatedAt:        row.createdAt,
			Location:         locationFromRow(row),
			ClosedAt:         row.closedAt.Int64,
		},
		Members: members,
	}, nil
}

func (s *Service) withTx(ctx context.Context, fn func(tx DBTX) error) error {
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
