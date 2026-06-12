/**
 * 自定义 Toast 提示（替代 Vant showToast，确保始终显示文字）
 */
export function showToast(msg, duration = 2000) {
  if (!msg) return
  const el = document.createElement('div')
  el.textContent = String(msg)
  el.style.cssText = 'position:fixed;bottom:100px;left:50%;transform:translateX(-50%);background:rgba(0,0,0,.78);color:#fff;padding:10px 22px;border-radius:8px;font-size:14px;z-index:9999;max-width:80%;text-align:center;white-space:nowrap;animation:toastIn .25s ease;'
  document.body.appendChild(el)
  if (!document.getElementById('toast-style')) {
    const s = document.createElement('style')
    s.id = 'toast-style'
    s.textContent = '@keyframes toastIn{from{opacity:0;transform:translateX(-50%) translateY(10px)}to{opacity:1;transform:translateX(-50%) translateY(0)}}'
    document.head.appendChild(s)
  }
  setTimeout(() => {
    el.style.transition = 'opacity .3s'
    el.style.opacity = '0'
    setTimeout(() => el.remove(), 300)
  }, duration)
}
