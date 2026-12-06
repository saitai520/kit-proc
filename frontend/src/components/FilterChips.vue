<script setup>
defineProps({
  filterState: { type: String, required: true },
  total: { type: Number, required: true },
  run: { type: Number, required: true },
  marked: { type: Number, required: true },
})
defineEmits(['change'])
const STATES = [
  ['all', '全部'], ['run', '运行中'], ['sleep', '睡眠'], ['wait', '不可中断'], ['stop', '已停止'], ['dead', '僵尸'],
]
</script>

<template>
  <div class="filters">
    <span class="flabel">状态:</span>
    <button v-for="[v, label] in STATES" :key="v" class="fchip" :aria-pressed="String(filterState === v)" @click="$emit('change', v)">{{ label }}</button>
    <span class="count" aria-live="polite">共 <b>{{ total }}</b> 进程, <b>{{ run }}</b> 运行中<template v-if="marked">, <b>{{ marked }}</b> 已标记</template></span>
  </div>
</template>
