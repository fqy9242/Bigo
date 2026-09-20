export type LoginPortal = 'user' | 'admin'

export interface LogoutNavigationOptions {
  redirect?: boolean
}

interface LoginRedirectLocation {
  name: 'Login'
  query: { redirect: string }
}

export function resolveLoginTarget(portal: LoginPortal, redirect?: string): string {
  const defaultPath = portal === 'admin' ? '/admin/dashboard' : '/user-home'
  return portal === 'admin' ? defaultPath : redirect || defaultPath
}

export function handleUnauthenticatedRoute(
  fullPath: string,
  logOut: (options: LogoutNavigationOptions) => void,
  navigate: (target: LoginRedirectLocation) => void
): false {
  logOut({ redirect: false })
  navigate({
    name: 'Login',
    query: { redirect: fullPath }
  })
  return false
}
