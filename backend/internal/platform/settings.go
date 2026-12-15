package platform

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var ErrInvalidSettings = errors.New("房间设置非法")

// SettingsPatch 仅描述可修改项；指针区分省略与显式 false/空标题。
type SettingsPatch struct {
	BottleSize *int32  `json:"bottleSize"`
	UnitName   *string `json:"unitName"`
	AllowDebt  *bool   `json:"allowDebt"`
	Title      *string `json:"title"`
}

func (p SettingsPatch) Apply(current RoomSettings) (RoomSettings, error) {
	if p.BottleSize == nil && p.UnitName == nil && p.AllowDebt == nil && p.Title == nil {
		return RoomSettings{}, fmt.Errorf("%w：请至少修改一项", ErrInvalidSettings)
	}
	out := current
	if p.BottleSize != nil {
		if *p.BottleSize < 1 || *p.BottleSize > 1000 {
			return RoomSettings{}, fmt.Errorf("%w：每瓶须为 1–1000 个单位", ErrInvalidSettings)
		}
		out.BottleSize = *p.BottleSize
	}
	if p.UnitName != nil {
		name := strings.TrimSpace(*p.UnitName)
		if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 4 {
			return RoomSettings{}, fmt.Errorf("%w：单位名须为 1–4 个字符", ErrInvalidSettings)
		}
		out.UnitName = name
	}
	if p.AllowDebt != nil {
		out.AllowDebt = *p.AllowDebt
	}
	if p.Title != nil {
		title := strings.TrimSpace(*p.Title)
		if !utf8.ValidString(title) || utf8.RuneCountInString(title) > 40 {
			return RoomSettings{}, fmt.Errorf("%w：房间名最多 40 个字符", ErrInvalidSettings)
		}
		out.Title = title
	}
	return out, nil
}
