<script>
export default {
  onLaunch: function () {
    console.log('麻将记账 App Launch')
    // #ifdef H5
    // 跨标签页/H5 页面同步：其他标签页修改房间后，storage 事件触发本页刷新
    // （由各房间页面自行监听处理，这里只做全局兜底日志）
    // #endif
  },
  onShow: function () {},
  onHide: function () {},
}
</script>

<style>
/* ========== 全局主题：白底 + 绿金 ========== */
page {
  background: #f5f5f3;
  min-height: 100%;
  color: #1f2d26;
  font-size: 28rpx;
}

view,
text {
  box-sizing: border-box;
}

/* 通用卡片 */
.mj-card {
  background: #ffffff;
  border-radius: 24rpx;
  box-shadow: 0 10rpx 30rpx rgba(0, 0, 0, 0.18);
}

/* 主按钮（绿） */
.mj-btn {
  border-radius: 20rpx;
  height: 96rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 34rpx;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(135deg, #2f9e63, #1f7a49);
  box-shadow: 0 8rpx 20rpx rgba(31, 122, 73, 0.35);
}

.mj-btn:active {
  transform: scale(0.98);
}

/* 金色按钮（龙/强调） */
.mj-btn-gold {
  background: linear-gradient(135deg, #f6c453, #e8942f);
  color: #5b3d06;
  box-shadow: 0 8rpx 20rpx rgba(232, 148, 47, 0.4);
}

/* 次按钮（描边） */
.mj-btn-ghost {
  background: rgba(255, 255, 255, 0.1);
  border: 2rpx solid rgba(255, 255, 255, 0.45);
  color: #fff;
  box-shadow: none;
}

.mj-btn[disabled],
.mj-btn.mj-btn[disabled] {
  opacity: 0.4;
  box-shadow: none;
}

/* 安全区底部 */
.safe-bottom {
  padding-bottom: calc(24rpx + env(safe-area-inset-bottom));
}
</style>