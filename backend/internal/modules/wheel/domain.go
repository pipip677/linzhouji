package wheel

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	maxItems       = 16
	maxLabelLength = 12
	sourceDefault  = "default"
	sourceCustom   = "custom"
)

var (
	defaultLabels     = [...]string{"羊肉面", "凉皮", "麻辣烫", "火锅", "烧烤", "盖饭", "饺子", "炒菜"}
	errInvalidLabel   = errors.New("名称须为 1–12 个字符")
	errDuplicateLabel = errors.New("这个选项已经在转盘里了")
	errItemLimit      = errors.New("转盘最多保留 16 个选项")
	errItemNotFound   = errors.New("找不到这个选项")
)

type item struct {
	ID        int64  `json:"id"`
	Label     string `json:"label"`
	Source    string `json:"source"`
	CreatedAt int64  `json:"createdAt"`
}

func normalizeLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if !utf8.ValidString(label) || label == "" || utf8.RuneCountInString(label) > maxLabelLength {
		return "", errInvalidLabel
	}
	return label, nil
}

func validateAddition(items []item, label string) error {
	for _, item := range items {
		if item.Label == label {
			return errDuplicateLabel
		}
	}
	if len(items) >= maxItems {
		return errItemLimit
	}
	return nil
}
