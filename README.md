# Bengkel PMS (Workshop Management System)

A comprehensive, full-stack Workshop Management System designed to streamline operations for automotive service centers. This application manages interactions between dealers, mechanics, vehicles, and service records, providing a robust platform for tracking maintenance history and resource allocation.

## 🚀 Tech Stack

### Frontend
- **Framework**: Next.js 14+ (App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS, Shadcn UI
- **State Management**: React Query (TanStack Query)
- **Forms**: React Hook Form + Zod

### Backend
- **Language**: Go (Golang)
- **Framework**: Fiber
- **Database**: PostgreSQL
- **ORM**: GORM

## ✨ Key Features

- **Dashboard**: Overview of key metrics and recent activities.
- **Dealer Management**: CRUD operations for partner dealers, tracking locations and contact details.
- **Mechanic Management**: Manage mechanic profiles, specializations, and availability status.
- **Vehicle Management**: database of customer vehicles, including brand, model, year, and odometer tracking.
- **Service Records**: Detailed logs of all services performed, including costs, descriptions, and linked mechanics/dealers.
- **Modal-Based UI**: Seamless user experience with animated modals for all create/edit actions, eliminating page reloads.

## 🛠️ Setup & Installation

### Prerequisites
- Node.js (v18+)
- Go (v1.21+)
- PostgreSQL

### Backend Setup
1. Navigate to the backend directory:
   ```bash
   cd backend
   ```
2. Install dependencies:
   ```bash
   go mod download
   ```
3. Set up environment variables (copy `.env.example` to `.env` if available).
4. Run the server:
   ```bash
   go run cmd/api/main.go
   ```
   The backend runs on `http://localhost:8080`.

### Frontend Setup
1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```
2. Install dependencies:
   ```bash
   npm install
   # or
   pnpm install
   ```
3. Run the development server:
   ```bash
   npm run dev
   ```
   The frontend runs on `http://localhost:3000`.

## 📚 API Documentation

The backend API is documented using Postman. See `backend/docs/POSTMAN_GUIDE.md` for details on importing the collection.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License.
