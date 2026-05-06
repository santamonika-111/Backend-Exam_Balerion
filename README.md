# Backend-Exam_Balerion
# Thai Baht Converter

## Overview

This project converts decimal numbers into Thai text format with Baht currency suffix. It is designed to be simple, readable, and easily integrated into backend services.

---

## Requirements

* Go version **1.20+**
* Internet connection (for downloading dependencies)

Library used:
* github.com/shopspring/decimal v1.3.1 (for precise decimal calculation)

---

## Installation & Setup

### 1. Clone Repository

```bash
git clone https://github.com/santamonika-111/Backend-Exam_Balerion.git
cd converter-test
```

---

### 2. Install Dependencies

```bash
go mod tidy
```

---

### 3. Run Program

```bash
go run main.go
```

---

## Example Output

```text
Input: 1234
Output: หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน

Input: 33333.75
Output: สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์

Input: 0
Output: ศูนย์บาทถ้วน

Input: 0.5
Output: ศูนย์บาทห้าสิบสตางค์
```

---

## How It Works

1. Split decimal into:
   * Integer part (Baht)
   * Fraction part (Satang)

2. Convert each part into Thai text:
   * Handles Thai linguistic rules:
     * "เอ็ด" for unit position
     * "ยี่" for tens (20)
     * "สิบ" for tens

3. Combine result:
   * No fraction → append **"บาทถ้วน"**
   * Has fraction → append **"สตางค์"**

---

## Project Structure

```
converter-test/
├── main.go
├── converter/
│   └── baht.go
├── go.mod
└── README.md
```

---

## Integration Example (for Backend Service)
You can reuse the core function in other services:

```go
result := converter.ConvertToThaiBaht(amount)
```

This makes it easy to integrate into:
* REST API
* Microservices
* Financial systems

---

## Future Improvements
* Support numbers in millions and above
* Add unit tests
* Build REST API endpoint

---

## Author

Anawat Pannoo
IoT&System Integrator, DevOps Engineer

---
