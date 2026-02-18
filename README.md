# Login & Authentication System

ระบบ Authentication แบบ Full-Stack ประกอบด้วย REST API ที่พัฒนาด้วย Go และ Frontend ที่พัฒนาด้วย Vue 3

---

## Tech Stack

### Backend
| เทคโนโลยี | รายละเอียด |
|---|---|
| **Go** | 1.25+ |
| **Fiber v2** | Web Framework |
| **MongoDB** | Database |
| **JWT** | Authentication (golang-jwt/jwt v5) |
| **Swagger** | API Documentation |
| **godotenv** | Environment Variables |
| **bcrypt** | Password Hashing |

### Frontend
| เทคโนโลยี | รายละเอียด |
|---|---|
| **Vue 3** | UI Framework |
| **TypeScript** | Language |
| **Vite** | Build Tool |
| **Pinia** | State Management |
| **Vue Router** | Client-side Routing |
| **Axios** | HTTP Client |

---

## Project Structure

```
├── backend/
│   ├── cmd/server/          # Entry point
│   ├── internal/
│   │   ├── adapters/
│   │   │   ├── dto/         # Request / Response DTOs
│   │   │   ├── handlers/    # HTTP Handlers
│   │   │   ├── http/        # Router & Middleware setup
│   │   │   ├── middleware/  # JWT Middleware
│   │   │   └── repositories/ # MongoDB Repositories
│   │   ├── config/          # App configuration
│   │   ├── core/
│   │   │   ├── domain/      # Entities & Errors
│   │   │   ├── ports/       # Interfaces
│   │   │   └── services/    # Business Logic
│   │   └── infrastructure/
│   │       └── database/    # MongoDB connection
│   ├── docs/                # Swagger docs
│   └── pkg/validator/       # Custom validator
│
└── frontend/
    └── src/
        ├── router/          # Vue Router
        ├── services/        # Axios API service
        ├── stores/          # Pinia stores
        └── views/           # Pages (Login, Register, Home)
```

---

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `POST` | `/api/v1/auth/register` | ไม่ต้องใช้ | สมัครสมาชิก |
| `POST` | `/api/v1/auth/login` | ไม่ต้องใช้ | เข้าสู่ระบบ |
| `GET`  | `/api/v1/auth/me` | JWT Required | ดูข้อมูลผู้ใช้ปัจจุบัน |
| `GET`  | `/swagger/*` | ไม่ต้องใช้ | Swagger UI |

---

## Getting Started

### Prerequisites
- [Go](https://golang.org/dl/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [MongoDB](https://www.mongodb.com/) (local หรือ Atlas)

---

### Backend Setup

1. เข้าไปที่โฟลเดอร์ backend

```bash
cd backend
```

2. สร้างไฟล์ `.env`

```env
APP_PORT=3000
MONGO_URI=mongodb://localhost:27017
MONGO_DB=auth_db
JWT_SECRET=your-secret-key
JWT_EXPIRY_HOURS=24
```

3. ติดตั้ง dependencies และรัน

```bash
go mod tidy
go run cmd/server/main.go
```

Server จะรันที่ `http://localhost:3000`

Swagger UI: `http://localhost:3000/swagger/index.html`

---

### Frontend Setup

1. เข้าไปที่โฟลเดอร์ frontend

```bash
cd frontend
```

2. ติดตั้ง dependencies

```bash
npm install
```

3. รัน development server

```bash
npm run dev
```

Frontend จะรันที่ `http://localhost:5173`

---

## Architecture

โปรเจกต์นี้ใช้ **Hexagonal Architecture (Ports & Adapters)** ฝั่ง Backend

```
HTTP Request
     │
     ▼
 Handler (Adapter)
     │
     ▼
 Service (Core / Use Case)
     │
     ▼
 Repository (Port) ──► MongoDB (Infrastructure)
```

- **Domain** — Entity และ Business Error
- **Ports** — Interface ที่ Service และ Repository ต้องทำตาม
- **Adapters** — Handler, Repository Implementation, Middleware
- **Infrastructure** — การเชื่อมต่อ MongoDB

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `3000` | Port ของ Backend server |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `MONGO_DB` | `auth_db` | ชื่อ Database |
| `JWT_SECRET` | `change-me-in-production` | Secret key สำหรับ JWT |
| `JWT_EXPIRY_HOURS` | `24` | อายุของ JWT (ชั่วโมง) |

> **หมายเหตุ:** อย่าใช้ค่า default ของ `JWT_SECRET` ใน production
