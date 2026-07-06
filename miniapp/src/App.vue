<script setup lang="ts">
import { onLaunch, onShow, onHide } from '@dcloudio/uni-app'

onLaunch(() => {
  console.log('App Launch')
})

onShow(() => {
  console.log('App Show')
})

onHide(() => {
  console.log('App Hide')
})
</script>

<style>
/* BKsoftUI v2.0 黑红主题 - 全局样式 */
/* 协议基准：页面底色 #000000 纯黑 */
page {
  background-color: #000000;
  color: #ffffff;
  font-family: 'SimHei', 'Microsoft YaHei', sans-serif;
  font-size: 28rpx;
  font-weight: bold;
  line-height: 1.6;
}

/* === 品牌 shimmer 动画 === */
@keyframes bk-shimmer {
  0% { background-position: -200% center; }
  100% { background-position: 200% center; }
}

.bk-brand-text {
  font-size: 56rpx;
  font-weight: 900;
  letter-spacing: 6rpx;
  background: linear-gradient(135deg, #ffffff 0%, #e63946 50%, #ffffff 100%);
  background-size: 200% auto;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: bk-shimmer 4s linear infinite;
}

.bk-brand-subtitle {
  font-size: 26rpx;
  font-weight: 400;
  color: #cccccc;
  letter-spacing: 4rpx;
  margin-top: 8rpx;
}

/* === 玻璃态卡片 === */
.bk-card {
  background: rgba(18, 18, 18, 0.95);
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  border-radius: 24rpx;
  padding: 40rpx;
  margin-bottom: 32rpx;
  box-shadow: 0 4rpx 30rpx rgba(0, 0, 0, 0.4);
}

.bk-card:active {
  background: rgba(25, 25, 25, 0.8);
  border-color: rgba(230, 57, 70, 0.25);
}

/* === 主按钮 (协议 9.1 Primary) === */
/* 渐变背景 135deg #e63946 → #b71c1c */
.bk-btn-primary {
  background: linear-gradient(135deg, #e63946, #b71c1c);
  color: #ffffff;
  border: none;
  border-radius: 16rpx;
  padding: 24rpx 48rpx;
  font-size: 30rpx;
  font-weight: bold;
  text-align: center;
  letter-spacing: 4rpx;
}

.bk-btn-primary:active {
  background: linear-gradient(135deg, #c62d39, #9a1616);
  box-shadow: 0 0 40rpx rgba(230, 57, 70, 0.4);
}

/* === 次要按钮 (协议 9.1 默认按钮) === */
.bk-btn-secondary {
  background: rgba(255, 255, 255, 0.08);
  color: #ffffff;
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  border-radius: 16rpx;
  padding: 24rpx 48rpx;
  font-size: 30rpx;
  font-weight: bold;
  text-align: center;
}

.bk-btn-secondary:active {
  background: rgba(255, 255, 255, 0.12);
  border-color: #e63946;
  color: #e63946;
}

/* === 输入框 (协议 9.2) === */
.bk-input {
  background: rgba(255, 255, 255, 0.08);
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  border-radius: 16rpx;
  padding: 20rpx 24rpx;
  color: #ffffff;
  font-size: 28rpx;
  font-weight: bold;
  width: 100%;
  box-sizing: border-box;
}

.bk-input:focus {
  border-color: #e63946;
}

/* === 页面容器 === */
.bk-page {
  min-height: 100vh;
  background: #000000;
  padding: 32rpx;
}

/* === 文本样式 (协议 2.4) === */
/* 主文字 #ffffff / 次要文字 #cccccc / 占位符 #888888 / 强调文字 #ff6b6b */
.bk-text-primary {
  color: #e63946;
}

.bk-text-secondary {
  color: #cccccc;
}

.bk-text-muted {
  color: #888888;
}

.bk-text-accent {
  color: #ff6b6b;
}

/* === 分割线 (协议 2.5 弱分隔边框) === */
.bk-divider {
  height: 1rpx;
  background: rgba(255, 255, 255, 0.12);
  margin: 32rpx 0;
}

/* === 空状态 === */
.bk-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 120rpx 40rpx;
  color: #888888;
  font-size: 28rpx;
}

.bk-empty-icon {
  font-size: 96rpx;
  margin-bottom: 32rpx;
}

/* === 加载状态 === */
.bk-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  color: #cccccc;
  font-size: 26rpx;
}

/* === 标签 (协议 9.6) === */
.bk-tag {
  display: inline-block;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
  font-size: 22rpx;
  font-weight: bold;
  background: rgba(255, 255, 255, 0.1);
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  color: #ffffff;
}

.bk-tag-success {
  background: rgba(76, 175, 80, 0.15);
  color: #4caf50;
  border-color: rgba(76, 175, 80, 0.25);
}

.bk-tag-warning {
  background: rgba(255, 152, 0, 0.15);
  color: #ff9800;
  border-color: rgba(255, 152, 0, 0.25);
}

.bk-tag-error {
  background: rgba(230, 57, 70, 0.15);
  color: #e63946;
  border-color: rgba(230, 57, 70, 0.25);
}

.bk-tag-info {
  background: rgba(158, 158, 158, 0.15);
  color: #9e9e9e;
  border-color: rgba(158, 158, 158, 0.25);
}
</style>
