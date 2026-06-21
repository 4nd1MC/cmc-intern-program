# 🚀 Hướng Dẫn Khởi Chạy & Kiểm Thử - Homework Day 3

Thư mục này chứa toàn bộ mã nguồn của Bài tập Day 3 bao gồm Backend (Go API), Frontend (React + Vite Dashboard), Database Migrations và cấu hình Docker.

---

## 📂 Cấu trúc thư mục

*   `backend/`: Mã nguồn Go API Server, các thuật toán Quét (DNS, WHOIS, Subdomain, IP, Port, SSL, Tech) và Unit Tests.
*   `frontend/`: Mã nguồn giao diện dashboard React + Vite hiển thị thông số và điều khiển quét tài sản.
*   `docker-compose.yml`: Tệp tin cấu hình docker khởi chạy nhanh toàn bộ dịch vụ.
*   `SUBMISSION.md`: Báo cáo kết quả nộp bài.

---

## 🛠️ Hướng dẫn Khởi Chạy (Build & Run)

Bạn có thể lựa chọn chạy nhanh thông qua **Docker Compose** hoặc chạy **Locally** bằng terminal:

### Cách 1: Khởi chạy nhanh bằng Docker Compose (Khuyến nghị)

Tại thư mục `homeworks/Day3/`, chạy câu lệnh duy nhất sau để tự động tải cơ sở dữ liệu, biên dịch API Go và dựng giao diện React:

```bash
docker compose up --build -d
```

Sau khi chạy thành công:
*   **Frontend**: Truy cập tại `http://localhost:3000`
*   **Backend API**: Hoạt động tại `http://localhost:8080` (Cung cấp Health check tại `/health`)
*   **Postgres DB**: Hoạt động tại cổng `localhost:7432`

---

### Cách 2: Khởi chạy Locally (Bằng tay)

#### 1. Khởi chạy Database
Chạy một container PostgreSQL trên docker để lưu trữ dữ liệu bền vững:
```bash
docker run -d --name mini_asm_db -p 5432:5432 -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=mini_asm postgres:15-alpine
```

#### 2. Khởi chạy Backend Go
Mở Terminal mới và chạy:
```bash
cd backend
# Cài đặt thư viện và chạy server (Go sẽ tự động chạy migrations khi start)
go run cmd/server/main.go
```

#### 3. Khởi chạy Frontend React
Mở Terminal khác và chạy:
```bash
cd frontend
npm install
npm run dev
```

---

## 🧪 Hướng dẫn Kiểm Thử (Testing)

### 1. Chạy các bài Unit Tests tự động (Go tests)
Để kiểm tra tính đúng đắn của logic lưu trữ, các parser và thuật toán quét an toàn:
```bash
cd backend
go test -v ./...
```

### 2. Kiểm tra các chức năng quét qua lệnh Curl

#### 2.1. Thêm một địa chỉ tài sản IP mới (Localhost)
```bash
curl -s -X POST http://localhost:8080/assets \
  -H "Content-Type: application/json" \
  -d '{"name":"127.0.0.1","type":"ip"}'
```
*(Ghi lại giá trị `"id"` nhận về từ API để thực hiện quét ở bước sau).*

#### 2.2. Kiểm tra API Thống kê (Stats)
```bash
curl -s http://localhost:8080/assets/stats
```

#### 2.3. Chạy quét cổng chủ động (Port Scan)
```bash
# Thay <ASSET_ID> bằng id bạn vừa tạo ở trên
curl -s -X POST http://localhost:8080/assets/<ASSET_ID>/scan \
  -H "Content-Type: application/json" \
  -d '{"scan_type":"port"}'
```
*(Lấy ra giá trị `"id"` của Job quét vừa tạo để kiểm tra kết quả)*.

#### 2.4. Theo dõi và lấy kết quả quét cổng
```bash
# Thay <JOB_ID> bằng id của job vừa lấy ở trên
curl -s http://localhost:8080/scan-jobs/<JOB_ID>/results
```

---

## 💡 Lưu ý về tính năng quét cổng (Security Checks)
Để đảm bảo an toàn thông tin, hệ thống đã được tích hợp bộ kiểm duyệt chỉ cho phép quét các dải IP Loopback/Nội bộ. Khi thực hiện quét cổng hoặc SSL chủ động lên một tên miền công cộng, hệ thống sẽ từ chối quét nhằm tránh vi phạm pháp luật. Hãy luôn thử nghiệm quét trên địa chỉ `127.0.0.1`.
