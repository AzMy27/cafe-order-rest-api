# Latihan Pemantapan Live Code - Café Order REST API (KopiKu)

Latihan ini fokus memantapkan bagian **Cart**, **Relasi GORM (`Preload`)**, **Ownership Check**, dan **GORM Transaction (`db.Transaction`)** dengan studi kasus sistem pemesanan kafe.

---

## Tech Stack

- **Echo Framework** (`github.com/labstack/echo/v4`)
- **PostgreSQL + GORM** (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **JWT Auth** (`github.com/golang-jwt/jwt/v5`)
- **Error Contract** (sentinel errors + `HTTPErrorHandler`)
- **Logrus** (`github.com/sirupsen/logrus`)

---

## Database Schema (`ddl.sql`)

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS menus (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL,
    price INTEGER NOT NULL CHECK (price > 0),
    stock INTEGER NOT NULL CHECK (stock >= 0)
);

CREATE TABLE IF NOT EXISTS carts (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    menu_id INTEGER NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    total_price INTEGER NOT NULL CHECK (total_price > 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    menu_id INTEGER NOT NULL REFERENCES menus(id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price INTEGER NOT NULL CHECK (price > 0)
);

-- Seed sample menu
INSERT INTO menus (name, category, price, stock) VALUES
('Es Kopi Susu Gula Aren', 'coffee', 22000, 10),
('Matcha Latte', 'non-coffee', 28000, 5),
('Croissant Butter', 'pastry', 25000, 8),
('Cold Brew', 'coffee', 26000, 0);
```

> **Perhatian:** Kali ini nama tabel pakai snake_case (`order_items`), PK semua pakai `id`, jadi cocok otomatis dengan default GORM!

---

## Endpoints

### 1. Auth (Public)

- **`POST /users/register`** (`201 Created`)
  - Request: `{ "name": "Azmi", "email": "azmi@kopi.com", "password": "password123" }`
  - Response: `{ "message": "success register", "user": { "id": 1, "name": "Azmi", "email": "azmi@kopi.com" } }`
  - Validasi: semua wajib diisi, email valid & unik (`400`), password min 6 karakter (`400`).

- **`POST /users/login`** (`200 OK`)
  - Request: `{ "email": "azmi@kopi.com", "password": "password123" }`
  - Response: `{ "message": "login success", "token": "<jwt_token>" }`
  - Validasi: email/password salah -> `401`.

---

### 2. Menus (Protected JWT)

- **`GET /menus`** (`200 OK`) -> tampilkan semua menu (opsional filter `?category=coffee`).
- **`GET /menus/:id`** (`200 OK` / `404 Not Found`) -> detail 1 menu.

---

### 3. Carts (Protected JWT)

- **`GET /carts`** (`200 OK`)
  - Ambil seluruh item cart milik user yang login + `Preload("Menu")`.
  - Response:
    ```json
    {
      "items": [
        {
          "cart_id": 1,
          "menu_id": 1,
          "name": "Es Kopi Susu Gula Aren",
          "price": 22000,
          "quantity": 2,
          "subtotal": 44000
        }
      ],
      "total_price": 44000
    }
    ```

- **`POST /carts`** (`201 Created`)
  - Request: `{ "menu_id": 1, "quantity": 2 }`
  - Aturan:
    1. `menu_id > 0` dan `quantity > 0` -> kalau tidak valid `400`.
    2. Menu harus ada -> kalau tidak ada `404`.
    3. Cek stok cukup (`menu.stock >= quantity`) -> kalau kurang (misal `Cold Brew` stok `0`) kembalikan `400`.
    4. **Challenge kecil:** Kalau `menu_id` yang sama sudah ada di cart user ini, cukup tambah `quantity`-nya (cek total quantity jangan melebihi `menu.stock`)!
  - Response: `{ "message": "success add menu to cart" }`

- **`DELETE /carts/:id`** (`200 OK`)
  - Cek cart ada (`404`) dan milik user yang login (`cart.UserID != userID` -> `403`).
  - Response: `{ "message": "success remove item from cart" }`

---

### 4. Orders & Checkout Transaction (Protected JWT)

- **`POST /orders`** (`201 Created`)
  - Wajib pakai **`db.Transaction(func(tx *gorm.DB) error { ... })`** dengan urutan:
    1. Ambil semua `carts` milik user (`Preload("Menu")`). Jika kosong -> `400`.
    2. Cek ulang `menu.Stock >= cart.Quantity` untuk setiap item. Jika stok tidak cukup -> `400` (transaction otomatis **Rollback**!).
    3. Kurangi `stock` di tabel `menus` untuk setiap item.
    4. Hitung `total_price`, simpan 1 baris ke `orders`.
    5. Simpan semua item ke `order_items`.
    6. Hapus semua `carts` milik user tersebut.
  - Response: `{ "message": "order created successfully", "order_id": 1, "total_price": 44000 }`

- **`GET /orders`** (`200 OK`)
  - Tampilkan seluruh riwayat order user (`Preload("Items.Menu")`), termasuk daftar item (`menu_id`, `name`, `price`, `quantity`).

---

## Error Contract

| Error                                      | HTTP Status | Contoh JSON                                                   |
| ------------------------------------------ | ----------- | ------------------------------------------------------------- |
| `ErrInvalidInput`                          | `400`       | `{"message": "invalid input: stock is insufficient"}`         |
| `ErrInvalidCredential` / `ErrUnauthorized` | `401`       | `{"message": "invalid access token"}`                         |
| `ErrForbidden`                             | `403`       | `{"message": "you're not authorized to perform this action"}` |
| `ErrNotFound`                              | `404`       | `{"message": "data not found"}`                               |
| Internal DB error                          | `500`       | `{"message": "internal server error"}`                        |
