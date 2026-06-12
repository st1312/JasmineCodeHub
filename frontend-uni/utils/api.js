import { useAuthStore } from '@/stores/auth'

const BASE_URL = '/api/v1'

/**
 * uni.request 封装
 */
function request(config) {
  return new Promise((resolve, reject) => {
    const header = { 'Content-Type': 'application/json' }
    try {
      const authStore = useAuthStore()
      if (authStore.token) {
        header['Authorization'] = `Bearer ${authStore.token}`
      }
    } catch (e) { /* Pinia 未初始化 */ }

    const fullUrl = BASE_URL + config.url

    uni.request({
      url: fullUrl,
      method: config.method || 'GET',
      data: config.data,
      header: { ...header, ...config.headers },
      dataType: config.dataType || 'json',
      responseType: config.responseType || 'text',
      success: (res) => {
        if (res.statusCode === 401) {
          try {
            const authStore = useAuthStore()
            authStore.logout()
          } catch (e) { /* ignore */ }
          uni.reLaunch({ url: '/pages/login/index' })
          reject(new Error('未授权'))
          return
        }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          // 对于 blob 下载，直接返回完整响应
          if (config.responseType === 'arraybuffer') {
            resolve(res.data)
          } else {
            resolve(res.data)
          }
        } else {
          reject({ response: { data: res.data, status: res.statusCode } })
        }
      },
      fail: (err) => {
        reject(err)
      }
    })
  })
}

/**
 * 文件上传
 */
function upload(url, filePath, formData = {}) {
  return new Promise((resolve, reject) => {
    const header = {}
    try {
      const authStore = useAuthStore()
      if (authStore.token) {
        header['Authorization'] = `Bearer ${authStore.token}`
      }
    } catch (e) { /* ignore */ }

    uni.uploadFile({
      url: BASE_URL + url,
      filePath,
      name: 'file',
      formData,
      header,
      success: (res) => {
        if (res.statusCode === 200) {
          try {
            resolve(JSON.parse(res.data))
          } catch (e) {
            resolve(res.data)
          }
        } else {
          reject({ response: { data: res.data, status: res.statusCode } })
        }
      },
      fail: reject
    })
  })
}

/**
 * 文件下载
 */
function download(url, filename = '') {
  return new Promise((resolve, reject) => {
    const header = {}
    try {
      const authStore = useAuthStore()
      if (authStore.token) {
        header['Authorization'] = `Bearer ${authStore.token}`
      }
    } catch (e) { /* ignore */ }

    uni.downloadFile({
      url: BASE_URL + url,
      header,
      success: (res) => {
        if (res.statusCode === 200) {
          // 保存文件
          if (filename) {
            uni.saveFile({
              tempFilePath: res.tempFilePath,
              success: (saveRes) => {
                resolve(saveRes.savedFilePath)
              },
              fail: () => resolve(res.tempFilePath)
            })
          } else {
            resolve(res.tempFilePath)
          }
        } else {
          reject({ response: { status: res.statusCode } })
        }
      },
      fail: reject
    })
  })
}

export default {
  get(url, config = {}) {
    return request({ ...config, url, method: 'GET' })
  },
  post(url, data, config = {}) {
    return request({ ...config, url, method: 'POST', data })
  },
  put(url, data, config = {}) {
    return request({ ...config, url, method: 'PUT', data })
  },
  delete(url, config = {}) {
    return request({ ...config, url, method: 'DELETE' })
  },
  upload,
  download
}
