import request from '@/utils/http'

export interface RecoveryCodeResponse {
  challengeId: string
  expiresIn: number
  message: string
}
export function fetchPasswordResetCode(account: string) {
  return request.post<RecoveryCodeResponse>({
    url: '/auth/password-reset/request',
    params: { account }
  })
}
export function fetchResetPassword(params: {
  challengeId: string
  code: string
  password: string
  confirmPassword: string
}) {
  return request.post<boolean>({ url: '/auth/password-reset/confirm', params })
}
export function fetchAccountSecurity() {
  return request.get<{ account: string; recoveryEmail: string }>({ url: '/auth/security' })
}
export function fetchRecoveryEmailCode(email: string, currentPassword: string) {
  return request.post<RecoveryCodeResponse>({
    url: '/auth/recovery-email/request',
    params: { email, currentPassword }
  })
}
export function fetchConfirmRecoveryEmail(challengeId: string, code: string) {
  return request.post<boolean>({
    url: '/auth/recovery-email/confirm',
    params: { challengeId, code }
  })
}
export function fetchChangePassword(params: {
  currentPassword: string
  password: string
  confirmPassword: string
}) {
  return request.post<boolean>({ url: '/auth/change-password', params })
}

/**
 * 登录
 */
export function fetchLogin(params: Api.Auth.LoginParams) {
  const account = params.account || params.userName || ''
  return request.post<Api.Auth.LoginResponse>({
    url: '/auth/login',
    params: {
      account,
      password: params.password,
      loginType: params.loginType || 'password'
    }
  })
}

/**
 * 注册
 */
export function fetchRegister(params: Api.Auth.RegisterParams) {
  return request.post<Api.Auth.LoginResponse>({
    url: '/auth/register',
    params
  })
}

/**
 * 获取当前登录用户信息（后端 RBAC）
 */
export async function fetchGetUserInfo() {
  const currentUser = await request.get<Api.Auth.LoginUser>({
    url: '/auth/me'
  })

  const roles = currentUser.roles?.length ? currentUser.roles : ['R_USER']
  const permissions = currentUser.permissions?.length ? currentUser.permissions : []

  return {
    buttons: permissions,
    roles,
    userId: currentUser.id,
    userName: currentUser.name,
    email: currentUser.account || '',
    avatar: currentUser.avatar
  } as Api.Auth.UserInfo
}
