# Bigo App API 文档

本文档描述了 Bigo 移动端应用所需的核心 API 接口，当前前端已对接真实后端数据。

## 基础 URL
`https://api.bigo.app/v1`

## 1. 认证模块 (Auth)

### 1.1 登录
- **路径**: `/auth/login`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "account": "user@example.com", // 手机号或邮箱
    "password": "password123",
    "login_type": "password" // password, code, wechat, etc.
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "token": "jwt_token_string",
      "user": {
        "id": 1,
        "name": "BigoUser",
        "avatar": "url"
      }
    }
  }
  ```

### 1.2 注册
- **路径**: `/auth/register`
- **方法**: `POST`
- **请求体**: `{"account": "...", "password": "...", "code": "1234"}`

## 2. 用户模块 (User)

### 2.1 获取用户首页概览数据
- **路径**: `/user/home/stats`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "defeat_rate": 98.2,
      "questions_today": 128,
      "study_hours_today": 2.5,
      "recent_bank": {
        "id": 101,
        "name": "考研政治 · 强化篇",
        "progress": 25,
        "correct_count": 450,
        "total_count": 1800
      }
    }
  }
  ```

### 2.2 获取用户个人主页信息 (Profile)
- **路径**: `/user/profile`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "user_id": 1,
      "name": "李华",
      "avatar_url": "https://...",
      "level": 12,
      "study_days": 128,
      "points": 1240,
      "title": "学霸之路",
      "badges": [
        {"id": 1, "icon": "military_tech", "name": "连续周冠", "color": "#72FE88"},
        {"id": 2, "icon": "auto_awesome", "name": "解析达人", "color": "#FFDCBF"}
      ],
      "total_questions": 4892,
      "accuracy_rate": 84,
      "weekly_growth": 12
    }
  }
  ```

### 2.3 获取全局学习统计分析 (Stats)
- **路径**: `/user/stats/analysis`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "total_questions": 2482,
      "weekly_increase_percent": 12,
      "accuracy_rate": 84.5,
      "total_hours": 156,
      "focus_level": "Lv.24 资深学者",
      "radar_chart": [
        {"subject": "数据结构", "score": 85},
        {"subject": "计算机网络", "score": 70},
        {"subject": "数据库", "score": 90},
        {"subject": "算法基础", "score": 60}
      ],
      "analysis_tags": [
        {"tag": "✨ 算法优势明显", "type": "positive"},
        {"tag": "⚠️ 需加强系统底层练习", "type": "warning"}
      ],
      "ai_recommendation": {
        "title": "操作系统进阶：虚拟内存专题",
        "desc": "根据你的薄弱项，我们为你推荐了 15 道精选练习题",
        "action_url": "/banks/recommend/12"
      }
    }
  }
  ```

## 3. 题库模块 (Question Bank)

### 3.1 获取我的题库列表
- **路径**: `/banks`
- **方法**: `GET`
- **参数**: `?filter=all` (all, in_progress, favorites, review)
- **响应**:
  ```json
  {
    "code": 200,
    "data": [
      {
        "id": 101,
        "name": "2024 公务员行测全真模拟",
        "description": "涵盖言语理解、数量关系、判断推理等五大模块...",
        "cover_url": "...",
        "tags": ["热门推荐"],
        "progress": 68,
        "studied_count": 2450,
        "total_count": 3600,
        "updated_at": "2024-03-28T10:00:00Z"
      }
    ]
  }
  ```

### 3.2 创建题库
- **路径**: `/banks`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "name": "2024考研数学精选",
    "cover_url": "...",
    "description": "输入题库的学习目标或简介...",
    "tags": ["备考", "专业课"]
  }
  ```

## 4. AI 解析模块 (AI)

### 4.1 发送消息给 AI
- **路径**: `/ai/chat`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "message": "请解释一下马尔可夫链的应用",
    "image_url": "optional_image_url",
    "context_bank_id": 101 // 如果是从特定题库发起的提问
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "message_id": "msg_123",
      "content": "马尔可夫链是...",
      "insight": {
        "title": "核心考点解析",
        "content": "1. 状态转移矩阵..."
      },
      "suggested_questions": ["如果发生的是快重传呢？"]
    }
  }
  ```

### 4.2 获取历史对话记录
- **路径**: `/ai/chat/history`
- **方法**: `GET`
- **参数**: `?page=1&limit=20`
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "list": [
        {
          "role": "user",
          "content": "帮我解析一下这道题",
          "created_at": "2024-03-28T10:24:00Z"
        },
        {
          "role": "ai",
          "content": "好的！这道题考察的是...",
          "created_at": "2024-03-28T10:24:05Z"
        }
      ]
    }
  }
  ```


### 3.3 获取刷题概览
- **路径**: `/banks/{bankId}/practice`
- **方法**: `GET`
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "bank_id": 103,
      "bank_name": "计算机二级专项练习",
      "progress": 34,
      "studied_count": 12,
      "total_count": 35,
      "remaining_count": 23,
      "next_question": {
        "id": 2006,
        "title": "网络安全基础",
        "type": "判断题",
        "completed": false,
        "correct": null
      }
    }
  }
  ```

### 3.4 新增题目
- **路径**: `/banks/{bankId}/questions`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "title": "TCP 三次握手的目的是什么？",
    "type": "单选题"
  }
  ```

### 3.5 提交答题结果
- **路径**: `/banks/{bankId}/questions/{questionId}/submit`
- **方法**: `POST`
- **请求体**:
  ```json
  {
    "correct": true,
    "duration_seconds": 45
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "data": {
      "question_id": 2006,
      "completed": true,
      "correct": true,
      "bank_progress": 36,
      "bank_studied_count": 13,
      "bank_total_count": 35,
      "questions_today": 29,
      "defeat_rate": 82.8,
      "user_accuracy_rate": 85.1,
      "user_total_questions": 4930
    }
  }
  ```
