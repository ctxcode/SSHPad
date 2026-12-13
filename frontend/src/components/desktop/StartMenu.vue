<script setup lang="ts">
import { House } from '@element-plus/icons-vue'
import type { DesktopState } from '../../desktop/types'
import type { DesktopApp } from '../../desktop/apps'
import { desktopApps, extraApps } from '../../desktop/apps'
import { goHome, launchApp } from '../../desktop/desktopStore'
import { appInfo } from '../../store'

const props = defineProps<{ desktop: DesktopState }>()
const emit = defineEmits<{ (e: 'close'): void }>()

function launch(app: DesktopApp) {
  launchApp(props.desktop.id, app.key)
  emit('close')
}

function backHome() {
  goHome('machines')
  emit('close')
}
</script>

<template>
  <div class="start-backdrop" @pointerdown.self="emit('close')">
    <div class="start-menu" @pointerdown.stop>
      <div class="start-head">
        <div class="avatar">S</div>
        <div class="head-text">
          <div class="name">SSHPad</div>
          <div class="host">{{ desktop.username }}@{{ desktop.host }}</div>
        </div>
      </div>

      <div class="start-section">应用</div>
      <div class="app-grid">
        <button
          v-for="app in desktopApps"
          :key="app.key"
          class="app-item"
          type="button"
          @click="launch(app)"
        >
          <span class="app-icon"><el-icon><component :is="app.icon" /></el-icon></span>
          <span class="app-label">{{ app.label }}</span>
        </button>
      </div>

      <div class="start-section">系统工具</div>
      <div class="app-grid">
        <button
          v-for="app in extraApps"
          :key="app.key"
          class="app-item"
          type="button"
          @click="launch(app)"
        >
          <span class="app-icon"><el-icon><component :is="app.icon" /></el-icon></span>
          <span class="app-label">{{ app.label }}</span>
        </button>
      </div>

      <div class="start-foot">
        <button class="home-btn" type="button" @click="backHome">
          <el-icon><House /></el-icon>
          <span>返回首页</span>
        </button>
        <span class="foot-meta">v{{ appInfo.version || '26.12.13' }} · 免费开源</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.start-backdrop {
  position: fixed;
  inset: 0;
  z-index: 10040;
}

.start-menu {
  position: absolute;
  left: 12px;
  bottom: 72px;
  width: 420px;
  padding: 16px;
  border-radius: 16px;
  background: var(--sshgo-sidebar);
  border: 1px solid var(--sshgo-border);
  box-shadow: var(--sshgo-shadow);
  z-index: 10041;
}

.start-head {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--sshgo-border);
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 800;
  color: #fff;
  background: linear-gradient(135deg, var(--sshgo-primary), var(--sshgo-accent));
}

.head-text .name {
  font-size: 15px;
  font-weight: 700;
}

.head-text .host {
  font-size: 12px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.start-section {
  margin: 14px 4px 8px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.app-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 4px;
}

.app-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 7px;
  padding: 10px 4px;
  border-radius: 10px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text);
  cursor: pointer;
}

.app-item:hover {
  background: rgba(127, 127, 127, 0.12);
  border-color: var(--sshgo-border);
}

.app-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 21px;
  color: var(--sshgo-primary);
  background: var(--sshgo-panel-soft);
  border: 1px solid var(--sshgo-border);
}

.app-label {
  font-size: 12px;
}

.start-foot {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--sshgo-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.home-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 12px;
  border-radius: 8px;
  border: 1px solid var(--sshgo-border);
  background: var(--sshgo-panel-soft);
  color: var(--sshgo-text);
  font-size: 12px;
  cursor: pointer;
}

.home-btn:hover {
  border-color: var(--sshgo-primary);
}

.foot-meta {
  font-size: 11px;
  color: var(--sshgo-text-dim);
}
</style>
