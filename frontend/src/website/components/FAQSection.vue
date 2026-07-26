<template>
  <div class="faq-list reveal">
    <div
      v-for="(item, index) in faqs"
      :key="index"
      class="faq-item"
      :class="{ open: openIndex === index }"
    >
      <button class="faq-q" @click="toggleFAQ(index)">
        {{ item.q }}<span class="arrow">→</span>
      </button>
      <div
        :ref="el => { answerRefs[index] = el }"
        class="faq-a"
        :style="{ maxHeight: openIndex === index ? answerMaxHeights[index] + 'px' : '0px' }"
      >
        <div class="faq-a-inner">{{ item.a }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, nextTick } from 'vue'

const faqs = [
  {
    q: '加密强度够吗？',
    a: '初期定位"防君子不防黑客"：AES-256 + 混淆 + 硬件指纹让破解成本远超购买成本，够用即可，后续持续迭代增强。'
  },
  {
    q: '我的代码会上传到服务器吗？',
    a: '不会。混淆与加密全部在本地由 Skill 完成，平台只接收加密后的安装包。'
  },
  {
    q: '支持哪些 AI IDE？',
    a: '首发 AI Agent Skill，后续覆盖 Cursor、Claude Code、Copilot 等主流 AI IDE。'
  },
  {
    q: '什么是授权额度？',
    a: '1 个额度 = 1 位客户 1 年授权。你卖出 10 份软件就需要 10 个额度，可拆分组合使用。'
  },
  {
    q: '客户换电脑怎么办？',
    a: '支持设备迁移（默认每年 2 次），恶意传播可随时在后台封禁。'
  }
]

const openIndex = ref(null)
const answerRefs = reactive({})
const answerMaxHeights = reactive({})

function toggleFAQ(index) {
  if (openIndex.value === index) {
    openIndex.value = null
  } else {
    openIndex.value = index
    nextTick(() => {
      const el = answerRefs[index]
      if (el) {
        answerMaxHeights[index] = el.scrollHeight
      }
    })
  }
}
</script>