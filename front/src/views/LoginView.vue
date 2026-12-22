<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { currentAccount } from '../session'
import { ApiError, setToken } from '../api/client'
import { login } from '../api/account'

const router = useRouter()
const route = useRoute()

const username = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')

async function onSubmit() {
  error.value = ''
  loading.value = true
  try {
    const data = await login(username.value, password.value)
    setToken(data.token)
    currentAccount.value = data.account
    router.replace(route.query.next === 'upload' ? '/upload' : '/')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '网络异常，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="card">
    <h1>登录</h1>
    <p class="hint">登录成功后 token 会存在浏览器里，后续请求自动带上</p>

    <form @submit.prevent="onSubmit">
      <label>
        <span>用户名</span>
        <input v-model="username" autocomplete="username" />
      </label>
      <label>
        <span>密码</span>
        <input v-model="password" type="password" autocomplete="current-password" />
      </label>

      <button type="submit" :disabled="loading">
        {{ loading ? '提交中...' : '登录' }}
      </button>
    </form>

    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>
