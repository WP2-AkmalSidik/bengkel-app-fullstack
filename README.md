# 🛠️ Bengkel PMS (Workshop Management System)

A production-grade, full-stack Workshop Management System designed to streamline automotive service center operations. This repository contains both the **Go (Fiber)** backend and **Next.js** frontend.

## 🚀 Tech Stack

### 🔙 Backend (API)
- **Language:** Go 1.24
- **Framework:** [Fiber v2](https://gofiber.io/) (Fastest HTTP engine for Go)
- **Database:** PostgreSQL 16
- **Driver:** [pgx/v5](https://github.com/jackc/pgx) (High-performance PostgreSQL driver)
- **Migration:** [golang-migrate](https://github.com/golang-migrate/migrate)
- **Config:** [Viper](https://github.com/spf13/viper)
- **Logging:** [Zerolog](https://github.com/rs/zerolog)
- **Validation:** [go-playground/validator](https://github.com/go-playground/validator)
- **Architecture:** Clean Architecture (Handler -> Usecase -> Repository)

### 🎨 Frontend (Client)
- **Framework:** [Next.js 16.1](https://nextjs.org/) (App Router)
- **Language:** TypeScript
- **Styling:** [Tailwind CSS v4](https://tailwindcss.com/)
- **UI Component:** [Shadcn UI](https://ui.shadcn.com/) + [Radix UI](https://www.radix-ui.com/)
- **Icons:** [Lucide React](https://lucide.dev/)
- **State Management:** [TanStack Query v5](https://tanstack.com/query/latest)
- **Forms:** React Hook Form + Zod
- **Date Handling:** date-fns

---

## 🏗️ Architecture Overview

The project is structured as a **monorepo** with separated backend and frontend directories:

```
c:\belajar-fullstack\
├── backend/                # Go API Service
│   ├── cmd/api/            # Entry point
│   ├── configs/            # Configuration files
│   ├── internal/           # Core logic (Clean Arch)
│   │   ├── delivery/http/  # Handlers & Routes
│   │   ├── usecase/        # Business Logic
│   │   └── infrastructure/ # DB Connection & Repos
│   ├── migrations/         # SQL Migration files
│   └── docker-compose.yml  # Docker services (DB, etc.)
│
└── frontend/               # Next.js Client
    ├── src/
    │   ├── app/            # App Router Pages
    │   ├── components/     # Reusable UI & Features
    │   ├── features/       # Feature-based Modules
    │   ├── hooks/          # Custom Hooks
    │   ├── lib/            # Utilities (API Client)
    │   └── types/          # TypeScript Definitions
    └── public/             # Static Assets
```

---

## ✨ Features

- **Dashboard:** Real-time overview of shop performance.
- **Dealers:** Manage partner dealers and locations.
- **Mechanics:** Track mechanic profiles, specializations, and availability.
- **Vehicles:** Database of customer vehicles with history.
- **Service Records:** Comprehensive service logging linked to vehicles, mechanics, and dealers.
- **Modal-First UI:** Seamless CRUD operations without page reloads.

---

## ⚙️ Prerequisites

Ensure you have the following installed:

- **Go**: v1.22+
- **Node.js**: v20+ (LTS)
- **PostgreSQL**: v16 (or use Docker)
- **Make**: (Optional, for running Makefile commands)

---

## 🚀 Getting Started

### 1️⃣ Clone the Repository

```bash
git clone https://github.com/your-username/bengkel-app-fullstack.git
cd bengkel-app-fullstack
```

### 2️⃣ Backend Setup

Navigate to the backend directory:

```bash
cd backend
```

**Option A: Using Docker (Recommended for DB)**

Start PostgreSQL container:
```bash
docker-compose up -d
```
*This starts Postgres on port 5432 with user `postgres` and password `postgres` (configurable).*

**Option B: Manual DB Setup**

Ensure you have a local Postgres running. Create a database named `bengkel_db`.

**Configuration:**

1.  Copy config example (if applicable) or ensure `configs/config.yaml` exists.
2.  Edit `configs/config.yaml`:
    ```yaml
    database:
      host: "localhost"
      port: 5432
      user: "postgres"
      password: "yourpassword" # Default in docker: postgres
      name: "bengkel_db"
    ```

**Run Migrations:**

```bash
# Install golang-migrate CLI first or use the Makefile if configured
make migrate-up
```

**Run the Server:**

```bash
go mod tidy
go run cmd/api/main.go
```
*Server runs on `http://localhost:8080`*

### 3️⃣ Frontend Setup

Open a new terminal and navigate to the frontend directory:

```bash
cd ../frontend
```

**Install Dependencies:**

```bash
npm install
```

**Environment Variables:**

Create `.env.local` if needed, otherwise the app defaults to `http://localhost:8080/api/v1`.
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

**Run Development Server:**

```bash
npm run dev
```
*Frontend runs on `http://localhost:3000`*

---

## 🛠️ Commands (Backend)

The backend includes a `Makefile` for common tasks:

| Command | Description |
| :--- | :--- |
| `make run` | Run the API server |
| `make build` | Build the binary to `bin/` |
| `make migrate-up` | Run database migrations |
| `make migrate-down` | Rollback migrations |
| `make docker-up` | Start Docker containers |
| `make test` | Run tests |

---

## 🔍 Troubleshooting

**1. Database Connection Refused**
- Ensure Postgres is running (`docker ps`).
- Check `configs/config.yaml` matches your DB credentials.
- Verify port 5432 is not occupied.

**2. Frontend API Errors**
- Ensure the Backend is running on port 8080.
- Check browser console for CORS errors (Backend allows `localhost:3000` by default).

**3. "Table not found"**
- You likely forgot to run migrations. Run `make migrate-up` in the `backend` directory.

---

## ⚠️ Notes for Developers

- **Authentication:** Currently, the API endpoints are public. Auth implementation is planned for future release.
- **Validation:** Requests are strictly validated using `go-playground/validator`. Check API responses for specific validation errors.
- **CORS:** Configured in `configs/config.yaml`. Update `cors_origins` if deploying to a different domain.

---

## 📄 License

This project is licensed under the MIT License.
