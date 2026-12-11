package main

import (
	"context"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules/mahjong"
)

// mahjongUserProvider 把 auth.Store 适配成麻将模块需要的用户资料接口，
// 避免 mahjong 直接依赖 auth 包或直读 users 表（防腐层）。
type mahjongUserProvider struct {
	store *auth.Store
}

func (p mahjongUserProvider) MahjongUser(ctx context.Context, userID int64) (mahjong.UserInfo, error) {
	u, err := p.store.GetByID(ctx, userID)
	if err != nil {
		return mahjong.UserInfo{}, err
	}
	return mahjong.UserInfo{
		ID:       u.ID,
		Nickname: u.Nickname,
		Avatar:   u.AvatarURL,
	}, nil
}
