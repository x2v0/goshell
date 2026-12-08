.PHONY: help all clean stage-headless stage-web tests test-goRO test-goRW demo-goRO demo-goRW demo-webRO demo-webRW

BUILD_DIR := build

# ---- help ----
help:  ## Show this help
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	  awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Build dir: $(BUILD_DIR)"

all: $(BUILD_DIR)/webRW.apk $(BUILD_DIR)/goRW.apk  ## Build webRW + goRW (default)

# ---- Source lists (for change detection) ----
GO_SRCS := $(shell find app/go -name '*.go' 2>/dev/null)
UI_SRCS := $(shell find app/go/cmd/server/ui -type f 2>/dev/null)
BASE_SRCS := $(shell find base -type f 2>/dev/null)

# ---- Build dir ----
$(BUILD_DIR):
	@mkdir -p $@

# ---- 0. base.apk ----
$(BUILD_DIR)/base.apk: $(BASE_SRCS) wta-base.yaml | $(BUILD_DIR)
	@echo "=== Building base.apk ==="
	@wta build -c wta-base.yaml -out $@

# ---- Go binaries ----
$(BUILD_DIR)/server_ro: $(GO_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_ro ==="
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../../$@ ./cmd/server

$(BUILD_DIR)/server_rw: $(GO_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_rw ==="
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags rw -trimpath -ldflags="-s -w" -o ../../$@ ./cmd/server

$(BUILD_DIR)/server_web_ro: $(GO_SRCS) $(UI_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_web_ro ==="
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags web -trimpath -ldflags="-s -w" -o ../../$@ ./cmd/server

$(BUILD_DIR)/server_web_rw: $(GO_SRCS) $(UI_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_web_rw ==="
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags "rw web" -trimpath -ldflags="-s -w" -o ../../$@ ./cmd/server

# ---- APK targets (with inline staging) ----
$(BUILD_DIR)/goRO.apk: $(BUILD_DIR)/base.apk $(BUILD_DIR)/server_ro
	@echo "=== Building goRO.apk ==="
	@$(MAKE) --no-print-directory stage-headless
	@cp $(BUILD_DIR)/server_ro app/android/app/src/main/jniLibs/arm64-v8a/libgoshell-server.so
	@wta build -c wta-goRO.yaml -out $@

$(BUILD_DIR)/goRW.apk: $(BUILD_DIR)/goRO.apk $(BUILD_DIR)/server_rw
	@echo "=== Building goRW.apk ==="
	@$(MAKE) --no-print-directory stage-headless
	@cp $(BUILD_DIR)/server_rw app/android/app/src/main/jniLibs/arm64-v8a/libgoshell-server.so
	@wta build -c wta-goRW.yaml -out $@

$(BUILD_DIR)/webRO.apk: $(BUILD_DIR)/goRO.apk $(BUILD_DIR)/server_web_ro
	@echo "=== Building webRO.apk ==="
	@$(MAKE) --no-print-directory stage-web
	@cp $(BUILD_DIR)/server_web_ro app/android/app/src/main/jniLibs/arm64-v8a/libgoshell-server.so
	@wta build -c wta-webRO.yaml -out $@

$(BUILD_DIR)/webRW.apk: $(BUILD_DIR)/webRO.apk $(BUILD_DIR)/server_web_rw
	@echo "=== Building webRW.apk ==="
	@$(MAKE) --no-print-directory stage-web
	@cp $(BUILD_DIR)/server_web_rw app/android/app/src/main/jniLibs/arm64-v8a/libgoshell-server.so
	@wta build -c wta-webRW.yaml -out $@

# ---- Staging (simple, no ifs) ----
stage-headless:  ## Stage Java sources for headless (goRO/goRW)
	@rm -rf app/android/app/src/main/java/com/x2v0/goshell
	@mkdir -p app/android/app/src/main/java/com/x2v0/goshell app/android/app/src/main/jniLibs/arm64-v8a
	@cp android/BaseMainActivity.java android/ServerService.java android/ServerLauncher.java android/ImportHelper.java app/android/app/src/main/java/com/x2v0/goshell/
	@cp android/MainActivity.headless.java app/android/app/src/main/java/com/x2v0/goshell/MainActivity.java
	@cp android/AndroidManifest.headless.xml app/android/app/src/main/AndroidManifest.xml

stage-web:  ## Stage Java sources for web (webRO/webRW)
	@rm -rf app/android/app/src/main/java/com/x2v0/goshell
	@mkdir -p app/android/app/src/main/java/com/x2v0/goshell app/android/app/src/main/jniLibs/arm64-v8a
	@cp android/BaseMainActivity.java android/ServerService.java android/ServerLauncher.java android/ImportHelper.java app/android/app/src/main/java/com/x2v0/goshell/
	@cp android/MainActivity.web.java app/android/app/src/main/java/com/x2v0/goshell/MainActivity.java
	@cp android/AndroidManifest.web.xml app/android/app/src/main/AndroidManifest.xml

# ---- Demo (just install) ----
demo-goRO: $(BUILD_DIR)/goRO.apk  ## Install goRO.apk (headless RO)
	@echo "=== Installing goRO ==="
	@termux-open $<

demo-goRW: $(BUILD_DIR)/goRW.apk  ## Install goRW.apk (headless RW)
	@echo "=== Installing goRW ==="
	@termux-open $<

demo-webRO: $(BUILD_DIR)/webRO.apk  ## Install webRO.apk (WebView RO)
	@echo "=== Installing webRO ==="
	@termux-open $<

demo-webRW: $(BUILD_DIR)/webRW.apk  ## Install webRW.apk (WebView RW)
	@echo "=== Installing webRW ==="
	@termux-open $<

# ---- Clean ----
clean:  ## Remove build dir, staged Java, jniLibs, manifest
	rm -rf $(BUILD_DIR)
	rm -rf app/android/app/src/main/java/com/x2v0/goshell
	rm -rf app/android/app/src/main/jniLibs
	rm -f app/android/app/src/main/AndroidManifest.xml

# ---- Tests ----
tests: test-goRO test-goRW  ## Run all tests (goRO + goRW)

test-goRO: $(BUILD_DIR)/server_ro  ## Test goRO (RO: POST -> 405)
	@echo "=== Testing goRO ==="
	@pkill -9 -x server 2>/dev/null || true
	@pkill -9 -x server_ro 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_ro -port 8334 -token secret123 > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@EXPECT_RO=1 python3 tests/test_api.py 8334 secret123 || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-goRW: $(BUILD_DIR)/server_rw  ## Test goRW (RW: POST -> 200, mock SAF)
	@echo "=== Testing goRW (with Mock SAF) ==="
	@pkill -9 -x server 2>/dev/null || true
	@pkill -9 -x server_rw 2>/dev/null || true
	@pkill -9 -x mock_saf 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 1
	@$(BUILD_DIR)/server_rw -port 8335 -token secret123 -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/test_api.py 8335 secret123 || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid
