<script setup>
import { onLaunch } from '@dcloudio/uni-app'

onLaunch(() => {
  console.log('VibeLock App launched')
})
</script>

<style>
/* 全局样式：暗色科技风，与 Web 端 frontend/src/styles/global.css 保持一致 */
page {
  --bg-0: #050810;
  --bg-1: #0a0f1c;
  --bg-2: #0d1424;
  --text-0: #e8edf5;
  --text-1: #a8b3c7;
  --text-2: #5a6378;
  --accent: #00ff88;
  --accent-dim: #00cc6e;
  --accent-soft: rgba(0, 255, 136, 0.08);
  --danger: #ff3366;
  --border: rgba(168, 179, 199, 0.12);

  background-color: var(--bg-0);
  color: var(--text-0);
  font-family: 'PingFang SC', 'Helvetica Neue', 'Microsoft YaHei', sans-serif;
  font-size: 28rpx;
}
</style>
