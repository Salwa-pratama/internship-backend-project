<<<<<<< HEAD
# Build dockerfile

```bash
podman build -t cbt-wahcah-img -f .devcontainer/Dockerfile .
```

# 1. Inisialisasi Module (jika belum)

```bash
go mod init be-wahcah-cbt
```

# 2. Download Library Utama

```bash
go get github.com/gofiber/fiber/v2
go get gorm.io/gorm
go get gorm.io/driver/mysql                         # Driver MySQL (Sesuai container Anda)
go get golang.org/x/crypto/bcrypt                   # Untuk Hash Password
go get github.com/golang-jwt/jwt/v5                 # Untuk Token
go get github.com/joho/godotenv                     # Untuk .env
go get github.com/go-playground/validator/v10       # Untuk Validasi Input
go get github.com/gofiber/fiber/v2/middleware/cors  # Midleware untuk method allowed
```

# 3. Rapikan

```bash
go mod tidy
```

# jalankan

```bash
air
```

---

# Test endpoint

```url
POST http://localhost:9090/api/auth/register-test
POST http://localhost:9090/api/auth/login
```

request raw body :

```json
{ "email": "admin@example.com", "password": "password123" }
```
=======
# Build dockerfile
```bash
podman build -t cbt-wahcah-img -f .devcontainer/Dockerfile .
```

# 1. Inisialisasi Module (jika belum)
```bash
go mod init be-wahcah-cbt
```

# 2. Download Library Utama
```bash
go get github.com/gofiber/fiber/v2
go get gorm.io/gorm
go get gorm.io/driver/mysql             # Driver MySQL (Sesuai container Anda)
go get golang.org/x/crypto/bcrypt       # Untuk Hash Password
go get github.com/golang-jwt/jwt/v5     # Untuk Token
go get github.com/joho/godotenv         # Untuk .env
go get github.com/go-playground/validator/v10 # Untuk Validasi Input
```

# 3. Rapikan
```bash
go mod tidy
```

# jalankan
```bash
air
```

---
# Test endpoint

```url
POST http://localhost:9090/api/auth/register-test
POST http://localhost:9090/api/auth/login
```

request raw body :
```json
{"email": "admin@example.com", "password": "password123"}
```
# Building Binary

<<<<<<< HEAD
>>>>>>> origin/main
=======
```bash
go build -o cbt-app cmd/api/main.go
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o cbt-app cmd/api/main.go
```
>>>>>>> main
