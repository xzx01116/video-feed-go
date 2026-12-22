<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { getToken } from '../api/client'
import { currentAccount } from '../session'
import UserAvatar from '../components/UserAvatar.vue'

const milestones = computed(() => [
  { name: '账号', detail: currentAccount.value ? '已登录' : '注册 / 登录' },
  { name: 'Feed', detail: '游标分页 + 缓存' },
  { name: '互动', detail: '点赞 / 评论 / 关注' },
  { name: '热榜', detail: '分钟级窗口' },
  { name: '通知', detail: 'SSE 实时推送' },
])

const token = ref(getToken())
const copied = ref(false)

const claims = computed(() => {
  const t = token.value
  if (!t) return null
  try {
    const b64 = t.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    const json = decodeURIComponent(
      atob(b64)
        .split('')
        .map((c) => '%' + c.charCodeAt(0).toString(16).padStart(2, '0'))
        .join(''),
    )
    return JSON.parse(json) as { aid: number; exp: number; iat: number }
  } catch {
    return null
  }
})

function fmt(ts?: number): string {
  return ts ? new Date(ts * 1000).toLocaleString() : '-'
}

async function copyToken() {
  await navigator.clipboard.writeText(token.value)
  copied.value = true
  setTimeout(() => (copied.value = false), 1500)
}
</script>

<template>
  <div class="card">
    <h1>video-feed</h1>
    <p class="hint">短视频 Feed 系统 · 前端控制台</p>

    <RouterLink class="cta" to="/upload">＋ 发布视频</RouterLink>
    <ul class="milestones">
      <li v-for="m in milestones" :key="m.name">
        <strong>{{ m.name }}</strong>
        <span>{{ m.detail }}</span>
      </li>
    </ul>

    <p v-if="currentAccount" class="signed">
      <UserAvatar :account="currentAccount" :size="32" />
      已登录：<strong>{{ currentAccount.nickname }}</strong>
    </p>
    <RouterLink v-else to="/register" class="cta">去注册一个账号</RouterLink>

    <div v-if="token" class="debug">
      <div class="debug-title">调试信息（JWT）</div>
      <dl>
        <div><dt>token</dt><dd>{{ token.slice(0, 24) }}…</dd></div>
        <div><dt>account id</dt><dd>{{ claims?.aid ?? '-' }}</dd></div>
        <div><dt>签发时间</dt><dd>{{ fmt(claims?.iat) }}</dd></div>
        <div><dt>过期时间</dt><dd>{{ fmt(claims?.exp) }}</dd></div>
      </dl>
      <button class="cta copy" @click="copyToken">{{ copied ? '已复制' : '复制完整 token' }}</button>
    </div>
  </div>
</template>

<style scoped>
.milestones {
  list-style: none;
  padding: 0;
  margin: 24px 0;
  display: grid;
  gap: 8px;
}

.milestones li {
  display: flex;
  justify-content: space-between;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 14px;
}

.milestones strong {
  color: var(--text-h);
  font-weight: 500;
}

.milestones span {
  color: var(--text);
}

.cta {
  display: inline-block;
  padding: 10px 18px;
  border-radius: 8px;
  background: var(--accent);
  color: #fff;
  text-decoration: none;
  font-size: 14px;
}

.signed {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: var(--text);
}

.signed strong {
  color: var(--text-h);
}

.debug {
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px dashed var(--border);
}

.debug-title {
  font-size: 13px;
  color: var(--text);
  margin-bottom: 8px;
}

.debug dl {
  margin: 0 0 12px;
  display: grid;
  gap: 6px;
}

.debug dl > div {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
}

.debug dt {
  color: var(--text);
}

.debug dd {
  margin: 0;
  color: var(--text-h);
  font-family: ui-monospace, Consolas, monospace;
}

.copy {
  border: none;
  cursor: pointer;
  font-family: inherit;
}
</style>
