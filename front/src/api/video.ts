import { ApiError, getToken, http, type ApiResp } from './client'

export interface Video {
  id: number
  title: string
  play_url: string
}

export interface FeedVideo extends Video {
  created_at: string
  cover_url: string
}

export interface FeedCursor {
  created_at: string
  id: number
}

export interface FeedPage {
  videos: FeedVideo[]
  has_more: boolean
  next_cursor: FeedCursor | null
}

export function getFeed(cursor: FeedCursor | null) {
  const params = new URLSearchParams()
  if (cursor) {
    params.set('cursor_time', cursor.created_at)
    params.set('cursor_id', String(cursor.id))
  }
  return http.get<FeedPage>('/api/v1/feed?' + params.toString())
}

export function uploadVideo(title: string, file: File, progress: (n: number) => void) {
  return new Promise<Video>((resolve, reject) => {
    const body = new FormData()
    body.append('title', title)
    body.append('file', file)
    const xhr = new XMLHttpRequest()
    xhr.open('POST', '/api/v1/videos')
    xhr.responseType = 'json'
    xhr.setRequestHeader('Authorization', 'Bearer ' + getToken())
    xhr.upload.onprogress = e => {
      if (e.lengthComputable) progress(Math.floor(100 * e.loaded / e.total))
    }
    xhr.onerror = () => reject(new ApiError(0, '网络连接失败，请检查后端服务'))
    xhr.onload = () => {
      const res = xhr.response as ApiResp<Video> | null
      if (xhr.status === 200 && res?.code === 0 && res.data?.play_url) {
        resolve(res.data)
      } else {
        reject(new ApiError(xhr.status, res?.msg || '发布失败，请稍后重试'))
      }
    }
    xhr.send(body)
  })
}
