export function newPasswordError(password: string, confirmation: string): string {
  if (password !== confirmation) return '两次输入的新密码不一致'
  const bytes = new TextEncoder().encode(password).length
  if (bytes < 8 || bytes > 72 || password.trim() !== password)
    return '密码需为8至72字节，首尾请勿使用空格'
  return ''
}
export function validRecoveryCode(code: string): boolean {
  return /^\d{8}$/.test(code)
}
