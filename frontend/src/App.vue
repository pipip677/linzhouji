<script setup lang="ts">
import { onLaunch } from '@dcloudio/uni-app'
import { useAuth } from '@/store/auth'

const { init } = useAuth()

onLaunch(() => {
  // 启动时若本地有 token 则回查用户，失败静默（request 层会清 token）。
  void init()
})
</script>

<style>
/*
 * 麟州集设计 token：白底 + 绿金主题，视觉对齐麻将模块。
 * 统一在 page 上声明 CSS 变量，所有页面/组件引用 var(--lz-*)，
 * 调整主题只改这一处，禁止在业务页面散落硬编码色值。
 */
page {
  /* 品牌主色（绿） */
  --lz-primary: #1f7a49;
  --lz-primary-light: #2f9e63;
  --lz-primary-gradient: linear-gradient(135deg, #2f9e63, #1f7a49);
  --lz-primary-bg: #eef3f0;

  /* 强调色（金） */
  --lz-gold: #e8942f;
  --lz-gold-light: #f6c453;
  --lz-gold-gradient: linear-gradient(135deg, #f6c453, #e8942f);
  --lz-gold-bg: #fff3d0;
  --lz-gold-text: #8a6d1d;

  /* 中性色 */
  --lz-bg: #f5f5f3;
  --lz-card: #ffffff;
  --lz-text: #1f2d26;
  --lz-text-sub: #5b7a6c;
  --lz-text-muted: #9aa7a0;
  --lz-border: #e3e8e5;

  /* 状态色 */
  --lz-danger: #d94b4b;
  --lz-danger-bg: #fdeceb;
  --lz-plus: #1f7a49;
  --lz-minus: #c0392b;

  /* 形状 */
  --lz-radius-card: 24rpx;
  --lz-radius-btn: 20rpx;
  --lz-shadow-card: 0 10rpx 30rpx rgba(0, 0, 0, 0.08);

  background-color: var(--lz-bg);
  min-height: 100%;
  color: var(--lz-text);
  font-size: 28rpx;
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

view,
text,
button,
input {
  box-sizing: border-box;
}

/* 通用卡片 */
.lz-card {
  background: var(--lz-card);
  border-radius: var(--lz-radius-card);
  box-shadow: var(--lz-shadow-card);
  padding: 32rpx;
}

/* 主按钮（绿渐变） */
.lz-btn {
  border-radius: var(--lz-radius-btn);
  height: 96rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  font-weight: 700;
  color: #fff;
  background: var(--lz-primary-gradient);
  box-shadow: 0 8rpx 20rpx rgba(31, 122, 73, 0.3);
  border: none;
}
.lz-btn::after {
  border: none;
}
.lz-btn:active {
  transform: scale(0.98);
}
.lz-btn[disabled] {
  opacity: 0.4;
  box-shadow: none;
}

/* 金色强调按钮 */
.lz-btn-gold {
  background: var(--lz-gold-gradient);
  color: #5b3d06;
  box-shadow: 0 8rpx 20rpx rgba(232, 148, 47, 0.35);
}

/* 描边次按钮 */
.lz-btn-ghost {
  background: var(--lz-primary-bg);
  color: var(--lz-primary);
  box-shadow: none;
}

.safe-bottom {
  padding-bottom: calc(24rpx + env(safe-area-inset-bottom));
}

/*
 * 麻将模块兼容类（迁移自原 uni-app 工程的全局样式）。
 * 麻将页面与组件仍使用 .mj-* 命名，这里复用同一套 --lz-* token，
 * 保证与喝酒记分模块视觉一致，色值不重复硬编码。
 */
.mj-card {
  background: var(--lz-card);
  border-radius: 24rpx;
  box-shadow: 0 10rpx 30rpx rgba(0, 0, 0, 0.18);
}

.mj-btn {
  border-radius: 20rpx;
  height: 96rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 34rpx;
  font-weight: 700;
  color: #fff;
  background: var(--lz-primary-gradient);
  box-shadow: 0 8rpx 20rpx rgba(31, 122, 73, 0.35);
  border: none;
}

.mj-btn::after {
  border: none;
}

.mj-btn:active {
  transform: scale(0.98);
}

.mj-btn-gold {
  background: var(--lz-gold-gradient);
  color: #5b3d06;
  box-shadow: 0 8rpx 20rpx rgba(232, 148, 47, 0.4);
}

.mj-btn-ghost {
  background: var(--lz-primary-bg);
  border: 2rpx solid var(--lz-border);
  color: var(--lz-primary);
  box-shadow: none;
}

.mj-btn[disabled],
.mj-btn.mj-btn[disabled] {
  opacity: 0.4;
  box-shadow: none;
}
</style>
