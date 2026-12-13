<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Document, List, Monitor, Operation, Refresh, Setting } from '@element-plus/icons-vue'
import type { Component } from 'vue'
import ConnectionsView from './ConnectionsView.vue'
import SettingsView from './SettingsView.vue'
import { connections, appInfo, checkUpdate, monitorState, updateState } from '../store'
import { homeState, setHomeSection } from '../desktop/desktopStore'
import type { HomeSection } from '../desktop/desktopStore'
import { applyTheme, themeState, themes } from '../themes'

interface NavItem {
  key: HomeSection
  label: string
  icon: Component
}

const navItems: NavItem[] = [
  { key: 'machines', label: '机器管理', icon: Monitor },
  { key: 'commands', label: '命令中心', icon: Operation },
  { key: 'batch', label: '批处理任务', icon: List },
  { key: 'settings', label: '设置', icon: Setting },
  { key: 'help', label: '帮助文档', icon: Document },
]

const onlineCount = computed(() => {
  if (monitorState.interval <= 0) return 0
  return connections.filter((c) => monitorState.updates[c.id]?.online).length
})

const hasUpdate = computed(() => Boolean(updateState.info?.hasUpdate))
const checking = ref(false)

async function manualCheck() {
  if (checking.value) return
  checking.value = true
  try {
    const result = await checkUpdate()
    if (!result.ok) {
      ElMessage.error('检查更新失败：' + (result.message || '网络异常'))
    } else if (!result.hasUpdate) {
      ElMessage.success('已是最新版本')
    }
  } finally {
    checking.value = false
  }
}

const placeholder = computed(() => {
  switch (homeState.section) {
    case 'commands':
      return {
        title: '命令中心',
        desc: '集中管理常用命令与执行记录，将在后续版本提供。',
      }
    case 'batch':
      return {
        title: '批处理任务',
        desc: '批量添加机器、导入导出与批量执行命令，将在后续版本提供。',
      }
    case 'help':
      return {
        title: '帮助文档',
        desc: 'SSHPad 免费开源，本地直连 SSH 服务器，不经过任何中转，也不需要登录账号。',
      }
    default:
      return null
  }
})
</script>

<template>
  <div class="home-view">
    <aside class="home-sidebar">
      <div class="home-brand">
        <span class="logo"><span class="ssh">SSH</span><span class="pad">Pad</span></span>
        <span class="brand-sub">免费开源 SSH 面板</span>
      </div>

      <nav class="home-nav">
        <button
          v-for="item in navItems"
          :key="item.key"
          class="home-nav-item"
          :class="{ active: homeState.section === item.key }"
          type="button"
          @click="setHomeSection(item.key)"
        >
          <el-icon><component :is="item.icon" /></el-icon>
          <span>{{ item.label }}</span>
        </button>

        <button
          class="home-nav-item update-item"
          :class="{ 'has-update': hasUpdate }"
          type="button"
          :disabled="checking"
          @click="manualCheck"
        >
          <el-icon :class="{ spinning: checking }"><Refresh /></el-icon>
          <span>{{ checking ? '检查中…' : '检查更新' }}</span>
          <span v-if="hasUpdate" class="update-badge">{{ updateState.info?.version }}</span>
        </button>
      </nav>

      <div class="home-summary">
        <div class="summary-row">
          <span>机器总数</span>
          <strong>{{ connections.length }}</strong>
        </div>
        <div class="summary-row">
          <span>在线机器</span>
          <strong class="online">{{ onlineCount }}</strong>
        </div>
      </div>

      <div class="home-sidebar-footer">
        <el-select
          :model-value="themeState.current"
          size="small"
          class="theme-select"
          @update:model-value="applyTheme"
        >
          <el-option v-for="t in themes" :key="t.key" :label="t.name" :value="t.key" />
        </el-select>
        <span class="version">v{{ appInfo.version || '26.12.13' }} · 免费开源</span>
      </div>
    </aside>

    <section class="home-main">
      <ConnectionsView v-if="homeState.section === 'machines'" />
      <SettingsView v-else-if="homeState.section === 'settings'" />
      <div v-else-if="placeholder" class="home-placeholder">
        <div class="placeholder-icon">
          <el-icon><Monitor /></el-icon>
        </div>
        <h2>{{ placeholder.title }}</h2>
        <p>{{ placeholder.desc }}</p>
      </div>
    </section>
  </div>
</template>

<style scoped>
.home-view {
  flex: 1;
  min-height: 0;
  display: flex;
  background: var(--sshgo-bg);
}

.home-sidebar {
  width: 208px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  padding: 18px 12px;
  background: var(--sshgo-sidebar);
  border-right: 1px solid var(--sshgo-border);
}

.home-brand {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 2px 10px 22px;
}

.home-brand .logo {
  font-size: 26px;
  font-weight: 800;
  letter-spacing: 0.5px;
  line-height: 1;
}

.home-brand .ssh {
  color: var(--sshgo-text);
}

.home-brand .pad {
  background: linear-gradient(135deg, var(--sshgo-primary), var(--sshgo-accent));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.brand-sub {
  font-size: 11px;
  color: var(--sshgo-text-dim);
}

.home-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
}

.home-nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 40px;
  padding: 0 12px;
  border-radius: 8px;
  border: none;
  background: transparent;
  color: var(--sshgo-text-dim);
  font-size: 14px;
  cursor: pointer;
  text-align: left;
  width: 100%;
  transition: background 0.15s, color 0.15s;
}

.home-nav-item:hover {
  background: rgba(127, 127, 127, 0.1);
  color: var(--sshgo-text);
}

.home-nav-item.active {
  background: linear-gradient(135deg, rgba(79, 140, 255, 0.18), rgba(34, 211, 238, 0.12));
  color: var(--sshgo-text);
  box-shadow: inset 0 0 0 1px rgba(79, 140, 255, 0.35);
}

.home-nav-item .el-icon {
  font-size: 17px;
}

.update-item.has-update {
  color: var(--sshgo-text);
  background: rgba(63, 221, 143, 0.1);
  box-shadow: inset 0 0 0 1px rgba(63, 221, 143, 0.28);
}

.update-item:disabled {
  cursor: default;
  opacity: 0.7;
}

.update-badge {
  margin-left: auto;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 10px;
  line-height: 1.5;
  color: #0b0e14;
  background: #3fdd8f;
  font-weight: 600;
}

.spinning {
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.home-summary {
  margin: 10px 4px 12px;
  padding: 12px;
  border-radius: 10px;
  background: var(--sshgo-panel-soft);
  border: 1px solid var(--sshgo-border);
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.summary-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.summary-row strong {
  color: var(--sshgo-text);
  font-size: 14px;
}

.summary-row strong.online {
  color: #3fdd8f;
}

.home-sidebar-footer {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-top: 12px;
  border-top: 1px solid var(--sshgo-border);
}

.theme-select {
  width: 100%;
}

.version {
  font-size: 11px;
  color: var(--sshgo-text-dim);
}

.home-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.home-main > :deep(*) {
  flex: 1;
  min-height: 0;
}

.home-placeholder {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 40px;
  text-align: center;
  color: var(--sshgo-text-dim);
}

.home-placeholder .placeholder-icon {
  width: 64px;
  height: 64px;
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 30px;
  color: var(--sshgo-primary);
  background: rgba(79, 140, 255, 0.12);
  border: 1px solid rgba(79, 140, 255, 0.28);
}

.home-placeholder h2 {
  margin: 0;
  font-size: 18px;
  color: var(--sshgo-text);
}

.home-placeholder p {
  margin: 0;
  max-width: 420px;
  font-size: 13px;
  line-height: 1.8;
}
</style>
