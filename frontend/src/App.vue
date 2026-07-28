<script setup>
import { onLaunch, onShow } from '@dcloudio/uni-app'
import { useAuthStore } from '@/store/auth'
import { useThemeStore } from '@/store/theme'

onLaunch(() => {
  console.log('VibeLock App launched')

  // 初始化主题（解析 system 模式 + 应用 CSS 变量）
  const themeStore = useThemeStore()
  themeStore.init()

  // 启动时若有 token，自动恢复登录态（拉取用户信息验证 JWT 有效性）
  const authStore = useAuthStore()
  if (authStore.token) {
    authStore.fetchMe().then(user => {
      if (user) {
        console.log('登录态已恢复:', user.nickname || user.email)
      }
    })
  }
})

// 每次页面显示时重新应用主题（uni-page-body 重建后 data-theme 属性会丢失）
onShow(() => {
  const themeStore = useThemeStore()
  themeStore.applyToDocument()
})
</script>

<style>
/* ============ 主题系统：高级黑（默认） + 高级白 ============ */
/* 默认变量（page 未设置 data-theme 时的兜底，等于高级黑） */
page {
  --bg-0: #000000;
  --bg-1: #0a0a0a;
  --bg-2: #141414;
  --text-0: #f5f5f5;
  --text-1: #b3b3b3;
  --text-2: #666666;
  --accent: #00ff88;
  --accent-dim: #00cc6e;
  --accent-soft: rgba(0, 255, 136, 0.08);
  --danger: #ff3366;
  --border: rgba(255, 255, 255, 0.08);
  --border-strong: rgba(255, 255, 255, 0.16);
  --overlay: rgba(0, 0, 0, 0.7);
  --glass: rgba(10, 10, 10, 0.85);
  --input-bg: rgba(20, 20, 20, 0.7);
}

/* 高级黑：显式 data-theme="dark" 覆盖 */
page[data-theme="dark"],
uni-page-body[data-theme="dark"],
[data-theme="dark"] {
  --bg-0: #000000;
  --bg-1: #0a0a0a;
  --bg-2: #141414;
  --text-0: #f5f5f5;
  --text-1: #b3b3b3;
  --text-2: #666666;
  --accent: #00ff88;
  --accent-dim: #00cc6e;
  --accent-soft: rgba(0, 255, 136, 0.08);
  --danger: #ff3366;
  --border: rgba(255, 255, 255, 0.08);
  --border-strong: rgba(255, 255, 255, 0.16);
  --overlay: rgba(0, 0, 0, 0.7);
  --glass: rgba(10, 10, 10, 0.85);
  --input-bg: rgba(20, 20, 20, 0.7);
}

/* 高级白：data-theme="light" 覆盖 */
page[data-theme="light"],
uni-page-body[data-theme="light"],
[data-theme="light"] {
  --bg-0: #ffffff;
  --bg-1: #f7f7f8;
  --bg-2: #ededee;
  --text-0: #1a1a1a;
  --text-1: #555555;
  --text-2: #999999;
  --accent: #00b364;
  --accent-dim: #009955;
  --accent-soft: rgba(0, 179, 100, 0.10);
  --danger: #e0294a;
  --border: rgba(0, 0, 0, 0.12);
  --border-strong: rgba(0, 0, 0, 0.20);
  --overlay: rgba(255, 255, 255, 0.7);
  --glass: rgba(255, 255, 255, 0.85);
  --input-bg: rgba(237, 237, 238, 0.7);
}

page,
uni-page-body {
  background-color: var(--bg-0);
  color: var(--text-0);
  font-family: 'PingFang SC', 'Helvetica Neue', 'Microsoft YaHei', sans-serif;
  font-size: 28rpx;
  transition: background-color 0.3s, color 0.3s;
}

/* body 也跟随主题 */
body {
  background-color: var(--bg-0);
}

/* ============ 放大底部 tabBar 字体 ============ */
/* uni-app H5 端 tabBar 标签有内联 style font-size: 10px，需 !important 覆盖 */
.uni-tabbar .uni-tabbar__label,
.uni-tabbar__label {
  font-size: 13px !important;
  line-height: 1.5 !important;
  font-weight: 500 !important;
  letter-spacing: 0.5px !important;
}

.uni-tabbar .uni-tabbar__bd {
  height: 56px !important;
}

/* 选中态文字加粗发光 */
.uni-tabbar .uni-tabbar__item.uni-tabbar__item--active .uni-tabbar__label {
  font-weight: 700 !important;
}

/* tabBar 背景跟随主题 */
.uni-tabbar {
  background-color: var(--bg-1) !important;
}
</style>
