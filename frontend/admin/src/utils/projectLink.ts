// 发布说明和推荐位来自远端，只过滤项目本身的链接，不影响其他仓库或商家客服。
export function isUpstreamProjectLink(value: string): boolean {
  if (!value) return false
  try {
    const { hostname, pathname } = new URL(value, window.location.href)
    const host = hostname.replace(/^www\./, '')
    if (host === 'github.com' || host === 'raw.githubusercontent.com') {
      return /^\/(?:orgs\/)?dujiao-next(?:\/|$)/i.test(pathname)
    }
    if (host === 't.me' || host === 'telegram.me') {
      return /^\/(?:s\/)?(?:dujiaonext_official|dujiaoka)(?:\/|$)/i.test(pathname)
    }
    return host === 'dujiao-next.com' || host.endsWith('.dujiao-next.com')
  } catch {
    return false
  }
}
