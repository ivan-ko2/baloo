# 🐻 Baloo - Secure PostgreSQL CLI Query Runner

**Baloo** is a lightweight, secure, and offline‑friendly Go CLI tool for executing pre-defined PostgreSQL queries via command-line flags.

Designed for air-gapped or production environments where:  
- You can't install dependencies  
- You need encrypted config and query files  
- You want clean CSV or terminal outputs

---

## 🚀 Features

- 🔐 Encrypted query definitions (AES-256)  
- 🧩 Queries dynamically loaded as flags (via `-reload`)  
- 📤 Terminal output or CSV export (`-export-csv`)  
- 🛡️ Secure DB credentials (also AES-encrypted)  
- ✅ No external dependencies (pure Go standard library + `lib/pq`)

---

## 🗂️ Project Structure

```
baloo/
├── cmd/
│   └── main.go
├── internal/
│   ├── db/db.go
│   ├── decrypt/decrypt.go
│   └── output/output.go
├── config/
│   └── db_config.json.enc         # Encrypted DB credentials
├── queries/
│   └── queries.json.enc           # Encrypted query map
├── state/
│   └── loaded_flags.json          # Auto-generated flag map
├── output/
│   └── *.csv                      # Exported query results
├── encrypt.go                     # Utility to encrypt .json → .enc
├── decrypt_tool.go                # Utility to decrypt .enc → .json
├── go.mod
└── README.md
```

---

## 🔐 Security Design

### Encrypted Files:
- **queries.json.enc**: maps flags to SQL queries  
- **db_config.json.enc**: DB connection credentials  

Both are AES‑256‑GCM encrypted and base64‑encoded.

### Encryption Key:
Set this **environment variable** before running anything:

```bash
export BALOO_KEY="your-256-bit-secret"
```

---

## ⚙️ Usage

### 🔄 1. Load Query Flags

```bash
./baloo -reload
```

- Decrypts `queries.json.enc`  
- Extracts and registers CLI flags dynamically

---

### ▶️ 2. Run Queries

```bash
./baloo -size
./baloo -long -export-csv
```

- Output to terminal (default)  
- Or to `output/long.csv` if `-export-csv` is used

---

## 🔧 Editing Encrypted Files

### Step 1: Decrypt

```bash
go run decrypt_tool.go queries/queries.json.enc queries.json
```

Edit `queries.json`, then...

### Step 2: Re-encrypt

```bash
go run encrypt.go queries.json queries/queries.json.enc
```

Repeat same for `db_config.json` in the `config/` folder.

---

## 🧪 Example: `queries.json` (before encryption)

```json
{
  "size": "SELECT pg_size_pretty(pg_database_size(current_database()));",
  "long": "SELECT pid, query FROM pg_stat_activity WHERE state = 'active';"
}
```

---

## 🛠️ Building Offline

1. Add to `go.mod`:
   ```go
   require github.com/lib/pq v1.10.9
   ```

2. Vendor dependencies (on connected machine):
   ```bash
   go mod tidy && go mod vendor
   ```

3. Copy `/vendor` folder into offline machine.

4. Build with:
   ```bash
   go build -mod=vendor -o baloo ./cmd
   ```

---

## ✅ Requirements

- Go 1.20+ (no internet needed)  
- PostgreSQL access  
- `lib/pq` vendored (if offline)

---

## 🤝 Credits

Built with care and security in mind — for devs and ops teams that run real systems 💼

---

## 📎 License

MIT