import { ApiError, getToken, type ApiResp } from './client'

export interface Video {
  id: number
  title: string
  play_url: string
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
