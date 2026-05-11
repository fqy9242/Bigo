# Bigo Web Guide

## Overview

`bigo-web` now provides two web areas on top of the existing Spring Boot backend (`/api/v1`):

- User side (`/user/*`): home stats, bank list, practice, import, wrong-book, AI assistant
- Admin side (`/admin/*`): dashboard, bank management, question management

## Backend Requirements

Use the same backend as app:

- Base URL: `http://<host>:8080/api/v1`
- Required headers:
  - `Authorization: Bearer <token>`
  - `X-USER-ID: <userId>`

The web client injects these headers automatically after login.

## Role Rules (Frontend)

Because backend login currently does not return roles, web infers roles from account name:

- `root` / `super*` -> `R_SUPER`, `R_ADMIN`, `R_USER`
- `admin*` -> `R_ADMIN`, `R_USER`
- others -> `R_USER`

## Environment Variables

### Development (`.env.development`)

- `VITE_API_URL=/api/v1`
- `VITE_API_PROXY_URL=http://127.0.0.1:8080`

### Production (`.env.production`)

- `VITE_API_URL=/api/v1`

If frontend and backend are on different domains, set full URL in production env:

- `VITE_API_URL=http://<your-host>:8080/api/v1`

## Run

```bash
npm install --ignore-scripts
npm run dev
```

## Build

```bash
npm run build
```

## Main Route Entry

- Login: `/auth/login`
- User home: `/user/home`
- Admin dashboard: `/admin/dashboard`
