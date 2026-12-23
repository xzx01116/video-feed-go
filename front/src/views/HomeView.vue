<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { getFeed, type FeedCursor, type FeedVideo } from '../api/video'

const videos = ref<FeedVideo[]>([])
const cursor = ref<FeedCursor | null>(null)
const hasMore = ref(true)
const loading = ref(false)
const error = ref('')
const playbackErrors = ref(new Set<number>())
const sentinel = ref<HTMLElement | null>(null)
let observer: IntersectionObserver | undefined
let disposed = false

async function loadMore() {
  if (loading.value || !hasMore.value || disposed) return
  loading.value = true
  error.value = ''
  try {
    const page = await getFeed(cursor.value)
    if (disposed) return
    if (page.has_more && (!page.next_cursor || (
      page.next_cursor.id === cursor.value?.id &&
      page.next_cursor.created_at === cursor.value?.created_at
    ))) throw new Error('分页信息异常，请重试')
    const existing = new Set(videos.value.map(video => video.id))
    videos.value.push(...page.videos.filter(video => !existing.has(video.id)))
    cursor.value = page.next_cursor
    hasMore.value = page.has_more
  } catch (cause) {
    if (!disposed) error.value = cause instanceof Error ? cause.message : '获取视频失败，请重试'
  } finally {
    loading.value = false
  }
  await nextTick()
  // 内容尚未填满屏幕时，继续加载，直到出现可滚动的列表。
  if (!disposed && !error.value && hasMore.value && sentinel.value &&
      sentinel.value.getBoundingClientRect().top < window.innerHeight + 400) {
    void loadMore()
  }
}

function playVideo(event: Event) {
  const current = event.target as HTMLVideoElement
  document.querySelectorAll<HTMLVideoElement>('.feed video').forEach(video => {
    if (video !== current) video.pause()
  })
}

function pauseOffscreen() {
  document.querySelectorAll<HTMLVideoElement>('.feed video').forEach(video => {
    const rect = video.getBoundingClientRect()
    if (rect.bottom < 56 || rect.top > window.innerHeight) video.pause()
  })
}

function formatDate(value: string) {
  return new Date(value).toLocaleString('zh-CN', { hour12: false })
}

onMounted(() => {
  observer = new IntersectionObserver(entries => {
    if (entries.some(entry => entry.isIntersecting) && !error.value) void loadMore()
  }, { rootMargin: '400px' })
  if (sentinel.value) observer.observe(sentinel.value)
  window.addEventListener('scroll', pauseOffscreen, { passive: true })
  void loadMore()
})

onBeforeUnmount(() => {
  disposed = true
  observer?.disconnect()
  window.removeEventListener('scroll', pauseOffscreen)
  document.querySelectorAll<HTMLVideoElement>('.feed video').forEach(video => video.pause())
})
</script>

<template>
  <section class="feed" aria-label="最新视频">
    <header class="feed-header">
      <h1>最新视频</h1>
      <RouterLink class="publish" to="/upload">＋ 发布视频</RouterLink>
    </header>

    <div class="video-list" :aria-busy="loading">
      <article v-for="video in videos" :key="video.id" class="video-card">
        <video :src="video.play_url" :poster="video.cover_url || undefined"
          :aria-label="video.title" controls playsinline preload="none"
          @play="playVideo" @error="playbackErrors.add(video.id)"
          @loadeddata="playbackErrors.delete(video.id)" />
        <div class="video-info">
          <h2>{{ video.title }}</h2>
          <time :datetime="video.created_at">{{ formatDate(video.created_at) }}</time>
          <p v-if="playbackErrors.has(video.id)" class="error" role="alert">
            视频无法播放，请检查文件或浏览器支持的编码。
            <a :href="video.play_url" target="_blank" rel="noopener">打开视频文件</a>
          </p>
        </div>
      </article>
    </div>

    <footer ref="sentinel" class="feed-status" aria-live="polite">
      <p v-if="loading" role="status">正在加载视频…</p>
      <template v-else-if="error">
        <p class="error" role="alert">{{ error }}</p>
        <button @click="loadMore">重试加载</button>
      </template>
      <template v-else-if="!videos.length">
        <p>还没有视频，发布第一个作品吧。</p>
        <RouterLink to="/upload">去发布视频</RouterLink>
      </template>
      <button v-else-if="hasMore" @click="loadMore">加载更多</button>
      <p v-else>已经看完全部视频了</p>
    </footer>
  </section>
</template>

<style scoped>
.feed { width: 100%; max-width: 720px; align-self: flex-start; }
.feed-header { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-bottom: 24px; }
.feed-header h1 { margin: 0; }
.publish { padding: 9px 16px; border-radius: 8px; background: var(--accent); color: white; text-decoration: none; white-space: nowrap; }
.video-list { display: grid; gap: 28px; }
.video-card { overflow: hidden; border: 1px solid var(--border); border-radius: 14px; background: white; }
video { display: block; width: 100%; height: min(65vh, 520px); min-height: 220px; background: #111827; object-fit: contain; }
.video-info { padding: 18px 20px; }
h2 { margin: 0 0 6px; font-size: 16px; font-weight: 600; color: var(--text-h); overflow-wrap: anywhere; }
time { font-size: 12px; }
.feed-status { min-height: 100px; padding: 24px 0; text-align: center; }
.feed-status p { margin: 0 0 12px; }
a { color: var(--accent); }
button { padding: 10px 24px; }
@media (max-width: 600px) {
  .video-info { padding: 14px; }
  .video-list { gap: 20px; }
}
</style>
