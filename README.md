# Golang Bank (Hexagonal Architecture)

REST API ระบบธนาคารขนาดเล็ก เขียนด้วย Go เพื่อฝึกออกแบบโปรแกรมแบบ Hexagonal Architecture (Ports & Adapters)
ปัจจุบันรองรับการดูข้อมูลลูกค้า

## Tech stack

| ส่วน | เครื่องมือ |
| --- | --- |
| ภาษา | Go 1.27 |
| HTTP router | [gorilla/mux](https://github.com/gorilla/mux) |
| Database | MySQL 8.0, [sqlx](https://github.com/jmoiron/sqlx) |
| Config | [viper](https://github.com/spf13/viper) |
| Logging | [zap](https://github.com/uber-go/zap) |

## โครงสร้าง

```mermaid
flowchart LR
    Client -->|HTTP| H[handler]
    H --> SP([CustomerService])
    SP -.-> S[service]
    S --> RP([CustomerRepository])
    RP -.-> DB[MySQL adapter]
    RP -.-> Mock[Mock adapter]
    DB --> MySQL[(MySQL)]
```

กล่องมุมมนคือ port (interface) ส่วนเส้นประชี้ไปยังตัวที่ implement

แต่ละชั้นคุยกันผ่าน interface จึงเปลี่ยน adapter ได้โดยไม่ต้องแก้ business logic เช่น สลับจาก MySQL เป็น mock

```text
.
├── main.go               # โหลด config, ต่อ database, ประกอบ dependency และ route
├── config.yaml           # ค่า config
├── docker-compose.yml    # MySQL สำหรับ development
├── banking.sql           # ตารางและข้อมูลตัวอย่าง
├── handler/              # รับ HTTP request และส่ง response
├── service/              # business logic และ port CustomerService
├── repository/           # port CustomerRepository, MySQL adapter และ mock adapter
├── errs/                 # error ที่มี HTTP status code
└── logs/                 # ตัวห่อ zap logger
```

## เริ่มใช้งาน

ต้องมี Go 1.27.4 ขึ้นไป และ Docker พร้อม Docker Compose

### 1. Clone โปรเจกต์

```bash
git clone https://github.com/BrookSaranyapong/Golang-Bank-Hexagonal.git
cd Golang-Bank-Hexagonal
```

### 2. เปิด MySQL

```bash
docker compose up -d
```

### 3. Import ตารางและข้อมูลตัวอย่าง

รอให้ MySQL พร้อมสักครู่ แล้ว import ไฟล์ `banking.sql`

```bash
docker cp banking.sql mysql-db:/tmp/banking.sql
docker exec mysql-db mysql -uroot -e "source /tmp/banking.sql"
```

ไฟล์นี้สร้างตาราง `customers`, `accounts`, `transactions`, `users` และ `refresh_token_store` ปัจจุบัน API ใช้เฉพาะ `customers`

ถ้าต้องการเริ่มข้อมูลใหม่ ให้รัน `docker compose down -v` (ลบข้อมูลใน database ทั้งหมด) แล้วทำขั้นตอนที่ 2 และ 3 อีกครั้ง

### 4. รัน API

```bash
go run .
```

API จะเปิดที่ `http://localhost:8000`

## API

| Method | Path | คำอธิบาย |
| --- | --- | --- |
| GET | `/customers` | ดูลูกค้าทั้งหมด |
| GET | `/customers/{customerID}` | ดูลูกค้าตามรหัส (ตัวเลขเท่านั้น) |

### ดูลูกค้าทั้งหมด

```bash
curl http://localhost:8000/customers
```

```json
[
  { "customer_id": 2000, "name": "Steve", "status": 1 },
  { "customer_id": 2001, "name": "Arian", "status": 1 }
]
```

(ตัวอย่างแสดงแค่ 2 รายการแรกจาก 6 รายการ)

### ดูลูกค้าตามรหัส

```bash
curl http://localhost:8000/customers/2000
```

```json
{ "customer_id": 2000, "name": "Steve", "status": 1 }
```

### Error

Error ตอบกลับเป็นข้อความธรรมดา ไม่ใช่ JSON

| Status | ข้อความ | สาเหตุ |
| --- | --- | --- |
| 404 | `customer not found` | ไม่มีลูกค้ารหัสนี้ |
| 500 | `unexpected error` | เกิดปัญหาภายใน เช่น ต่อ database ไม่ได้ (รายละเอียดอยู่ใน log) |

## Config

ตั้งค่าใน `config.yaml` หรือใช้ environment variable ทับได้

| Key | Environment variable | ค่าเริ่มต้น |
| --- | --- | --- |
| `app.port` | `APP_PORT` | `8000` |
| `db.driver` | `DB_DRIVER` | `mysql` |
| `db.host` | `DB_HOST` | `127.0.0.1` |
| `db.port` | `DB_PORT` | `3306` |
| `db.username` | `DB_USERNAME` | `root` |
| `db.database` | `DB_DATABASE` | `banking` |

ตัวอย่างการเปลี่ยน port

```bash
# macOS / Linux / Git Bash
APP_PORT=9000 go run .
```

```powershell
# PowerShell
$env:APP_PORT = "9000"; go run .
```

> **หมายเหตุ:** MySQL ในโปรเจกต์นี้ใช้ `root` แบบไม่มีรหัสผ่าน และแอปยังไม่รองรับการตั้งรหัสผ่าน database จึงเหมาะกับการพัฒนาในเครื่องเท่านั้น

## ใช้ mock แทน MySQL

ใน `main.go` เปลี่ยน repository ที่ส่งให้ service

```go
customerService := service.NewCustomerService(customerRepositoryMock)
```

mock มีลูกค้า 2 คน คือรหัส `1001` และ `1002` ถ้าค้นหารหัสอื่นจะได้ status 500 แทน 404 เพราะ mock ยังไม่ได้คืนค่า `sql.ErrNoRows`
