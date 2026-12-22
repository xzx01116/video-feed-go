<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { clearToken, getToken } from './api/client'
import { me } from './api/account'
import { currentAccount } from './session'
import UserAvatar from './components/UserAvatar.vue'

const router = useRouter()

onMounted(async () => {
  if (!getToken()) return
  try {
    currentAccount.value = await me()
  } catch {
    clearToken()
  }
})

function logout() {
  clearToken()
  currentAccount.value = null
  router.push('/login')
}
</script>

<template>
  <div class="app">
    <header class="nav">
      <RouterLink to="/" class="brand">video-feed</RouterLink>
      <nav class="links">
        <RouterLink to="/">首页</RouterLink>
        <RouterLink to="/upload">发布视频</RouterLink>
        <template v-if="currentAccount">
          <span class="who">
            <UserAvatar :account="currentAccount" :size="26" />
            {{ currentAccount.nickname }}
          </span>
          <a href="#" @click.prevent="logout">退出</a>
        </template>
        <template v-else>
          <RouterLink to="/register">注册</RouterLink>
          <RouterLink to="/login">登录</RouterLink>
        </template>
      </nav>
    </header>

    <main class="main">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  height: 56px;
  border-bottom: 1px solid var(--border);
  position: sticky;
  top: 0;
  background: var(--bg);
  z-index: 10;
}

.brand {
  font-weight: 600;
  color: var(--text-h);
  text-decoration: none;
  letter-spacing: -0.3px;
}

.links {
  display: flex;
  gap: 20px;
}

.links a {
  color: var(--text);
  text-decoration: none;
  font-size: 14px;
}

.links a:hover,
.links a.router-link-active {
  color: var(--accent);
}

.who {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: var(--text-h);
  font-weight: 500;
}

.main {
  flex: 1;
  display: flex;
  justify-content: center;
  padding: 40px 16px;
}
@media (max-width: 600px) {
  .nav { padding: 0 12px; }
  .links { gap: 12px; }
  .who { display: none; }
}
</style>
