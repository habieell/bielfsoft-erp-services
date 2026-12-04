# Bielsoft ERP — Backend

**Bielsoft ERP Backend** adalah modular monolith backend berbasis **Go (Gin)** dan **PostgreSQL**, dilengkapi **Redis** (cache & refresh token revocation), **S3/MinIO** (object storage dokumen/lampiran), **RabbitMQ** (event-driven message broker), serta **Mailpit / SMTP & Telegram Bot** untuk push notification.

## Modul Utama
- `internal/auth` — JWT Auth + Refresh Token Rotation & Revocation
- `internal/company` — Multi-company, Office, Department, Position, Work Schedule
- `internal/user` & `internal/contract` — Data karyawan, kontrak, komponen kompensasi
- `internal/attendance` — Absensi GPS/foto, Izin, Cuti (row-locked), Perjalanan Dinas, Finance Cash Advance (row-locked), Realisasi, Settlement, Reimbursement
- `internal/assets` — Inventaris aset, barcode & maintenance
- `internal/activity_log` & `internal/summary` — Audit log & ringkasan dashboard

## Menjalankan Lokal

```bash
cd backend
go test ./...
go run ./cmd/migrate-local -database erp_dev
go run ./cmd/seed-local
go run .
```

Server berjalan di **`http://127.0.0.1:9001`** dengan prefix route **`/v1`**.
