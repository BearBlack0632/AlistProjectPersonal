<template>
  <view class="dashboard-page">
    <!-- 粒子背景 -->
    <view class="particles">
      <view class="particle" v-for="i in 20" :key="i" :style="particleStyle(i)"></view>
    </view>

    <!-- 品牌头部 -->
    <view class="brand-header">
      <view class="brand-glow"></view>
      <text class="brand-title">BKsoftware</text>
      <view class="brand-line"></view>
      <text class="brand-subtitle">GATEWAY CONTROL CENTER</text>
    </view>

    <!-- 中心功能卡片 -->
    <view class="card-grid">
      <view class="dash-card" @click="goAccess">
        <view class="card-glow"></view>
        <view class="card-icon-wrap">
          <text class="card-icon">&#128273;</text>
        </view>
        <text class="card-title">访问码</text>
        <text class="card-desc">解锁 · 管理文件夹</text>
        <view class="card-arrow">
          <text class="arrow-icon">&#10095;</text>
        </view>
      </view>

      <view class="dash-card" @click="goSurvey">
        <view class="card-glow"></view>
        <view class="card-icon-wrap">
          <text class="card-icon">&#128221;</text>
        </view>
        <text class="card-title">问卷</text>
        <text class="card-desc">查看 · 填写问卷</text>
        <view class="card-arrow">
          <text class="arrow-icon">&#10095;</text>
        </view>
      </view>
    </view>

    <!-- 底部状态 -->
    <view class="status-bar">
      <view class="status-dot"></view>
      <text class="status-text">SYSTEM ONLINE</text>
    </view>
  </view>
</template>

<script setup lang="ts">
function goAccess() {
  uni.navigateTo({ url: '/pages/access/index' })
}

function goSurvey() {
  uni.navigateTo({ url: '/pages/survey/list' })
}

function particleStyle(i: number) {
  const size = 2 + Math.random() * 4
  const left = Math.random() * 100
  const top = Math.random() * 100
  const duration = 3 + Math.random() * 6
  const delay = Math.random() * 4
  return {
    width: `${size}rpx`,
    height: `${size}rpx`,
    left: `${left}%`,
    top: `${top}%`,
    animationDuration: `${duration}s`,
    animationDelay: `${delay}s`,
  }
}
</script>

<style scoped>
.dashboard-page {
  min-height: 100vh;
  background: #000000;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  padding: 0 48rpx;
}

/* === 粒子背景 === */
.particles {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
}

.particle {
  position: absolute;
  border-radius: 50%;
  background: rgba(230, 57, 70, 0.4);
  animation: particle-float linear infinite;
  opacity: 0;
}

@keyframes particle-float {
  0% { opacity: 0; transform: translateY(0) scale(1); }
  20% { opacity: 0.8; }
  80% { opacity: 0.3; }
  100% { opacity: 0; transform: translateY(-120rpx) scale(0.5); }
}

/* === 品牌头部 === */
.brand-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 80rpx;
  position: relative;
}

.brand-glow {
  position: absolute;
  width: 300rpx;
  height: 300rpx;
  border-radius: 50%;
  background: rgba(230, 57, 70, 0.12);
  top: -80rpx;
  pointer-events: none;
}

.brand-title {
  font-size: 64rpx;
  font-weight: 900;
  letter-spacing: 8rpx;
  background: linear-gradient(135deg, #ffffff 0%, #e63946 40%, #ffffff 60%, #e63946 100%);
  background-size: 300% auto;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: shimmer 5s linear infinite;
}

@keyframes shimmer {
  0% { background-position: 0% center; }
  100% { background-position: 300% center; }
}

.brand-line {
  width: 200rpx;
  height: 2rpx;
  background: linear-gradient(90deg, transparent, #e63946, transparent);
  margin: 20rpx 0;
}

.brand-subtitle {
  font-size: 22rpx;
  font-weight: 400;
  color: #666666;
  letter-spacing: 10rpx;
}

/* === 功能卡片 === */
.card-grid {
  display: flex;
  gap: 32rpx;
  width: 100%;
  max-width: 650rpx;
}

.dash-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 48rpx 24rpx;
  background: rgba(18, 18, 18, 0.95);
  border: 1rpx solid rgba(255, 255, 255, 0.1);
  border-radius: 24rpx;
  position: relative;
  overflow: hidden;
}

.dash-card:active {
  border-color: rgba(230, 57, 70, 0.5);
  transform: scale(0.97);
}

.card-glow {
  position: absolute;
  width: 200rpx;
  height: 200rpx;
  border-radius: 50%;
  background: rgba(230, 57, 70, 0.08);
  top: -60rpx;
  right: -60rpx;
  pointer-events: none;
}

.card-icon-wrap {
  width: 96rpx;
  height: 96rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(230, 57, 70, 0.1);
  border: 1rpx solid rgba(230, 57, 70, 0.2);
  margin-bottom: 24rpx;
}

.card-icon {
  font-size: 44rpx;
}

.card-title {
  font-size: 32rpx;
  font-weight: 700;
  color: #ffffff;
  margin-bottom: 8rpx;
}

.card-desc {
  font-size: 22rpx;
  color: #888888;
  margin-bottom: 20rpx;
}

.card-arrow {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  background: rgba(230, 57, 70, 0.15);
}

.arrow-icon {
  font-size: 22rpx;
  color: #e63946;
}

/* === 底部状态 === */
.status-bar {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-top: 80rpx;
}

.status-dot {
  width: 12rpx;
  height: 12rpx;
  border-radius: 50%;
  background: #00ff88;
  box-shadow: 0 0 8rpx #00ff88;
  animation: pulse-dot 2s ease-in-out infinite;
}

@keyframes pulse-dot {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.status-text {
  font-size: 20rpx;
  color: #555555;
  letter-spacing: 6rpx;
}
</style>
