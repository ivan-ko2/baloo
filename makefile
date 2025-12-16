APP_NAME=baloo
BUILD_DIR=.
QUERY_DIR=queries
CONFIG_DIR=config
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo "v0.1.0")

ENCRYPT_TOOL=tools/encryptor/main.go
DECRYPT_TOOL=tools/decryptor/main.go

.PHONY: help version build build-linux build-macos-arm build-windows clean encrypt-queries decrypt-queries encrypt-config decrypt-config link-binaries

# ====================
# 📖 Help
# ====================
help:
	@echo ""
	@echo "📦 Baloo Makefile commands"
	@echo ""
	@echo "BUILD:"
	@echo "  make build                 Build for current host OS"
	@echo "  make build-linux           Build for Linux (amd64)"
	@echo "  make build-macos-arm       Build for macOS (ARM)"
	@echo "  make build-windows         Build for Windows (amd64)"
	@echo "  make link-binaries         Create 'baloo' symlinks for builds"
	@echo ""
	@echo "ENCRYPTION / DECRYPTION:"
	@echo "  make encrypt-queries       🔐 Encrypt all JSON query files"
	@echo "  make decrypt-queries       🔓 Decrypt query .json.enc files"
	@echo "  make encrypt-config        🔐 Encrypt database config"
	@echo "  make decrypt-config        🔓 Decrypt database config"
	@echo ""
	@echo "OTHER:"
	@echo "  make version               🔢 Show version"
	@echo "  make clean                 🧹 Clean builds & encrypted files"
	@echo ""

# ====================
# 🔢 Version
# ====================
version:
	@echo "🔖 Baloo version: $(VERSION)"

# ====================
# 🛠 Build Targets
# ====================
build:
	@echo "🛠️  Building baloo for host OS"
	go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/baloo

build-linux:
	GOOS=linux GOARCH=amd64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./cmd/baloo

build-macos-arm:
	GOOS=darwin GOARCH=arm64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-macos-arm64 ./cmd/baloo

build-windows:
	GOOS=windows GOARCH=amd64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME).exe ./cmd/baloo

link-binaries:
	ln -sf $(APP_NAME)-linux-amd64 baloo-linux
	ln -sf $(APP_NAME)-macos-arm64 baloo-macos-arm
	ln -sf $(APP_NAME).exe baloo-win.exe
	@echo "✅ Symlinks created"

# ====================
# 🧹 Clean Up
# ====================
clean:
	@echo "🧹 Cleaning..."
	rm -f $(APP_NAME) $(APP_NAME)-*-* *.exe *.zip
	rm -f $(QUERY_DIR)/*.json.enc
	rm -f $(CONFIG_DIR)/*.json.enc
	@echo "✅ Cleaned"

# ====================
# 🔐 Encryption / Decryption
# ====================
encrypt-queries:
	@echo "🔐 Encrypting query JSONs..."
	@read -s -p "Enter key: " KEY; echo ""; \
	for f in $(QUERY_DIR)/*.json; do \
		BALOO_KEY=$$KEY go run $(ENCRYPT_TOOL) $$f $$f.enc; \
		echo "✅ Encrypted: $$f -> $$f.enc"; \
	done

decrypt-queries:
	@echo "🔓 Decrypting queries..."
	@read -s -p "Enter key: " KEY; echo ""; \
	for f in $(QUERY_DIR)/*.json.enc; do \
		out=$${f%.enc}; \
		BALOO_KEY=$$KEY go run $(DECRYPT_TOOL) $$f $$out; \
		echo "✅ Decrypted: $$f -> $$out"; \
	done

encrypt-config:
	@echo "🔐 Encrypting config..."
	@read -s -p "Enter key: " KEY; echo ""; \
	BALOO_KEY=$$KEY go run $(ENCRYPT_TOOL) $(CONFIG_DIR)/db_config.json $(CONFIG_DIR)/db_config.json.enc; \
	echo "✅ Encrypted config"

decrypt-config:
	@echo "🔓 Decrypting config..."
	@read -s -p "Enter key: " KEY; echo ""; \
	BALOO_KEY=$$KEY go run $(DECRYPT_TOOL) $(CONFIG_DIR)/db_config.json.enc $(CONFIG_DIR)/db_config.json; \
	echo "✅ Decrypted config"
