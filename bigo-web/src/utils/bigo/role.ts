export const ROLE_USER = 'R_USER'
export const ROLE_ADMIN = 'R_ADMIN'
export const ROLE_SUPER = 'R_SUPER'

function normalizeAccount(account: string): string {
  return String(account || '').trim().toLowerCase()
}

function parseAccountList(value: string | undefined): Set<string> {
  if (!value) {
    return new Set<string>()
  }
  return new Set(
    value
      .split(',')
      .map((item) => normalizeAccount(item))
      .filter(Boolean)
  )
}

const adminAccounts = parseAccountList(import.meta.env.VITE_ADMIN_ACCOUNTS)
const superAccounts = parseAccountList(import.meta.env.VITE_SUPER_ACCOUNTS)

export function resolveRolesByAccount(account: string): string[] {
  const normalized = normalizeAccount(account)
  if (!normalized) {
    return [ROLE_USER]
  }

  if (superAccounts.has(normalized)) {
    return [ROLE_SUPER, ROLE_ADMIN]
  }

  if (adminAccounts.has(normalized)) {
    return [ROLE_ADMIN]
  }

  return [ROLE_USER]
}

export function hasAdminAccess(roles: string[]): boolean {
  return roles.includes(ROLE_ADMIN) || roles.includes(ROLE_SUPER)
}
