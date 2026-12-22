<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { currentAccount } from '../session'
import { ApiError, clearToken } from '../api/client'
import { uploadVideo, type Video } from '../api/video'

const file = ref<File>()
const preview = ref('')
const title = ref('')
const count = computed(() => Array.from(title.value.trim()).length)
const busy = ref(false)
const percent = ref(0)
const error = ref('')
const published = ref<Video>()
const videoId = ref('')
const existing = ref('')
const playbackError = ref(false)
const source = computed(() => existing.value || published.value?.play_url || preview.value)

function reset() {
  if (preview.value) URL.revokeObjectURL(preview.value)
  preview.value = existing.value = error.value = title.value = videoId.value = ''
  published.value = file.value = undefined
  playbackError.value = false
}
onBeforeUnmount(reset)
onBeforeRouteLeave(() => !busy.value || window.confirm('视频还在发布，离开后将无法查看结果。确定离开？'))

function selectFile(f?: File) {
  if (!f || busy.value) return
  if (!/\.mp4$/i.test(f.name) || !f.size || f.size > 50 * 1024 * 1024) {
    error.value = '请选择非空的 MP4 文件，大小不超过 50 MiB'
    return
  }
  reset()
  file.value = f
  preview.value = URL.createObjectURL(f)
  title.value = f.name.slice(0, -4)
}

function playExisting() {
  const id = videoId.value.trim()
  if (!/^[1-9]\d*$/.test(id)) return
  playbackError.value = false
  existing.value = '/storage/videos/' + id + '.mp4'
}

async function submit() {
  if (!file.value || busy.value || !count.value || count.value > 128) return
  busy.value = true
  percent.value = 0
  error.value = ''
  try {
    published.value = await uploadVideo(title.value.trim(), file.value, n => percent.value = n)
    playbackError.value = false
    URL.revokeObjectURL(preview.value)
    preview.value = ''
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) {
      clearToken()
      currentAccount.value = null
    }
    error.value = e instanceof Error ? e.message : '发布失败'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="card studio">
    <h1>{{ published ? '发布成功' : '发布视频' }}</h1>
    <p class="hint">{{ published ? '视频 #' + published.id + ' · ' + published.title : 'MP4 格式 · 最大 50 MiB' }}</p>
    <video v-if="source" :key="source" :src="source" controls playsinline preload="metadata"
      @error="playbackError = true" @loadedmetadata="playbackError = false" />
    <p v-if="playbackError" class="error">无法播放，请检查视频地址和浏览器支持的编码。</p>
    <div v-if="published" class="actions">
      <a :href="published.play_url" target="_blank" rel="noopener">打开播放地址 ↗</a>
      <button @click="reset">继续发布</button>
    </div>
    <template v-else>
      <form v-if="currentAccount" @submit.prevent="submit">
        <label :class="file ? 'replace' : 'drop'" @dragover.prevent @drop.prevent="selectFile($event.dataTransfer?.files[0])">
          <input type="file" accept="video/mp4,.mp4" :disabled="busy"
            @change="selectFile(($event.target as HTMLInputElement).files?.[0]); ($event.target as HTMLInputElement).value = ''" />
          <template v-if="file">{{ file.name }} · {{ (file.size / 1048576).toFixed(2) }} MiB · 更换</template>
          <template v-else>
            <svg width="34" height="34" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 16V3m-5 5 5-5 5 5M4 14v5a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-5"/>
            </svg>
            点击选择或拖入视频
          </template>
        </label>
        <template v-if="file">
          <label><span>视频标题 <span class="count">{{ count }} / 128</span></span>
            <input v-model="title" :disabled="busy" placeholder="给视频起个名字" required />
          </label>
          <progress v-if="busy" max="100" :value="percent" aria-label="上传进度" />
          <button :disabled="busy || !count || count > 128">
            {{ busy ? (percent === 100 ? '服务器处理中…' : '上传中 ' + percent + '%') : '确认发布' }}
          </button>
        </template>
      </form>
      <RouterLink v-else to="/login?next=upload">登录后发布视频 →</RouterLink>
      <p v-if="error" role="alert" class="error">{{ error }}</p>
      <form v-if="!file" class="lookup" @submit.prevent="playExisting">
        <label>播放已上传的视频
          <input v-model="videoId" inputmode="numeric" pattern="[1-9][0-9]*" required placeholder="输入视频 ID" />
        </label>
        <button>播放</button>
      </form>
    </template>
  </section>
</template>

<style scoped>
.studio { max-width: 600px; overflow-wrap: anywhere; }
.drop, .replace { position: relative; cursor: pointer; color: var(--accent); }
.drop { justify-items: center; gap: 14px; padding: 46px 10px; background: #f6f6ff; border: 2px dashed #bcbefb; border-radius: 12px; font-size: 15px; }
.drop:hover, .drop:focus-within, .replace:focus-within { outline: 2px solid var(--accent); }
input[type=file] { position: absolute; inset: 0; height: 100%; opacity: 0; cursor: pointer; }
video { display: block; width: 100%; max-height: 48vh; background: #111827; border-radius: 10px; margin-bottom: 16px; }
.count { float: right; }
progress { width: 100%; accent-color: var(--accent); }
.lookup { grid-template-columns: 1fr auto; align-items: end; margin-top: 24px; border-top: 1px solid var(--border); padding-top: 18px; }
button { padding: 10px 20px; }
.actions { display: flex; justify-content: space-between; align-items: center; }
a { color: var(--accent); }
</style>
