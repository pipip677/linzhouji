package auth

import (
	"context"
	"database/sql"
	"errors"
)

// ErrUserNotFound 用户不存在。
var ErrUserNotFound = errors.New("用户不存在")

// DBTX 用户写入所需能力，支持在房间事务内创建临时成员
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Store auth 模块全部 SQL 收口处，只依赖 *sql.DB，不出现 HTTP 类型。
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// UpsertByOpenID 按 openid 查用户，不存在则创建；已存在则更新昵称头像。
func (s *Store) UpsertByOpenID(ctx context.Context, openID, nickname, avatarURL string) (User, bool, error) {
	now := timeNow()

	// 先查，区分新建与更新（SQLite 无 RETURNING 的旧版本兼容写法）。
	row := s.db.QueryRowContext(ctx,
		`SELECT id, openid, nickname, avatar_url, is_temp, created_at
		 FROM users WHERE openid = ?`, openID)
	u, err := scanUser(row)
	if err == nil {
		_, err = s.db.ExecContext(ctx,
			`UPDATE users SET nickname = ?, avatar_url = ? WHERE id = ?`,
			defaultNickname(nickname), avatarURL, u.ID)
		if err != nil {
			return User{}, false, err
		}
		u.Nickname = defaultNickname(nickname)
		u.AvatarURL = avatarURL
		return u, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, false, err
	}

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users(openid, nickname, avatar_url, is_temp, created_at)
		 VALUES(?, ?, ?, 0, ?)`,
		openID, defaultNickname(nickname), avatarURL, now)
	if err != nil {
		return User{}, false, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, false, err
	}
	return User{
		ID:        id,
		OpenID:    openID,
		Nickname:  defaultNickname(nickname),
		AvatarURL: avatarURL,
		IsTemp:    false,
		CreatedAt: now,
	}, true, nil
}

// CreateTemp 创建 H5/开发期临时账号（openid 为 NULL，is_temp=1）。
func (s *Store) CreateTemp(ctx context.Context, nickname string) (User, error) {
	return s.CreateTempTx(ctx, s.db, nickname)
}

// CreateTempTx 事务内创建临时用户，仅落库，不签发登录凭证
func (s *Store) CreateTempTx(ctx context.Context, tx DBTX, nickname string) (User, error) {
	now := timeNow()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO users(openid, nickname, avatar_url, is_temp, created_at)
		 VALUES(NULL, ?, '', 1, ?)`, defaultNickname(nickname), now)
	if err != nil {
		return User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}
	return User{ID: id, Nickname: defaultNickname(nickname), IsTemp: true, CreatedAt: now}, nil
}

// GetByID 鉴权中间件每请求查一次（角色在 room_member 另查，不放 JWT）。
func (s *Store) GetByID(ctx context.Context, id int64) (User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, openid, nickname, avatar_url, is_temp, created_at
		 FROM users WHERE id = ?`, id)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	return u, err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (User, error) {
	var u User
	var openID sql.NullString
	var isTemp int
	err := row.Scan(&u.ID, &openID, &u.Nickname, &u.AvatarURL, &isTemp, &u.CreatedAt)
	if err != nil {
		return User{}, err
	}
	u.OpenID = openID.String
	u.IsTemp = isTemp == 1
	return u, nil
}

func defaultNickname(name string) string {
	if name == "" {
		return "成员"
	}
	return name
}
