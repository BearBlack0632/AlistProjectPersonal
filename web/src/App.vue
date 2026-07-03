<template>
  <div class="app-wrapper">
    <!-- Sparkle particles background -->
    <div class="sparkle-container">
      <!-- Small dot particles -->
      <div v-for="i in 40" :key="'dot-'+i" class="sparkle-particle" :style="particleStyle(i)"></div>
      <!-- Medium glowing particles -->
      <div v-for="i in 15" :key="'glow-'+i" class="sparkle-particle particle-glow" :style="glowParticleStyle(i)"></div>
      <!-- Large slow drift particles -->
      <div v-for="i in 8" :key="'drift-'+i" class="sparkle-particle particle-drift" :style="driftParticleStyle(i)"></div>
      <!-- Tiny sparkle dust -->
      <div v-for="i in 20" :key="'dust-'+i" class="sparkle-particle particle-dust" :style="dustParticleStyle(i)"></div>
    </div>
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'
import { appearanceApi } from '@/api/files'

const authStore = useAuthStore()
authStore.restore()

// Load and apply appearance settings globally for all authenticated users
async function loadAndApplyAppearance() {
  try {
    const res = await appearanceApi.get()
    if (res.code === 0 && Array.isArray(res.data)) {
      const appearance: Record<string, string> = {}
      res.data.forEach((s: any) => { appearance[s.key] = s.value })
      applyAppearance(appearance)
    }
  } catch { /* ignore */ }
}

function applyAppearance(appearance: Record<string, string>) {
  // Custom CSS
  let styleEl = document.getElementById('custom-appearance-css')
  if (!styleEl) {
    styleEl = document.createElement('style')
    styleEl.id = 'custom-appearance-css'
    document.head.appendChild(styleEl)
  }
  styleEl.textContent = appearance.custom_css || ''

  // Background image
  if (appearance.background_image) {
    document.body.style.backgroundImage = `url(${appearance.background_image})`
    document.body.style.backgroundSize = 'cover'
    document.body.style.backgroundPosition = 'center'
    document.body.style.backgroundAttachment = 'fixed'
  } else {
    document.body.style.backgroundImage = ''
  }

  // Primary color
  if (appearance.primary_color) {
    document.documentElement.style.setProperty('--color-primary', appearance.primary_color)
  }

  // Detect background brightness and toggle light-bg class
  requestAnimationFrame(() => {
    const bg = getEffectiveBgColor()
    const lum = relativeLuminance(bg)
    if (lum > 0.4) {
      document.body.classList.add('light-bg')
    } else {
      document.body.classList.remove('light-bg')
    }
  })
}

function getEffectiveBgColor(): [number, number, number, number] {
  const bodyBg = window.getComputedStyle(document.body).backgroundColor
  const m = bodyBg.match(/rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*([\d.]+))?\s*\)/)
  if (m) return [Number(m[1]), Number(m[2]), Number(m[3]), m[4] !== undefined ? Number(m[4]) : 1]
  return [0, 0, 0, 1]
}

function relativeLuminance(rgb: [number, number, number, number]): number {
  const [r, g, b] = rgb.map(c => {
    const s = c / 255
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4)
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

// Apply on mount if user is logged in
if (localStorage.getItem('token')) {
  setTimeout(() => loadAndApplyAppearance(), 300)
}

function particleStyle(i: number) {
  const size = Math.random() * 4 + 1
  const left = Math.random() * 100
  const delay = Math.random() * 20
  const duration = Math.random() * 15 + 10
  const opacity = Math.random() * 0.5 + 0.1
  return {
    width: `${size}px`,
    height: `${size}px`,
    left: `${left}%`,
    animationDelay: `${delay}s`,
    animationDuration: `${duration}s`,
    opacity,
  }
}

function glowParticleStyle(i: number) {
  const size = Math.random() * 6 + 4
  const left = Math.random() * 100
  const delay = Math.random() * 25
  const duration = Math.random() * 12 + 14
  const opacity = Math.random() * 0.4 + 0.2
  return {
    width: `${size}px`,
    height: `${size}px`,
    left: `${left}%`,
    animationDelay: `${delay}s`,
    animationDuration: `${duration}s`,
    opacity,
  }
}

function driftParticleStyle(i: number) {
  const size = Math.random() * 8 + 6
  const left = Math.random() * 100
  const delay = Math.random() * 30
  const duration = Math.random() * 20 + 25
  const opacity = Math.random() * 0.25 + 0.05
  return {
    width: `${size}px`,
    height: `${size}px`,
    left: `${left}%`,
    animationDelay: `${delay}s`,
    animationDuration: `${duration}s`,
    opacity,
  }
}

function dustParticleStyle(i: number) {
  const size = Math.random() * 2 + 0.5
  const left = Math.random() * 100
  const delay = Math.random() * 15
  const duration = Math.random() * 8 + 6
  const opacity = Math.random() * 0.6 + 0.2
  return {
    width: `${size}px`,
    height: `${size}px`,
    left: `${left}%`,
    animationDelay: `${delay}s`,
    animationDuration: `${duration}s`,
    opacity,
  }
}
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body, #app {
  height: 100%;
  font-family: 'SimHei', '黑体', 'Microsoft YaHei', '微软雅黑', sans-serif;
  font-weight: bold;
  background: var(--bg-page, #000000);
  color: var(--text-color, #f5f5f5);
}

.app-wrapper {
  min-height: 100%;
  position: relative;
  overflow: auto;
}

/* Sparkle Particles */
.sparkle-container {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
}

.sparkle-particle {
  position: absolute;
  bottom: -10px;
  background: var(--color-primary, #e63946);
  border-radius: 50%;
  animation: float-particle linear infinite;
  box-shadow: 0 0 6px var(--color-primary, #e63946), 0 0 12px rgba(230, 57, 70, 0.3);
}

.sparkle-particle.particle-glow {
  box-shadow: 0 0 10px var(--color-primary, #e63946), 0 0 20px rgba(230, 57, 70, 0.4), 0 0 30px rgba(230, 57, 70, 0.15);
  animation: float-particle linear infinite, particle-pulse 3s ease-in-out infinite;
}

.sparkle-particle.particle-drift {
  border-radius: 50%;
  box-shadow: 0 0 15px var(--color-primary, #e63946), 0 0 30px rgba(230, 57, 70, 0.2);
  animation: float-drift linear infinite;
  filter: blur(1px);
}

.sparkle-particle.particle-dust {
  box-shadow: 0 0 3px var(--color-primary, #e63946);
  animation: float-dust linear infinite;
}

@keyframes particle-pulse {
  0%, 100% { transform: scale(1); filter: brightness(1); }
  50% { transform: scale(1.4); filter: brightness(1.5); }
}

@keyframes float-drift {
  0% { transform: translateY(100vh) translateX(0) rotate(0deg); opacity: 0; }
  10% { opacity: 0.3; }
  50% { transform: translateY(0vh) translateX(40px) rotate(180deg); }
  90% { opacity: 0.3; }
  100% { transform: translateY(-100vh) translateX(-20px) rotate(360deg); opacity: 0; }
}

@keyframes float-dust {
  0% { transform: translateY(100vh) translateX(0); opacity: 0; }
  15% { opacity: 0.8; }
  85% { opacity: 0.8; }
  100% { transform: translateY(-20vh) translateX(30px); opacity: 0; }
}

/* Global scrollbar styling */
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
::-webkit-scrollbar-track {
  background: rgba(0, 0, 0, 0.3);
}
::-webkit-scrollbar-thumb {
  background: rgba(230, 57, 70, 0.4);
  border-radius: 3px;
}
::-webkit-scrollbar-thumb:hover {
  background: rgba(230, 57, 70, 0.6);
}

/* Element Plus overrides — Glass morphism 20% opacity */
.el-card {
  background: var(--bg-color-card, rgba(0, 0, 0, 0.2)) !important;
  border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.12)) !important;
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  color: var(--text-color, #f5f5f5) !important;
  border-radius: var(--radius-md, 12px) !important;
  box-shadow: 0 4px 30px rgba(0, 0, 0, 0.1), inset 0 1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.06)) !important;
}

.el-card__header {
  border-bottom-color: var(--border-color-light, rgba(255, 255, 255, 0.08)) !important;
  -webkit-backdrop-filter: blur(10px);
  backdrop-filter: blur(10px);
}

.el-input__wrapper {
  background: rgba(255, 255, 255, 0.06) !important;
  border: 1px solid var(--glass-border) !important;
  box-shadow: none !important;
  -webkit-backdrop-filter: blur(8px);
  backdrop-filter: blur(8px);
}

.el-input__inner {
  color: var(--text-color, #f5f5f5) !important;
}

.el-table {
  --el-table-bg-color: transparent !important;
  --el-table-tr-bg-color: transparent !important;
  --el-table-header-bg-color: var(--glass-bg, rgba(255, 255, 255, 0.05)) !important;
  --el-table-row-hover-bg-color: rgba(230, 57, 70, 0.1) !important;
  --el-table-border-color: var(--border-color-light, rgba(255, 255, 255, 0.08)) !important;
  --el-table-text-color: var(--text-color, #f5f5f5) !important;
  --el-table-header-text-color: var(--text-color-secondary, #b0b0b0) !important;
  -webkit-backdrop-filter: blur(8px);
  backdrop-filter: blur(8px);
}

/* Fix striped row text visibility in dark theme */
.el-table .el-table__row--striped td.el-table__cell {
  background: rgba(255, 255, 255, 0.03) !important;
}

.el-table .el-table__row--striped.el-table__row:hover td.el-table__cell {
  background: rgba(230, 57, 70, 0.08) !important;
}

.el-pagination {
  --el-pagination-bg-color: transparent !important;
  --el-pagination-text-color: var(--text-color, #f5f5f5) !important;
  --el-pagination-button-bg-color: rgba(255, 255, 255, 0.05) !important;
}

.el-dialog {
  background: var(--bg-color-overlay, rgba(0, 0, 0, 0.2)) !important;
  border: 1px solid var(--glass-border) !important;
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2), inset 0 1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.06)) !important;
}

.el-message-box {
  background: var(--bg-color-overlay, rgba(0, 0, 0, 0.2)) !important;
  border: 1px solid var(--glass-border) !important;
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
}

.el-select-dropdown {
  background: var(--bg-color-overlay) !important;
  border: 1px solid var(--glass-border) !important;
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
}

.el-dropdown-menu {
  background: var(--bg-color-overlay) !important;
  border: 1px solid var(--glass-border) !important;
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15), inset 0 1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.06)) !important;
}

.el-dropdown-menu__item {
  color: var(--text-color, #f5f5f5) !important;
}

.el-dropdown-menu__item:hover {
  background: rgba(230, 57, 70, 0.15) !important;
}

body.theme-light-cyan .el-dropdown-menu__item:hover {
  background: rgba(0, 172, 193, 0.12) !important;
}

/* Popover / Tooltip glass */
.el-popover {
  background: var(--bg-color-overlay) !important;
  border: 1px solid var(--glass-border) !important;
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  color: var(--text-color, #f5f5f5) !important;
}

.el-popover.el-popper[x-placement^='bottom'] .popper__arrow::after,
.el-popover.el-popper[x-placement^='top'] .popper__arrow::after {
  border-bottom-color: var(--bg-color-overlay) !important;
  border-top-color: var(--bg-color-overlay) !important;
}

/* Tag glass */
.el-tag {
  background: rgba(255, 255, 255, 0.08) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  backdrop-filter: blur(8px);
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-tag {
  background: rgba(0, 0, 0, 0.05) !important;
  border-color: rgba(0, 0, 0, 0.1) !important;
  color: var(--text-color) !important;
}

body.light-bg .el-tag {
  background: rgba(0, 0, 0, 0.05) !important;
  border-color: rgba(0, 0, 0, 0.1) !important;
}

/* Button glass effect */
.el-button--default {
  background: rgba(255, 255, 255, 0.06) !important;
  border: 1px solid var(--glass-border) !important;
  backdrop-filter: blur(8px);
  color: var(--text-color, #f5f5f5) !important;
}

.el-button--default:hover {
  background: rgba(255, 255, 255, 0.1) !important;
  border-color: var(--color-primary) !important;
  color: var(--color-primary) !important;
}

body.theme-light-cyan .el-button--default {
  background: rgba(0, 0, 0, 0.04) !important;
  border-color: rgba(0, 0, 0, 0.12) !important;
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-button--default:hover {
  background: rgba(0, 0, 0, 0.08) !important;
  border-color: var(--color-primary) !important;
  color: var(--color-primary) !important;
}

body.light-bg .el-button--default {
  background: rgba(0, 0, 0, 0.04) !important;
  border-color: rgba(0, 0, 0, 0.12) !important;
  color: #1a1a1a !important;
}

body.light-bg .el-button--default:hover {
  background: rgba(0, 0, 0, 0.08) !important;
  border-color: var(--color-primary) !important;
  color: var(--color-primary) !important;
}

/* ===== theme-light-cyan component overrides ===== */
body.theme-light-cyan .el-card {
  color: var(--text-color) !important;
  box-shadow: 0 4px 30px rgba(0, 0, 0, 0.06), inset 0 1px 0 rgba(255, 255, 255, 0.5) !important;
}

body.theme-light-cyan .el-input__inner {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-input__wrapper {
  background: rgba(0, 0, 0, 0.04) !important;
  border-color: rgba(0, 0, 0, 0.12) !important;
}

body.theme-light-cyan .el-table {
  --el-table-text-color: var(--text-color) !important;
  --el-table-header-text-color: var(--text-color-secondary) !important;
  --el-table-row-hover-bg-color: rgba(0, 172, 193, 0.08) !important;
}

body.theme-light-cyan .el-table .el-table__row--striped td.el-table__cell {
  background: rgba(0, 0, 0, 0.02) !important;
}

body.theme-light-cyan .el-dialog {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-message-box {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-select-dropdown {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-select-dropdown__item {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-select-dropdown__item.hover,
body.theme-light-cyan .el-select-dropdown__item:hover {
  background: rgba(0, 172, 193, 0.08) !important;
}

body.theme-light-cyan .el-dropdown-menu {
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.06), inset 0 1px 0 rgba(255, 255, 255, 0.5) !important;
}

body.theme-light-cyan .el-dropdown-menu__item {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-dropdown-menu__item:hover {
  background: rgba(0, 172, 193, 0.1) !important;
  color: var(--color-primary-dark) !important;
}

body.theme-light-cyan .el-dropdown-menu__item--divided {
  border-top-color: rgba(0, 0, 0, 0.08) !important;
}

body.theme-light-cyan .el-popover {
  color: var(--text-color) !important;
}

body.theme-light-cyan .el-popover.el-popper[x-placement^='bottom'] .popper__arrow::after,
body.theme-light-cyan .el-popover.el-popper[x-placement^='top'] .popper__arrow::after {
  border-bottom-color: var(--bg-color-overlay) !important;
  border-top-color: var(--bg-color-overlay) !important;
}

body.theme-light-cyan .el-pagination {
  --el-pagination-text-color: var(--text-color) !important;
  --el-pagination-button-bg-color: rgba(0, 0, 0, 0.04) !important;
}

body.theme-light-cyan ::-webkit-scrollbar-track {
  background: rgba(0, 0, 0, 0.05);
}

body.theme-light-cyan ::-webkit-scrollbar-thumb {
  background: rgba(0, 172, 193, 0.3);
}

body.theme-light-cyan ::-webkit-scrollbar-thumb:hover {
  background: rgba(0, 172, 193, 0.5);
}

/* ===== Light background contrast override ===== */
/* When body has class "light-bg", switch text to dark for readability */
body.light-bg {
  --bg-page: #f0f2f5;
  --text-color: #1a1a1a;
  --text-color-secondary: #555;
  --text-color-placeholder: #999;
  --bg-color-card: rgba(255, 255, 255, 0.2);
  --bg-color-sidebar: rgba(245, 245, 245, 0.2);
  --bg-color-header: rgba(250, 250, 250, 0.2);
  --bg-color-overlay: rgba(255, 255, 255, 0.2);
  --border-color-light: rgba(0, 0, 0, 0.1);
  --glass-border: rgba(0, 0, 0, 0.1);
  --glass-bg: rgba(0, 0, 0, 0.03);
  --glass-highlight: rgba(255, 255, 255, 0.4);
}

body.light-bg .el-card {
  background: rgba(255, 255, 255, 0.2) !important;
  border-color: rgba(0, 0, 0, 0.1) !important;
  color: #1a1a1a !important;
  box-shadow: 0 4px 30px rgba(0, 0, 0, 0.06), inset 0 1px 0 rgba(255, 255, 255, 0.6) !important;
}

body.light-bg .el-input__inner {
  color: #1a1a1a !important;
}

body.light-bg .el-input__wrapper {
  background: rgba(0, 0, 0, 0.04) !important;
  border-color: rgba(0, 0, 0, 0.15) !important;
}

body.light-bg .el-table {
  --el-table-text-color: #1a1a1a !important;
  --el-table-header-text-color: #555 !important;
  --el-table-border-color: rgba(0, 0, 0, 0.08) !important;
  --el-table-header-bg-color: rgba(0, 0, 0, 0.03) !important;
  --el-table-row-hover-bg-color: rgba(230, 57, 70, 0.06) !important;
}

/* Fix striped row text visibility in light theme */
body.light-bg .el-table .el-table__row--striped td.el-table__cell {
  background: rgba(0, 0, 0, 0.02) !important;
}

body.light-bg .el-table .el-table__row--striped.el-table__row:hover td.el-table__cell {
  background: rgba(230, 57, 70, 0.06) !important;
}

body.light-bg .el-dialog {
  background: rgba(255, 255, 255, 0.2) !important;
  color: #1a1a1a !important;
}

body.light-bg .el-message-box {
  background: rgba(255, 255, 255, 0.2) !important;
  color: #1a1a1a !important;
}

body.light-bg .el-select-dropdown {
  background: rgba(255, 255, 255, 0.2) !important;
}

body.light-bg .el-dropdown-menu {
  background: rgba(255, 255, 255, 0.2) !important;
  border: 1px solid rgba(0, 0, 0, 0.1) !important;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.06), inset 0 1px 0 rgba(255, 255, 255, 0.5) !important;
}

body.light-bg .el-dropdown-menu__item {
  color: #1a1a1a !important;
}

body.light-bg .el-dropdown-menu__item:hover {
  background: rgba(0, 172, 193, 0.1) !important;
  color: #00838f !important;
}

body.light-bg .el-dropdown-menu__item--divided {
  border-top-color: rgba(0, 0, 0, 0.08) !important;
}

body.light-bg .el-pagination {
  --el-pagination-text-color: #1a1a1a !important;
  --el-pagination-button-bg-color: rgba(0, 0, 0, 0.05) !important;
}

body.light-bg ::-webkit-scrollbar-track {
  background: rgba(0, 0, 0, 0.05);
}

body.light-bg ::-webkit-scrollbar-thumb {
  background: rgba(230, 57, 70, 0.3);
}

body.light-bg .el-popover {
  background: rgba(255, 255, 255, 0.2) !important;
  border-color: rgba(0, 0, 0, 0.1) !important;
  color: #1a1a1a !important;
}

body.light-bg .el-popover.el-popper[x-placement^='bottom'] .popper__arrow::after,
body.light-bg .el-popover.el-popper[x-placement^='top'] .popper__arrow::after {
  border-bottom-color: rgba(255, 255, 255, 0.2) !important;
  border-top-color: rgba(255, 255, 255, 0.2) !important;
}

body.light-bg .el-select-dropdown__item {
  color: #1a1a1a !important;
}

body.light-bg .el-select-dropdown__item.hover,
body.light-bg .el-select-dropdown__item:hover {
  background: rgba(230, 57, 70, 0.06) !important;
}
</style>
