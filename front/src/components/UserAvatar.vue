<script setup lang="ts">
import { computed } from 'vue'
import type { Account } from '../api/account'

const props = withDefaults(defineProps<{ account: Account | null; size?: number }>(), {
  size: 28,
})

const palette = ['#5b8cff', '#22c55e', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4']

const name = computed(() => props.account?.nickname || props.account?.username || '')

const initial = computed(() => name.value.trim().charAt(0).toUpperCase() || '?')

// 同一个人永远得到同一种颜色：对昵称做简单哈希后取色
const bg = computed(() => {
  let h = 0
  for (let i = 0; i < name.value.length; i++) h = (h * 31 + name.value.charCodeAt(i)) >>> 0
  return palette[h % palette.length]
})
</script>

<template>
  <img
    v-if="account?.avatar_url"
    class="avatar"
    :src="account.avatar_url"
    :style="{ width: size + 'px', height: size + 'px' }"
    alt=""
  />
  <span
    v-else
    class="avatar fallback"
    :style="{
      width: size + 'px',
      height: size + 'px',
      background: bg,
      fontSize: Math.round(size * 0.42) + 'px',
    }"
  >{{ initial }}</span>
</template>

<style scoped>
.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  object-fit: cover;
  flex: none;
  user-select: none;
}

.fallback {
  color: #fff;
  font-weight: 600;
  line-height: 1;
}
</style>
