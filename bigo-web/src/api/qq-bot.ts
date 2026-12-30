import request from '@/utils/http'

export interface QQSettings {
  enabled: boolean
  appId: string
  secretConfigured: boolean
  ready: boolean
}
export interface QQBinding {
  enabled: boolean
  bound: boolean
  dailyPdf: boolean
  dailyDigest: boolean
  defaultBook: string
  today: { name: string; state: string; problem: string }[]
}
export interface WeixinBindingStatus {
  bound: boolean
  active: boolean
  defaultBook: string
  problem: string
  lastMessage: string
}
const qq = '/qq-bot/binding'
const wx = '/weixin-bot'
export const qqWebhook = () => new URL('/api/v1/qq-bot/webhook', window.location.origin).href
export const botSettings = () => request.get<QQSettings>({ url: '/qq-bot/settings' })
export function saveBotSettings(
  data: { enabled: boolean; appId: string; secret: string },
  test: boolean
) {
  const options = { data, timeout: 22000, showErrorMessage: false }
  return test
    ? request.post<QQSettings>({ url: '/qq-bot/settings/test', ...options })
    : request.put<QQSettings>({ url: '/qq-bot/settings', ...options })
}
export const qqStatus = () => request.get<QQBinding>({ url: qq, showErrorMessage: false })
export const qqNewCode = () =>
  request.post<{ code: string; expiresIn: number }>({ url: qq + '/code', showErrorMessage: false })
export const qqUnbind = () => request.del<boolean>({ url: qq, showErrorMessage: false })
export const qqTest = () =>
  request.post<boolean>({ url: qq + '/test', timeout: 25000, showErrorMessage: false })
export const qqPreferences = (dailyPdf: boolean, dailyDigest: boolean) =>
  request.put<boolean>({ url: qq, data: { dailyPdf, dailyDigest }, showErrorMessage: false })
export const wxStatus = () =>
  request.get<WeixinBindingStatus>({ url: wx + '/binding', showErrorMessage: false })
export const wxNewQR = () =>
  request.post<{ loginId: string; image: string }>({
    url: wx + '/qr',
    timeout: 52000,
    showErrorMessage: false
  })
export const wxPoll = (loginId: string, pin: string, signal: AbortSignal) =>
  request.post<{ status: string }>({
    url: wx + '/qr/status',
    data: { loginId, pin },
    signal,
    timeout: 55000,
    showErrorMessage: false
  })
export const wxUnbind = () =>
  request.del<boolean>({ url: wx + '/binding', showErrorMessage: false })
