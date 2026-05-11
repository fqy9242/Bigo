/**
 * API 响应类型定义模块
 *
 * 提供统一的 API 响应结构类型定义
 */

/** 基础 API 响应结构 */
export interface BaseResponse<T = unknown> {
  /** 状态码 */
  code: number
  /** 消息（兼容 msg/message 两种字段） */
  msg?: string
  /** 消息（后端常用字段） */
  message?: string
  /** 数据 */
  data: T
}
