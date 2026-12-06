<script setup>
import { ref, onMounted } from 'vue'
import { shortCmd } from '../format'

const props = defineProps({ proc: { type: Object, default: null } })
const emit = defineEmits(['confirm', 'cancel'])
const value = ref(String(props.proc ? props.proc.ni : 0))
const invalid = ref(false), err = ref('')
function onInput() { invalid.value = false; err.value = '' }
function confirm() {
  const v = Number(value.value)
  if (value.value.trim() === '' || !Number.isInteger(v) || v < -20 || v > 19) {
    invalid.value = true
    err.value = 'Nice 值必须是 -20 到 19 之间的整数'
    return
  }
  emit('confirm', v)
}
onMounted(() => { const m = document.getElementById('renice-modal'); const f = m && m.querySelector('button,input'); if (f) f.focus() })
</script>

<template>
  <div class="overlay" id="renice-modal" @click.self="$emit('cancel')">
    <div class="modal" role="dialog" aria-modal="true" aria-labelledby="renice-title">
      <h3 id="renice-title">调整优先级</h3>
      <p>目标: <code>{{ proc ? shortCmd(proc.cmd) + ' (PID ' + proc.pid + ')' : '' }}</code>,当前 Nice 值 {{ proc ? proc.ni : 0 }}。</p>
      <div class="field">
        <label for="renice-input">Nice 值 (-20 最高优先级, 19 最低)</label>
        <input id="renice-input" type="text" inputmode="numeric" v-model="value" :class="{ invalid }" aria-describedby="renice-err" @input="onInput">
        <div class="err-msg" id="renice-err" role="alert">{{ err }}</div>
      </div>
      <div class="m-actions">
        <button class="btn" @click="$emit('cancel')">取消</button>
        <button class="btn" @click="confirm">确认调整</button>
      </div>
    </div>
  </div>
</template>
