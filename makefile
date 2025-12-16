APP_NAME=baloo
BUILD_DIR=.
QUERY_DIR=queries
CONFIG_DIR=config
VERSION ?= $(shell grep -o 'version = ".*"' cmd/baloo/main.go | sed -E 's/version = "(.*)"/\1/' || git describe --tags --always 2>/dev/null || echo "v0.1.0")

ENCRYPT_TOOL=tools/encryptor/main.go
DECRYPT_TOOL=tools/decryptor/main.go

.PHONY: help version build build-linux build-linux-arm build-macos-amd build-macos-arm build-windows clean encrypt-queries decrypt-queries encrypt-config decrypt-config link-binaries

# ====================
# 🏁 Help
# ====================
help:
	@echo ""
	@echo "📦 Baloo Makefile commands"
	@echo ""
	@echo "BUILD:"
	@echo "  make build                  Build for current host OS"
	@echo "  make build-linux            Build Linux (amd64)"
	@echo "  make build-linux-arm        Build Linux (ARM64)"
	@echo "  make build-macos-amd        Build macOS (Intel)"
	@echo "  make build-macos-arm        Build macOS (Apple Silicon)"
	@echo "  make build-windows          Build Windows (amd64)"
	@echo "  make link-binaries          Create 'baloo' symlinks for all builds"
	@echo ""
	@echo "ENCRYPTION / DECRYPTION:"
	@echo "  make encrypt-queries        🔐 Encrypt all JSON query files"
	@echo "  make decrypt-queries        🔓 Decrypt all .json.enc query files"
	@echo "  make encrypt-config         🔐 Encrypt database config"
	@echo "  make decrypt-config         🔓 Decrypt database config"
	@echo ""
	@echo "OTHER:"
	@echo "  make version                🔢 Show current Baloo version"
	@echo "  make clean                  🧹 Remove builds and encrypted files"
	@echo ""

# ====================
# 🔢 Version
# ====================
version:
	@echo "🔖 Baloo version: $(VERSION)"

# ====================
# 🛠 Build Targets (pointing to ./cmd/baloo)
# ====================
build:
	@echo "🛠️  Building baloo for host OS"
	go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/baloo

build-linux:
	GOOS=linux GOARCH=amd64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./cmd/baloo
	@echo "🧩 Built: $(APP_NAME)-linux-amd64"

build-linux-arm:
	GOOS=linux GOARCH=arm64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-linux-arm64 ./cmd/baloo
	@echo "🧩 Built: $(APP_NAME)-linux-arm64"

build-macos-amd:
	GOOS=darwin GOARCH=amd64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/baloo
	@echo "🧩 Built: $(APP_NAME)-darwin-amd64"

build-macos-arm:
	GOOS=darwin GOARCH=arm64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-darwin-arm64 ./cmd/baloo
	@echo "🧩 Built: $(APP_NAME)-darwin-arm64"

build-windows:
	GOOS=windows GOARCH=amd64 go build -mod=vendor -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME).exe ./cmd/baloo
	@echo "🧩 Built: $(APP_NAME).exe (Windows)"

link-binaries:
	@echo "🔗 Linking binaries to common names..."
	ln -sf $(APP_NAME)-linux-amd64 baloo-linux
	ln -sf $(APP_NAME)-linux-arm64 baloo-linux-arm
	ln -sf $(APP_NAME)-darwin-amd64 baloo-macos-amd
	ln -sf $(APP_NAME)-darwin-arm64 baloo-macos-arm
	@echo "✅ Symlinks created"

# ====================
# 🧹 Cleanup
# ====================
clean:
	@echo "🧹 Cleaning builds and encrypted artifacts..."
	rm -f $(APP_NAME) baloo-*-* *.exe *.com
	rm -f $(QUERY_DIR)/*.json.enc
	rm -f $(CONFIG_DIR)/*.json.enc
	rm -rf output
	@echo "✔ Clean complete"

# ====================
# 🔐 Encryption / Decryption
# ====================
encrypt-queries:
	@echo "🔐 Encrypting all JSON query files in $(QUERY_DIR)..."
	@read -s -p "Enter encryption key: " KEY; echo ""; \
	for f in $(QUERY_DIR)/*.json; do \
		BALOO_KEY=$$KEY go run $(ENCRYPT_TOOL) $$f $$f.enc; \
		echo "✅ Encrypted: $$f.enc"; \
		echo "✅ Plaintext kept: $$f"; \
	done
	@echo "✅ All queries encrypted (originals kept)"

decrypt-queries:
	@echo "🔓 Decrypting all encrypted query files in $(QUERY_DIR)..."
	@read -s -p "Enter decryption key: " KEY; echo ""; \
	for f in $(QUERY_DIR)/*.json.enc; do \
		out=$${f%.enc}; \
		BALOO_KEY=$$KEY go run $(DECRYPT_TOOL) $$f $$out; \
		echo "✅ Decrypted: $$out"; \
	done
	@echo "✅ All queries decrypted"

encrypt-config:
	@echo "🔐 Encrypting database config..."
	@read -s -p "Enter encryption key: " KEY; echo ""; \
	BALOO_KEY=$$KEY go run $(ENCRYPT_TOOL) $(CONFIG_DIR)/db_config.json $(CONFIG_DIR)/db_config.json.enc; \
	echo "✅ Config encrypted"

decrypt-config:
	@echo "🔓 Decrypting database config..."
	@read -s -p "Enter decryption key: " KEY; echo ""; \
	BALOO_KEY=$$KEY go run $(DECRYPT_TOOL) $(CONFIG_DIR)/db_config.json.enc $(CONFIG_DIR)/db_config.json; \
	echo "✅ Config decrypted"