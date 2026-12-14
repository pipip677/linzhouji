package drink

import "errors"

// 模块内业务错误，server 层映射到 apperr 错误码。
var (
	ErrInvalidKind    = errors.New("记分类型或划瓶参数非法")
	ErrInvalidDelta   = errors.New("记分变化量非法")
	ErrDebtNotAllowed = errors.New("本房间不允许欠酒")
	ErrRecordRevoked  = errors.New("流水已撤销，不能重复操作")
	ErrRecordNotFound = errors.New("记分流水不存在")
)
