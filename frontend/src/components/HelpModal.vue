<script setup>
import { onMounted } from 'vue'
defineEmits(['close'])
const KEYS = [
  ['↑ / ↓', '移动选中进程'], ['Enter', '打开 / 关闭详情面板'], ['Space', '标记进程(批量操作目标)'],
  ['K', '终止选中进程'], ['P', '暂停选中进程 (SIGSTOP)'], ['R', '恢复选中进程 (SIGCONT)'],
  ['N', '调整优先级 (renice)'], ['/', '聚焦搜索框'], ['1 / 2', '切换列表 / 树视图'],
  ['Esc', '关闭弹窗 / 清除搜索'], ['?', '显示本帮助'],
]
onMounted(() => { const m = document.getElementById('help-modal'); const f = m && m.querySelector('button,input'); if (f) f.focus() })
</script>

<template>
  <div class="overlay" id="help-modal" @click.self="$emit('close')">
    <div class="modal" role="dialog" aria-modal="true" aria-labelledby="help-title">
      <h3 id="help-title">键盘操作</h3>
      <div class="list-max">
        <div class="help-grid">
          <template v-for="[k, label] in KEYS" :key="k">
            <span class="key">{{ k }}</span><span>{{ label }}</span>
          </template>
        </div>
      </div>
      <div class="m-actions">
        <button class="btn" @click="$emit('close')">关闭</button>
      </div>
    </div>
  </div>
</template>
