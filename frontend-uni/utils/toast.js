/**
 * Toast 提示（uni-app 版本）
 */
export function showToast(msg, duration = 2000) {
  if (!msg) return
  uni.showToast({
    title: String(msg),
    icon: 'none',
    duration
  })
}

/**
 * 失败提示
 */
export function showError(msg) {
  showToast(msg || '操作失败')
}

/**
 * 成功提示
 */
export function showSuccess(msg) {
  uni.showToast({
    title: String(msg || '成功'),
    icon: 'success',
    duration: 1500
  })
}

/**
 * 确认弹窗
 */
export function showConfirm(title, message) {
  return new Promise((resolve, reject) => {
    uni.showModal({
      title: title || '提示',
      content: message || '确定执行此操作吗？',
      success: (res) => {
        if (res.confirm) resolve(true)
        else reject(new Error('取消'))
      },
      fail: reject
    })
  })
}
