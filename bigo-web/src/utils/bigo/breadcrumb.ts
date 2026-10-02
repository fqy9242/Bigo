import type { RouteRecordNormalized } from 'vue-router'

export interface ParentBreadcrumbSource {
  path: string
  meta: RouteRecordNormalized['meta']
}

/** Resolve an optional logical parent for flattened first-level routes. */
export function resolveParentBreadcrumb(
  parentPath: unknown,
  routes: readonly ParentBreadcrumbSource[]
): ParentBreadcrumbSource | undefined {
  const normalizedPath = String(parentPath || '').trim()
  if (!normalizedPath) return undefined

  return routes.find(
    (route) => route.path === normalizedPath && Boolean(String(route.meta?.title || '').trim())
  )
}
