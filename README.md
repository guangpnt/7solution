# 7solution

## Part 1
### Prerequisites
- Docker และ Docker Compose
- cURL หรือ Postman (สำหรับ test API)
- Go 1.21 ขึ้นไป (เมื่อ run locally)

### การตั้งค่า Environment

#### 1. Build Docker Image
```bash
docker build -f build/Dockerfile -t go-api .
```

#### 2. Start Application และ Database ด้วย Docker Compose
```bash
docker-compose up
```
จะ start MongoDB และ API พร้อมกัน:
- API: `http://localhost:8080`
- MongoDB: `localhost:27017`
- Mongo Express: `http://localhost:8081` (username: root, password: password)

**รัน background:**
```bash
docker-compose up -d
```

**หยุด services:**
```bash
docker-compose down
```

---

### API Endpoints

#### 1️⃣ User Registration
**Endpoint:** `POST /user/register`  
**Authentication:** ไม่ต้องการ JWT

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Response:** 
```json
{
  "message": "User registered successfully",
  "id": "507f1f77bcf86cd799439011",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Test with cURL:**
```bash
curl -X POST http://localhost:8080/user/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

---

#### 2️⃣ Operation Management

##### 📋 Get All Users
**Endpoint:** `GET /operation/list`  
**Authentication:** ✅ ต้องการ JWT Token

**Headers:**
```
Authorization: Bearer {token}
```

**Response:**
```json
[
  {
    "id": "507f1f77bcf86cd799439011",
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }
]
```

**Test with cURL:**
```bash
curl -X GET http://localhost:8080/operation/list \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

---

##### ➕ Create New User
**Endpoint:** `POST /operation/create`  
**Authentication:** ✅ ต้องการ JWT Token

**Request Body:**
```json
{
  "name": "Jane Smith",
  "email": "jane@example.com",
  "password": "securepass123"
}
```

**Response:**
```json
{
  "message": "User created successfully"
}
```

**Test with cURL:**
```bash
curl -X POST http://localhost:8080/operation/create \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Smith",
    "email": "jane@example.com",
    "password": "securepass123"
  }'
```

---

##### 🔍 Get User by ID
**Endpoint:** `GET /operation/user`  
**Authentication:** ✅ ต้องการ JWT Token  
**Query Parameters:** `id` (user ID)

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Test with cURL:**
```bash
curl -X GET "http://localhost:8080/operation/user?id=507f1f77bcf86cd799439011" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

---

##### ✏️ Update User
**Endpoint:** `PUT /operation/user`  
**Authentication:** ✅ ต้องการ JWT Token

**Request Body:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "name": "John Updated",
  "email": "john.updated@example.com",
  "password": "newpassword123"
}
```

**Response:**
```json
{
  "message": "User updated successfully"
}
```

**Test with cURL:**
```bash
curl -X PUT http://localhost:8080/operation/user \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "507f1f77bcf86cd799439011",
    "name": "John Updated",
    "email": "john.updated@example.com",
    "password": "newpassword123"
  }'
```

---

##### 🗑️ Delete User
**Endpoint:** `DELETE /operation/user`  
**Authentication:** ✅ ต้องการ JWT Token  
**Query Parameters:** `id` (user ID)

**Response:**
```json
{
  "message": "User deleted successfully"
}
```

**Test with cURL:**
```bash
curl -X DELETE "http://localhost:8080/operation/user?id=507f1f77bcf86cd799439011" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

---

## Part 2: Lottery System

### 📖 Overview
ระบบ search lottery ใช้วิธีเก็บแบบ Inverted Index และ claim ticket แบบ thread-safe

---

### 🎯 Approach

#### 1. **Inverted Index**
ทำการ preprocess เพื่อสร้าง inverted index:
- เก็บในรูปแบบ Pos[หลักที่ 0 - 5][เลขที่ 0 - 9] = [list ID ของ ticket]
- ตัวอย่าง:
Dataset = [`0 : 820022`, `1 : 567002`, `2 : 143007`, `3 : 160990`, `4 : 177517`] 
`Pos[3][0]` = [`0`, `1`, `2`]
- Pattern matching: ใช้ **posting list intersection**

#### 2. **Epoch-Based Claiming System**
ใช้วิธี claim ticket แบบตัวนับ:
- `CurrentEpoch` = counter ที่ increment เมื่อ release()
- `UsedEpoch[i]` = epoch ที่ ticket i ถูก claim
- Ticket ถือว่า "available" ถ้า `UsedEpoch[i] < CurrentEpoch`
- Release() = increment CurrentEpoch → ทุก tickets มีสถานะ available อีกครั้ง

#### 3. **Atomic Operations**
ใช้ `atomic.CompareAndSwapUint32` สำหรับ claim safely:
```
if atomic.CompareAndSwapUint32(&UsedEpoch[index], expected, current) {
    → ขึ้นได้ claim (CAS succeeds)
} else {
    → มีคนอื่น claim ก่อนแล้ว (CAS fails)
}
```
ป้องการ race condition

---

### 🏗️ Data Structures

#### **LotteryStore**
```go
type LotteryStore struct {
    Dataset      [][6]byte      // raw dataset: [ticket_id] = "123456"
    Index        LotteryIndex   // inverted index สำหรับ search
    UsedEpoch    []uint32       // track claim epoch per ticket
    CurrentEpoch uint32         // ค่า epoch เอาไว้ทำ condition สำหรับการ claim ticket 
}
```

#### **LotteryIndex** (Inverted Index)
```go
type LotteryIndex struct {
    Pos [6][10][]uint32  // Pos[position][digit] = []ticket_ids
}
// ตัวอย่าง:
// Pos[0][7] = [123, 456, 789]      // tickets ที่มี '7' ที่ position 0
// Pos[1][5] = [123, 999]           // tickets ที่มี '5' ที่ position 1
```

**หน่วยความจำ Usage:**
- Dataset: `1M tickets × 6 bytes = 6 MB`
- Index: `6 positions × 10 digits × ~100K pointers = ~24 MB`
- UsedEpoch: `1M tickets × 4 bytes = 4 MB`
- **รวม ≈ 34 MB** (สำหรับ 1 ล้าน tickets)

---

### 🔧 Algorithms

#### **SearchAndClaim(pattern, limit)**
```
1. Search(pattern) → ได้ candidates [][]byte
2. Loop through candidates:
   - Check if UsedEpoch[id] == CurrentEpoch (already claimed?)
   - atomic.CAS(&UsedEpoch[id], last, current) 
   - ถ้า CAS succeeds → add ไปยัง results
3. Return results (up to limit)
```

#### **Search(pattern)** 
```
1. Loop เลข 6 หลักโดยเริ่มจากหลักแรกก่อน โดยมีเงื่อนไขคือสนใจเฉพาะที่มีค่ามา (ไม่ใช่ wildcard *)
2. ถ้า wildcards ทั้งหมด → return dataset ตาม limit
3. นำค่าที่ได้จาก ticket[index]=byte(48-57) มาลบด้วย byte (48) เพื่อเอาค่าตัวเลข 0 - 9: 
   - ตัวอย่าง
   - ticket string = 456367
   - ticket byte = [52 53 54 51 54 55]
   - output = ticket[0] - '0' = byte(52) - byte(48) = 4 
4. นำตัวเลขที่ได้จากข้อ 3 มา map กับ index ที่เก็บไว้จะได้ ticket ที่มีเลขตรงกับหลักที่กำหนด:
   - ตัวอย่าง
   - index: 0, value: 4 จะได้ output = [0][4] = [5, 10, 12]
   - โดยสมมติ Dataset[5]=[4xxxxx], Dataset[10]=[4xxxxx], Dataset[12]=[4xxxxx]
5. จากนั้นนำ output จากข้อ 4 มา intersect กับ data ของหลักถัดๆ ไป
ุ6. ผลลัพธ์สุดท้ายจะได้ชุดข้อมูลของ ticket ที่ไม่ซ้ำกัน
```

#### **Intersect(a, b)** - Two-Pointer Merge
```
i=0, j=0
while i < len(a) && j < len(b):
    if a[i] == b[j]:
        add a[i] → result
        i++, j++
    elif a[i] < b[j]:
        i++
    else:
        j++
```

#### **Release()**
```
atomic.AddUint32(&CurrentEpoch, 1)
→ ทุก tickets กลับมา available โดยไม่ต้องลบ data
```

#### **InitDataset() / loadLottery()**
```
1. Read dataset จาก file บรรทัดต่อบรรทัด
2. สำหรับแต่ละ ticket:
   - Append ไปยัง Dataset array (raw data)
   - For each position/digit: append ticket_id ไปยัง Pos[pos][digit]:
        ตัวอย่าง
        raw data
        id 0: 757264
        id 1: 847034
        ------------
        Pos[0][7]=[id 0]
        Pos[0][8]=[id 1]
        Pos[1][5]=[id 0]
        Pos[1][4]=[id 1]
        Pos[2][7]=[id 0, id 1]
        Pos[3][2]=[id 0] 
        Pos[3][0]=[id 1] 
        Pos[4][6]=[id 0] 
        Pos[4][3]=[id 1] 
        Pos[5][4]=[id 0, id 1]                                                                        
```

---

### API Endpoints

#### 🎰 Get Lottery
**Endpoint:** `GET /lottery/get`  
**Authentication:** ไม่ต้องการ JWT  
**Query Parameters:** `ticket` (6-digit pattern, use * for wildcard)

**Request Examples:**
```bash
# Exact match
curl "http://localhost:8080/lottery/get?ticket=123456"

# Wildcard patterns
curl "http://localhost:8080/lottery/get?ticket=12*456"    # ???: 0-9
curl "http://localhost:8080/lottery/get?ticket=1****5"    # Any
```

**Response:** 
```json
[
  "120456",
  "121456",
  "129456"
]
```

**Test with cURL:**
```bash
curl -X GET "http://localhost:8080/lottery/get?ticket=12*456"
```

---

##### 🎟️ Release Lottery
**Endpoint:** `POST /lottery/release`  
**Authentication:** ไม่ต้องการ JWT  
**Purpose:** Reset all tickets เพื่อให้ claim ใหม่ได้อีกครั้ง

**Response:**
```json
{
  "current": 2
}
```

**Test with cURL:**
```bash
curl -X POST http://localhost:8080/lottery/release
```

**Test with cURL:**
```bash
curl -X POST http://localhost:8080/lottery/release
```

---

