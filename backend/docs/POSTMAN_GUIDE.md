# 📬 Panduan Testing Manual API Bengkel dengan Postman

> **Base URL**: `http://localhost:8080`
>
> **Cara Menjalankan Server**:
> ```bash
> go run cmd/api/main.go
> ```
> *(Jika `make` tidak tersedia di Windows, gunakan perintah `go run` langsung)*

---

## 🔧 Setup Postman

1. **Buat Collection baru**: `Bengkel API`
2. **Set variable collection**:
   - `base_url` = `http://localhost:8080`
   - `dealer_id` = _(diisi setelah create dealer)_
   - `mechanic_id` = _(diisi setelah create mechanic)_
   - `vehicle_id` = _(diisi setelah create vehicle)_
   - `service_record_id` = _(diisi setelah create service record)_
3. **Set header default** (di tab Headers collection):
   - `Content-Type`: `application/json`

---

## 0️⃣ Health Check

```
GET {{base_url}}/health
```

**Expected Response** `200`:
```json
{
  "status": "ok",
  "service": "bengkel-api"
}
```

---

## 1️⃣ Dealers (Cabang/Dealer)

### Create Dealer
```
POST {{base_url}}/api/v1/dealers
```
**Body (JSON)**:
```json
{
  "name": "Bengkel Jaya Motor",
  "address": "Jl. Raya Bogor No. 123, Jakarta Timur",
  "phone": "021-8765432",
  "email": "jayamotor@bengkel.com"
}
```
✅ **Expected**: `201 Created` — Simpan `id` dari response ke variable `dealer_id`

### List Dealers
```
GET {{base_url}}/api/v1/dealers?page=1&per_page=10&search=jaya
```
✅ **Expected**: `200 OK` — Array of dealers + pagination meta

### Get Dealer by ID
```
GET {{base_url}}/api/v1/dealers/{{dealer_id}}
```
✅ **Expected**: `200 OK` — Detail dealer

### Update Dealer
```
PUT {{base_url}}/api/v1/dealers/{{dealer_id}}
```
**Body (JSON)**:
```json
{
  "name": "Bengkel Jaya Motor (Update)",
  "address": "Jl. Raya Bogor No. 456, Jakarta Timur",
  "phone": "021-1234567",
  "email": "jayamotor.updated@bengkel.com",
  "is_active": true
}
```
✅ **Expected**: `200 OK`

### Delete Dealer (Soft Delete)
```
DELETE {{base_url}}/api/v1/dealers/{{dealer_id}}
```
✅ **Expected**: `200 OK`

### ❌ Test Validasi: Create Dealer tanpa nama
```
POST {{base_url}}/api/v1/dealers
```
```json
{
  "address": "Jl. Tanpa Nama"
}
```
❌ **Expected**: `422 Unprocessable Entity` — Validation error (name required)

---

## 2️⃣ Mechanics (Mekanik)

### Create Mechanic
```
POST {{base_url}}/api/v1/mechanics
```
**Body (JSON)**:
```json
{
  "dealer_id": "{{dealer_id}}",
  "name": "Budi Setiawan",
  "phone": "0812-3456-7890",
  "specialization": "Engine Specialist"
}
```
✅ **Expected**: `201 Created` — Simpan `id` ke variable `mechanic_id`

### List Mechanics
```
GET {{base_url}}/api/v1/mechanics?page=1&per_page=10
```

### Get Mechanic by ID
```
GET {{base_url}}/api/v1/mechanics/{{mechanic_id}}
```

### Update Mechanic
```
PUT {{base_url}}/api/v1/mechanics/{{mechanic_id}}
```
```json
{
  "dealer_id": "{{dealer_id}}",
  "name": "Budi Setiawan (Senior)",
  "phone": "0812-3456-7890",
  "specialization": "Full Engine & Transmission",
  "is_active": true
}
```

### Delete Mechanic
```
DELETE {{base_url}}/api/v1/mechanics/{{mechanic_id}}
```

---

## 3️⃣ Vehicles (Kendaraan)

### Create Vehicle
```
POST {{base_url}}/api/v1/vehicles
```
**Body (JSON)**:
```json
{
  "dealer_id": "{{dealer_id}}",
  "plate_number": "B 1234 XYZ",
  "brand": "Toyota",
  "model": "Avanza",
  "year": 2023,
  "color": "Silver Metallic",
  "vin": "JTDKXYZ123456789"
}
```
✅ **Expected**: `201 Created` — Simpan `id` ke variable `vehicle_id`

> **Catatan**: `health_status` otomatis diset `"healthy"`, `last_odometer` default `0`

### List Vehicles
```
GET {{base_url}}/api/v1/vehicles?page=1&per_page=10&search=toyota
```

### Get Vehicle by ID
```
GET {{base_url}}/api/v1/vehicles/{{vehicle_id}}
```
✅ Perhatikan field `health_status` dan `last_odometer`

### Update Vehicle
```
PUT {{base_url}}/api/v1/vehicles/{{vehicle_id}}
```
```json
{
  "dealer_id": "{{dealer_id}}",
  "plate_number": "B 1234 XYZ",
  "brand": "Toyota",
  "model": "Avanza Veloz",
  "year": 2023,
  "color": "Putih Mutiara",
  "vin": "JTDKXYZ123456789"
}
```

### Delete Vehicle
```
DELETE {{base_url}}/api/v1/vehicles/{{vehicle_id}}
```

### ❌ Test Validasi: Duplikat Plate Number
```
POST {{base_url}}/api/v1/vehicles
```
```json
{
  "dealer_id": "{{dealer_id}}",
  "plate_number": "B 1234 XYZ",
  "brand": "Honda",
  "model": "Jazz",
  "year": 2024
}
```
❌ **Expected**: `409 Conflict` atau `500` — Plate number sudah ada

---

## 4️⃣ Service Records (Riwayat Servis)

### Create Service Record
```
POST {{base_url}}/api/v1/service-records
```
**Body (JSON)**:
```json
{
  "vehicle_id": "{{vehicle_id}}",
  "mechanic_id": "{{mechanic_id}}",
  "dealer_id": "{{dealer_id}}",
  "odometer": 10000,
  "service_type": "routine",
  "description": "Servis berkala 10.000 km - ganti oli, filter udara",
  "parts_used": [
    {"name": "Oli Mesin 5W-30", "qty": 4, "price": 85000},
    {"name": "Filter Udara", "qty": 1, "price": 120000}
  ],
  "cost": 650000,
  "service_date": "2026-02-11",
  "notes": "Kondisi mesin baik"
}
```
✅ **Expected**: `201 Created` — Simpan `id` ke variable `service_record_id`

> **Service Type options**: `routine`, `repair`, `inspection`, `emergency`, `overhaul`

### ⚠️ Test Odometer Rollback (BUSINESS RULE)
```
POST {{base_url}}/api/v1/service-records
```
```json
{
  "vehicle_id": "{{vehicle_id}}",
  "mechanic_id": "{{mechanic_id}}",
  "dealer_id": "{{dealer_id}}",
  "odometer": 5000,
  "service_type": "routine",
  "description": "Test odometer mundur",
  "cost": 100000,
  "service_date": "2026-02-12"
}
```
❌ **Expected**: `422 Unprocessable Entity`
```json
{
  "success": false,
  "error": {
    "code": "BUSINESS_RULE_VIOLATION",
    "message": "odometer reading cannot be less than previous reading: new=5000, previous=10000"
  }
}
```

### Create Second Service Record (Valid)
```
POST {{base_url}}/api/v1/service-records
```
```json
{
  "vehicle_id": "{{vehicle_id}}",
  "mechanic_id": "{{mechanic_id}}",
  "dealer_id": "{{dealer_id}}",
  "odometer": 20000,
  "service_type": "repair",
  "description": "Ganti kampas rem depan",
  "parts_used": [
    {"name": "Kampas Rem Depan", "qty": 1, "price": 350000}
  ],
  "cost": 500000,
  "service_date": "2026-02-15",
  "notes": "Rem berdecit saat pengereman"
}
```
✅ **Expected**: `201 Created`

### List All Service Records
```
GET {{base_url}}/api/v1/service-records?page=1&per_page=10
```

### List Service Records by Vehicle
```
GET {{base_url}}/api/v1/vehicles/{{vehicle_id}}/service-records?page=1&per_page=10
```
✅ Menampilkan semua servis untuk kendaraan tertentu

### Get Service Record by ID
```
GET {{base_url}}/api/v1/service-records/{{service_record_id}}
```

### Update Service Record
```
PUT {{base_url}}/api/v1/service-records/{{service_record_id}}
```
```json
{
  "mechanic_id": "{{mechanic_id}}",
  "odometer": 10000,
  "service_type": "routine",
  "description": "Servis berkala 10.000 km - UPDATED",
  "cost": 700000,
  "status": "completed",
  "service_date": "2026-02-11",
  "notes": "Servis selesai"
}
```
✅ **Expected**: `200 OK` — Status berubah ke `completed`, `completed_at` otomatis terisi

### Delete Service Record
```
DELETE {{base_url}}/api/v1/service-records/{{service_record_id}}
```

---

## 5️⃣ Dashboard Stats

### Get Dashboard Statistics
```
GET {{base_url}}/api/v1/dashboard/stats
```
✅ **Expected**: `200 OK`
```json
{
  "success": true,
  "data": {
    "total_vehicles": 1,
    "total_mechanics": 1,
    "total_service_records": 2,
    "total_dealers": 1,
    "vehicles_by_status": { "healthy": 1 },
    "records_by_status": { "pending": 1, "completed": 1 },
    "monthly_services": [...],
    "top_mechanics": [...],
    "monthly_revenue": [...],
    "recent_records": [...]
  }
}
```

---

## 📋 Urutan Testing yang Disarankan

| Step | Action | Tujuan |
|------|--------|--------|
| 1 | `GET /health` | Pastikan server hidup |
| 2 | `POST /dealers` | Buat dealer, simpan ID |
| 3 | `POST /mechanics` | Buat mekanik (pakai dealer_id) |
| 4 | `POST /vehicles` | Buat kendaraan (pakai dealer_id) |
| 5 | `POST /service-records` (10.000 km) | Buat servis pertama |
| 6 | `GET /vehicles/{{vehicle_id}}` | Cek `last_odometer` = 10000 |
| 7 | `POST /service-records` (5.000 km) | ❌ Test odometer rollback |
| 8 | `POST /service-records` (20.000 km) | ✅ Servis kedua valid |
| 9 | `PUT /service-records/{{id}}` status=completed | Update status |
| 10 | `GET /dashboard/stats` | Cek statistik keseluruhan |
| 11 | `GET /vehicles/{{vehicle_id}}/service-records` | Cek riwayat servis |

---

## 🔍 Query Parameters (Pagination & Search)

Semua endpoint `GET` list mendukung:

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `page` | int | 1 | Halaman ke-n |
| `per_page` | int | 10 | Jumlah data per halaman (max 100) |
| `search` | string | - | Cari berdasarkan nama/plat/brand |

**Contoh**: `GET /api/v1/vehicles?page=1&per_page=5&search=toyota`

---

## ⚠️ Error Response Format

Semua error mengikuti format yang konsisten:
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "field validation failed",
    "detail": "Name is required"
  }
}
```

| Error Code | HTTP Status | Kapan Muncul |
|-----------|-------------|-------------|
| `VALIDATION_ERROR` | 422 | Input tidak valid |
| `NOT_FOUND` | 404 | Resource tidak ditemukan |
| `BUSINESS_RULE_VIOLATION` | 422 | Odometer rollback, dll |
| `CONFLICT` | 409 | Duplikat data |
| `DATABASE_ERROR` | 500 | Kesalahan database |
| `RATE_LIMIT_EXCEEDED` | 429 | Terlalu banyak request |
