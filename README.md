# Golang Bank (Hexagonal Architecture)

REST API ระบบธนาคารขนาดเล็ก เขียนด้วย Go เพื่อฝึกออกแบบโปรแกรมแบบ Hexagonal Architecture (Ports & Adapters)
ปัจจุบันรองรับการดูข้อมูลลูกค้า ดูบัญชี และเปิดบัญชีใหม่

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
    H --> SP([CustomerService<br/>AccountService])
    SP -.-> S[service]
    S --> RP([CustomerRepository<br/>AccountRepository])
    RP -.-> DB[MySQL adapter]
    RP -.-> Mock["Mock adapter<br/>(customer เท่านั้น)"]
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
├── service/              # business logic และ port CustomerService, AccountService
├── repository/           # port CustomerRepository, AccountRepository และ adapter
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

ไฟล์นี้สร้างตาราง `customers`, `accounts`, `transactions`, `users` และ `refresh_token_store` ปัจจุบัน API ใช้เฉพาะ `customers` และ `accounts`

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
| GET | `/customers/{customerID}` | ดูลูกค้าตามรหัส |
| GET | `/customers/{customerID}/accounts` | ดูบัญชีทั้งหมดของลูกค้า |
| POST | `/customers/{customerID}/accounts` | เปิดบัญชีใหม่ให้ลูกค้า |

`customerID` ต้องเป็นตัวเลขเท่านั้น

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

### ดูบัญชีของลูกค้า

```bash
curl http://localhost:8000/customers/2001/accounts
```

```json
[
  {
    "account_id": 95472,
    "opening_date": "2020-08-09T10:35:22Z",
    "account_type": "saving",
    "amount": 7000,
    "status": 1
  },
  {
    "account_id": 95473,
    "opening_date": "2020-08-09T10:38:22Z",
    "account_type": "saving",
    "amount": 5861.86,
    "status": 1
  }
]
```

ถ้าลูกค้าไม่มีบัญชี หรือไม่มีลูกค้ารหัสนี้ จะได้ `[]`

### เปิดบัญชีใหม่

ต้องส่ง header `content-type: application/json` และ body ดังนี้

| Field | ชนิด | เงื่อนไข |
| --- | --- | --- |
| `account_type` | string | `saving` หรือ `checking` |
| `amount` | number | อย่างน้อย 5,000 |

```bash
# macOS / Linux / Git Bash
curl -X POST http://localhost:8000/customers/2003/accounts \
  -H "content-type: application/json" \
  -d '{"account_type":"saving","amount":5000}'
```

```bat
:: Windows cmd
curl -X POST http://localhost:8000/customers/2003/accounts -H "content-type: application/json" -d "{\"account_type\":\"saving\",\"amount\":5000}"
```

ถ้าสำเร็จจะได้ status 201

```json
{
  "account_id": 95474,
  "opening_date": "2026-12-20 17:21:52",
  "account_type": "saving",
  "amount": 5000,
  "status": 1
}
```

### Error

Error ตอบกลับเป็นข้อความธรรมดา ไม่ใช่ JSON

| Status | ข้อความ | สาเหตุ |
| --- | --- | --- |
| 404 | `customer not found` | ไม่มีลูกค้ารหัสนี้ |
| 422 | `request body incorrect format` | `content-type` ไม่ใช่ `application/json` หรือ JSON ผิดรูปแบบ |
| 422 | `amount at least 5,000` | ยอดเงินเปิดบัญชีต่ำกว่า 5,000 |
| 422 | `account type should be saving or checking` | ประเภทบัญชีไม่ถูกต้อง |
| 500 | `unexpected error` | เกิดปัญหาภายใน เช่น ต่อ database ไม่ได้ หรือเปิดบัญชีให้ลูกค้าที่ไม่มีอยู่ (รายละเอียดอยู่ใน log) |

### ข้อจำกัดที่ทราบ

- เปิดบัญชีให้ลูกค้าที่ไม่มีอยู่จะได้ status 500 ไม่ใช่ 404
- `opening_date` มี 2 รูปแบบ ตอนเปิดบัญชีได้ `2026-12-20 17:21:52` ส่วนตอนดูบัญชีได้ `2026-12-20T17:21:52Z` ทั้งสองแบบเป็นเวลาไทย แม้แบบหลังจะลงท้ายด้วย `Z`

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

ใช้ได้เฉพาะส่วนของลูกค้า ส่วนบัญชียังต้องใช้ MySQL

ใน `main.go` แทนที่บรรทัดที่สร้าง `customerRepositoryDB` และ `customerService` ด้วย

```go
customerRepositoryMock := repository.NewCustomerRepositoryMock()
customerService := service.NewCustomerService(customerRepositoryMock)
```

mock มีลูกค้า 2 คน คือรหัส `1001` และ `1002` ถ้าค้นหารหัสอื่นจะได้ status 500 แทน 404 เพราะ mock ยังไม่ได้คืนค่า `sql.ErrNoRows`
