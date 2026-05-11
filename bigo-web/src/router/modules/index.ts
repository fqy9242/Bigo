import { AppRouteRecord } from '@/types/router'
import { bigoUserRoutes } from './bigo-user'
import { bigoAdminRoutes } from './bigo-admin'

/**
 * 导出 Bigo 模块化路由
 */
export const routeModules: AppRouteRecord[] = [...bigoUserRoutes, bigoAdminRoutes]
