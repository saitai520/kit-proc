<script setup>
import { computed } from 'vue'
import { fmtTime } from '../format'
const props = defineProps({ stats: { type: Object, required: true } })
const cls = v => v > 80 ? 'crit' : v > 50 ? 'hot' : ''
const swap = computed(() => props.stats.swap < 0 ? 0 : props.stats.swap)
</script>

<template>
  <div class="stats" aria-label="系统资源概览">
    <div class="stat"><span class="k">CPU</span><span class="v"><span class="meter"><i :class="cls(stats.cpu)" :style="{ width: Math.min(100, stats.cpu) + '%' }"></i></span><span>{{ stats.cpu.toFixed(1) }}%</span></span></div>
    <div class="stat"><span class="k">内存</span><span class="v"><span class="meter"><i :class="cls(stats.mem)" :style="{ width: Math.min(100, stats.mem) + '%' }"></i></span><span>{{ stats.mem.toFixed(1) }}%</span></span></div>
    <div class="stat"><span class="k">交换分区</span><span class="v"><span class="meter"><i :class="cls(swap)" :style="{ width: Math.min(100, swap) + '%' }"></i></span><span>{{ stats.swap < 0 ? '无' : swap.toFixed(1) + '%' }}</span></span></div>
    <div class="stat"><span class="k">负载均值</span><span class="v">{{ stats.load1.toFixed(2) }} {{ stats.load5.toFixed(2) }} {{ stats.load15.toFixed(2) }}</span></div>
    <div class="stat"><span class="k">运行时长</span><span class="v">{{ fmtTime(stats.uptimeSec) }}</span></div>
  </div>
</template>
