<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Link } from '@element-plus/icons-vue'
import {
  appInfo,
  checkUpdate,
  loadAppInfo,
  loadMonitorInterval,
  monitorState,
  openOfficialPage,
  setMonitorInterval,
} from '../store'
import { applyTheme, themeState, themes } from '../themes'

const checking = ref(false)
const refreshInterval = ref(3)

async function manualCheck() {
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

async function onIntervalChange(value: number) {
  try {
    await setMonitorInterval(value)
    ElMessage.success(value > 0 ? `监控刷新频率已设为 ${value} 秒` : '已关闭定时监控采集')
  } catch (e) {
    ElMessage.error('保存监控频率失败：' + (e as Error).message)
    refreshInterval.value = monitorState.interval
  }
}

onMounted(async () => {
  await loadAppInfo()
  await loadMonitorInterval()
  refreshInterval.value = monitorState.interval
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">设置</h2>
        <p class="page-subtitle">版本信息、更新检查与外观设置</p>
      </div>
    </div>

    <div class="settings-list">
      <section class="settings-card card">
        <div class="card-title">版本信息</div>
        <div class="row">
          <div>
            <div class="row-label">当前版本</div>
            <div class="row-desc">SSHPad v{{ appInfo.version || '26.12.13' }}</div>
          </div>
          <el-button type="primary" :icon="Refresh" :loading="checking" @click="manualCheck">
            手动检查更新
          </el-button>
        </div>
        <div class="row">
          <div>
            <div class="row-label">自动更新</div>
            <div class="row-desc">发现新版本后可自动下载安装包并覆盖升级，保留原安装路径与数据</div>
          </div>
          <el-button :icon="Link" @click="openOfficialPage">前往官网</el-button>
        </div>
      </section>

      <section class="settings-card card">
        <div class="card-title">桌面外观</div>
        <div class="theme-grid">
          <button
            v-for="t in themes"
            :key="t.key"
            type="button"
            class="theme-card"
            :class="{ active: themeState.current === t.key }"
            @click="applyTheme(t.key)"
          >
            <span class="theme-preview" :style="{ background: t.wallpaper }">
              <span class="swatch" :style="{ background: t.vars['--sshgo-panel'] }"></span>
              <span
                class="swatch primary"
                :style="{ background: t.vars['--sshgo-primary'] }"
              ></span>
            </span>
            <span class="theme-name">{{ t.name }}</span>
          </button>
        </div>
      </section>

      <section class="settings-card card">
        <div class="card-title">监控</div>
        <div class="row">
          <div>
            <div class="row-label">监控刷新频率</div>
            <div class="row-desc">后端按该频率定时采集服务器指标并通过事件推送前端，关闭后不再自动采集</div>
          </div>
          <el-select v-model="refreshInterval" style="width: 130px" @change="onIntervalChange">
            <el-option label="1 秒" :value="1" />
            <el-option label="3 秒" :value="3" />
            <el-option label="5 秒" :value="5" />
            <el-option label="10 秒" :value="10" />
            <el-option label="关闭" :value="0" />
          </el-select>
        </div>
      </section>

      <section class="settings-card card">
        <div class="card-title">关于 SSHPad</div>
        <div class="about-text">
          <p>
            SSHPad 是一款面向 Windows 桌面端的免费开源 SSH 管理与运维面板，本地直连目标服务器，
            不经过任何中转，连接数量不设上限，无需登录账号。
          </p>
          <p class="disclaimer">
            SSHPad 是独立开源项目，与极目 / GMSSH / 宝塔面板 / 1Panel 及其所属公司无任何关联，
            也未获得其授权或背书。
          </p>
          <p class="copyright">版本 v{{ appInfo.version || '26.12.13' }} · © 2026 SSHPad</p>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.settings-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 760px;
}

.settings-card {
  padding: 18px 20px;
}

.card-title {
  font-size: 15px;
  font-weight: 700;
  margin-bottom: 14px;
}

.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 0;
  border-top: 1px solid var(--sshgo-border);
}

.row:first-of-type {
  border-top: none;
}

.row-label {
  font-size: 14px;
  margin-bottom: 2px;
}

.row-desc {
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.theme-toggle {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 18px;
}

.theme-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 12px;
}

.theme-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px;
  border-radius: 10px;
  border: 1px solid var(--sshgo-border);
  background: var(--sshgo-panel-soft);
  cursor: pointer;
  color: var(--sshgo-text);
}

.theme-card.active {
  border-color: var(--sshgo-primary);
  box-shadow: inset 0 0 0 1px var(--sshgo-primary);
}

.theme-preview {
  position: relative;
  display: block;
  height: 62px;
  border-radius: 7px;
  overflow: hidden;
  border: 1px solid rgba(127, 127, 127, 0.2);
}

.theme-preview .swatch {
  position: absolute;
  left: 10px;
  top: 12px;
  width: 46px;
  height: 28px;
  border-radius: 5px;
  border: 1px solid rgba(127, 127, 127, 0.28);
}

.theme-preview .swatch.primary {
  left: 24px;
  top: 26px;
  width: 30px;
  height: 18px;
}

.theme-name {
  font-size: 12px;
  text-align: center;
}

.about-text {
  font-size: 13px;
  line-height: 1.8;
  color: var(--sshgo-text-dim);
}

.about-text p {
  margin: 0 0 10px;
}

.about-text .disclaimer {
  color: #f5c451;
}

.about-text .copyright {
  margin-bottom: 0;
  color: var(--sshgo-text-dim);
  opacity: 0.8;
}
</style>
