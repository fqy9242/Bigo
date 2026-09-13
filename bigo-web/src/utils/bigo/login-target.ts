export type LoginPortal = 'user' | 'admin'

export function resolveLoginTarget(portal: LoginPortal, redirect?: string): string {
  const defaultPath = portal === 'admin' ? '/admin/dashboard' : '/user-home'
  return portal === 'admin' ? defaultPath : redirect || defaultPath
}
