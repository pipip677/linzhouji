package mahjong

import "errors"

// service 业务错误，server 层映射到 apperr 错误码。
var (
	ErrRoomEnded        = errors.New("该房间已结束")
	ErrRoundSettled     = errors.New("本局已结算，请房主再来一局")
	ErrSettling         = errors.New("结算确认中，请先撤回或确认结算")
	ErrNotPlayer        = errors.New("你不是该房间成员")
	ErrRoomFull         = errors.New("房间已满")
	ErrHostOnly         = errors.New("只有房主能执行该操作")
	ErrNeedTwoPlayers   = errors.New("至少需要 2 人")
	ErrAlreadyStarted   = errors.New("本局已开始")
	ErrReverseSelf      = errors.New("冲正记录不能再冲正")
	ErrAlreadyReversed  = errors.New("该笔已经冲正过")
	ErrOnlyPayeeReverse = errors.New("只有原收款人才能冲正这笔")
	ErrPlayerHasScore   = errors.New("该玩家已参与给分，请先结算再处理")
	ErrGameInProgress   = errors.New("游戏进行中，请先结算再结束房间")
	ErrNeedOtherConfirm = errors.New("需要其他玩家确认，房主不能自己确认")
	ErrNoPending        = errors.New("当前没有待确认的结算")
	ErrTransferState    = errors.New("该转账当前状态不能执行此操作")
	ErrOnlyPayeeConfirm = errors.New("只有收款方才能确认或拒收这笔转账")
	ErrNoPendingTransfer = errors.New("没有待你确认的转账")
)
