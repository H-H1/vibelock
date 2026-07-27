<template>
  <div class="calc-box reveal">
    <div>
      <div class="calc-n" v-text="n"></div>
      <div class="calc-n-label">个授权额度</div>
      <slider class="calc-slider" :min="1" :max="50" :value="n" :step="1" @change="onSliderChange" />
      <div class="calc-marks">
        <span>1</span>
        <span>5</span>
        <span>10</span>
        <span>20</span>
        <span>50</span>
      </div>
      <div class="calc-tier-tag" v-if="n <= 5">前 5 个额度免费（含在 ¥99 内）</div>
      <div class="calc-tier-tag" v-else>超出部分单价：¥20/年/额度</div>
    </div>
    <div class="calc-results">
      <div class="calc-row">
        <div class="k">首年费用<span class="sub">¥99 解锁商家身份 + 赠送 5 年额度</span></div>
        <div class="v green">¥99</div>
      </div>
      <div class="calc-row">
        <div class="k">额度费用<span class="sub" v-if="n <= 5">5 个及以下免费</span><span class="sub" v-else>超出 5 个的部分 × ¥20/年</span></div>
        <div class="v">¥{{ Math.max(0, (n - 5) * 20).toLocaleString() }}</div>
      </div>
      <div class="calc-row">
        <div class="k">你的软件年营收<span class="sub">按 ¥365/客户·年 估算</span></div>
        <div class="v">¥{{ (n * 365).toLocaleString() }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const n = ref(20)

function onSliderChange(e) {
  n.value = e.detail.value
}
</script>
