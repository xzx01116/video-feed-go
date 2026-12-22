<script setup lang="ts">
import { ref } from 'vue'
import { register, type Account } from '../api/account'
import { ApiError } from '../api/client'

const username = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')
const created = ref<Account | null>(null)

async function onSubmit() {
  error.value = ''
  created.value = null
  loading.value = true
  try {
    created.value = await register({ username: username.value, password: password.value })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '网络异常，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="card">
    <h1>注册</h1>
    <p class="hint">用户名 3-32 位，密码 6-72 位</p>

    <form @submit.prevent="onSubmit">
      <label>
        <span>用户名</span>
        <input v-model="username" autocomplete="username" placeholder="例如 tom" />
      </label>
      <label>
        <span>密码</span>
        <input
          v-model="password"
          type="password"
          autocomplete="new-password"
          placeholder="至少 6 位"
        />
      </label>

      <button type="submit" :disabled="loading">
        {{ loading ? '提交中...' : '注册' }}
      </button>
    </form>

    <p v-if="error" class="error">{{ error }}</p>

    <div v-if="created" class="success">
      <div class="success-title">注册成功</div>
      <dl>
        <div><dt>ID</dt><dd>{{ created.id }}</dd></div>
        <div><dt>用户名</dt><dd>{{ created.username }}</dd></div>
        <div><dt>昵称</dt><dd>{{ created.nickname }}</dd></div>
      </dl>
      <p class="hint">返回体里没有 password_hash，说明 json:"-" 生效了</p>
    </div>
  </div>
</template>
