# Coba Go

Project pembelajaran Go yang berisi program-program sederhana untuk memahami dasar-dasar pemrograman Go.

## Deskripsi

Project ini berisi beberapa program Go sederhana yang mencakup:
- Program Hello World
- Program pola bintang segitiga dengan validasi input dan comprehensive testing

## Struktur Project

```
coba-go/
├── cmd/                    # Main applications
│   ├── hello/
│   │   └── main.go        # Program Hello World
│   └── pattern/
│       ├── main.go        # Program pola bintang segitiga
│       └── main_test.go   # Test suite untuk pattern program
├── internal/              # Private application code
├── pkg/                   # Library code yang bisa diimport
├── go.mod                 # Go module file
└── README.md              # Dokumentasi project
```

## Prerequisites

- Go 1.21.0 atau lebih baru
- Terminal/Command prompt
- Git (untuk cloning repository)

## Instalasi dan Setup

### 1. Clone Repository
```bash
git clone <repository-url>
cd coba-go
```

### 2. Install Dependencies
```bash
go mod tidy
```

## Build Project

### Build Semua Program
```bash
# Build semua program sekaligus
go build ./cmd/...

# Atau build satu per satu
go build ./cmd/hello
go build ./cmd/pattern
```

### Build dengan Output Nama Kustom
```bash
# Build hello program dengan nama kustom
go build -o hello-app ./cmd/hello

# Build pattern program dengan nama kustom
go build -o pattern-app ./cmd/pattern
```

### Build untuk Platform Berbeda
```bash
# Build untuk Linux (default)
go build ./cmd/pattern

# Build untuk Windows
GOOS=windows GOARCH=amd64 go build -o pattern.exe ./cmd/pattern

# Build untuk macOS
GOOS=darwin GOARCH=amd64 go build -o pattern-mac ./cmd/pattern
```

## Menjalankan Program

### 1. Hello World Program

**Menjalankan langsung (tanpa build):**
```bash
go run cmd/hello/main.go
```

**Menjalankan dari binary yang sudah di-build:**
```bash
# Setelah build
./hello

# Atau jika sudah di-build dengan nama kustom
./hello-app
```

**Output:**
```
Hello World
```

### 2. Pattern Program

**Menjalankan langsung (tanpa build):**
```bash
go run cmd/pattern/main.go
```

**Menjalankan dari binary yang sudah di-build:**
```bash
# Setelah build
./pattern

# Atau jika sudah di-build dengan nama kustom
./pattern-app
```

**Contoh penggunaan:**
```
Masukkan angka (angka positif): 5
*
**
***
****
*****
```

**Fitur validasi input:**
- Input tidak boleh kosong
- Input harus berupa angka
- Angka harus positif (lebih dari 0)
- Mendukung input dengan spasi di awal/akhir

## Testing

### Menjalankan Tests
```bash
# Jalankan semua tests
go test ./...

# Jalankan tests dengan verbose output
go test -v ./...

# Jalankan tests untuk pattern program saja
go test ./cmd/pattern

# Jalankan tests dengan coverage report
go test -cover ./cmd/pattern

# Jalankan benchmark tests
go test -bench=. ./cmd/pattern
```

### Test Coverage
```bash
# Generate coverage report
go test -coverprofile=coverage.out ./cmd/pattern

# View coverage report
go tool cover -html=coverage.out
```

## Module Management

Project ini menggunakan Go modules. File `go.mod` sudah dikonfigurasi dengan nama module `coba-go`.

### Menambahkan Dependencies
```bash
go get <package-name>
go mod tidy
```

### Update Dependencies
```bash
go get -u ./...
go mod tidy
```

## Development

### Menambahkan Program Baru
1. Buat folder baru di `cmd/` dengan nama program
2. Buat file `main.go` di dalam folder tersebut
3. Implementasikan program Go Anda
4. Buat file `main_test.go` untuk testing

Contoh struktur untuk program baru:
```
cmd/
└── new-program/
    ├── main.go
    └── main_test.go
```

### Best Practices
- Gunakan `go fmt` untuk format code
- Jalankan `go vet` untuk check potential issues
- Buat tests untuk setiap function yang penting
- Gunakan meaningful commit messages

### Commands yang Berguna
```bash
# Format code
go fmt ./...

# Check for issues
go vet ./...

# Run linter (jika ada)
golangci-lint run

# Clean build cache
go clean -cache

# Show module information
go mod graph
```

## Troubleshooting

### Common Issues

**1. Module not found**
```bash
go mod download
go mod tidy
```

**2. Permission denied saat menjalankan binary**
```bash
chmod +x <binary-name>
```

**3. Build error pada platform berbeda**
- Pastikan GOOS dan GOARCH sesuai target platform
- Install cross-compilation tools jika diperlukan

**4. Test failures**
```bash
# Jalankan tests dengan verbose untuk debug
go test -v ./cmd/pattern

# Check test coverage
go test -cover ./cmd/pattern
```
