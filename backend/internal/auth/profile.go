package auth

import (
	"context"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/pipip677/linzhouji/internal/apperr"
)

func validateNickname(nickname string) error {
	if !utf8.ValidString(nickname) || utf8.RuneCountInString(nickname) < 1 || utf8.RuneCountInString(nickname) > 24 {
		return &apperr.Error{Code: "BAD_REQUEST", Message: "昵称需为 1–24 个字符"}
	}
	return nil
}

// profileCompleted 是资料完善度的唯一判定（领域纯函数）：
// 已上传自有头像，且昵称是用户自定义值而非系统默认「成员」。
// 前端据此在进入小程序时弹出头像昵称补全引导。
func profileCompleted(nickname, avatarURL string) bool {
	return avatarURL != "" && nickname != "" && nickname != defaultNickname("")
}

func (s *Service) WithAvatars(avatars *AvatarStore) *Service {
	s.avatars = avatars
	return s
}

func (s *Service) UploadAvatar(ctx context.Context, userID int64, src io.Reader) (string, error) {
	if _, err := s.store.GetByID(ctx, userID); err != nil {
		return "", err
	}
	if s.avatars == nil {
		return "", apperr.ErrInternal
	}
	return s.avatars.Save(userID, src)
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, nickname string, avatarURL *string) (User, error) {
	nickname = strings.TrimSpace(nickname)
	if err := validateNickname(nickname); err != nil {
		return User{}, err
	}
	if avatarURL != nil && *avatarURL != "" {
		if s.avatars == nil || !s.avatars.Owns(userID, *avatarURL) {
			return User{}, &apperr.Error{Code: "BAD_REQUEST", Message: "请先上传自己的头像"}
		}
	}
	return s.store.UpdateProfile(ctx, userID, nickname, avatarURL)
}
