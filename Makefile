TOKEN ?= secret123
.PHONY: help all clean stage-headless stage-web tests tests-web test-unit test-goRO test-goRW test-webRO test-webRW inspect verify goRO goRW webRO webRW test-ipc test-token test-contract release test-idem test-sse test-events test-ws test-github test-github-real test-github-write test-github-write-real test-github-cache test-mcp test-mcp-github test-mcp-shell test-options test-shell-ro test-mcp-android test-mcp-events test-mcp-ui test-bindings-events test-doctor doctor test-events-android test-shell-rest test-demo-pages test-reactive-ui test-from-scratch sick bindings dev dev-apk wdbg
BUILD_DIR := build

# ---- help ----
help:  ## Show this help
	@python3 scripts/help.py

doctor:  ## Check environment (go/python3/node/make/wta/git/bash + files)
	@python3 scripts/doctor.py

all: $(BUILD_DIR)/base.apk $(BUILD_DIR)/goRO.apk $(BUILD_DIR)/goROF.apk $(BUILD_DIR)/goRW.apk $(BUILD_DIR)/webRO.apk $(BUILD_DIR)/webRW.apk $(BUILD_DIR)/sick.apk  ## Build all 7 APKs

# ---- Source lists (for change detection) ----
GO_SRCS := $(shell find cmd pkg -name '*.go' 2>/dev/null)
UI_SRCS := $(shell find cmd/server/ui -type f 2>/dev/null)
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
	@CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $@ ./cmd/server-min-raw

$(BUILD_DIR)/server_roF: $(GO_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_roF ==="
	@CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $@ ./cmd/server

$(BUILD_DIR)/server_rw: $(GO_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_rw ==="
	@CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags rw -trimpath -ldflags="-s -w" -o $@ ./cmd/server

$(BUILD_DIR)/server_web_ro: $(GO_SRCS) $(UI_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_web_ro ==="
	@CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags web -trimpath -ldflags="-s -w" -o $@ ./cmd/server

$(BUILD_DIR)/server_web_rw: $(GO_SRCS) $(UI_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_web_rw ==="
	@CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags "rw web" -trimpath -ldflags="-s -w" -o $@ ./cmd/server

$(BUILD_DIR)/server_sick: $(GO_SRCS) $(UI_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_sick ==="
	@CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags "rw web sick" -trimpath -ldflags="-s -w -checklinkname=0" -o $@ ./cmd/server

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

$(BUILD_DIR)/goROF.apk: $(BUILD_DIR)/goRO.apk $(BUILD_DIR)/server_roF
	@echo "=== Building goROF.apk ==="
	@$(MAKE) --no-print-directory stage-headless
	@cp $(BUILD_DIR)/server_roF app/android/app/src/main/jniLibs/arm64-v8a/libgoshell-server.so
	@wta build -c wta-goROF.yaml -out $@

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

$(BUILD_DIR)/sick.apk: $(BUILD_DIR)/webRO.apk $(BUILD_DIR)/server_sick
	@echo "=== Building sick.apk ==="
	@$(MAKE) --no-print-directory stage-web
	@cp $(BUILD_DIR)/server_sick app/android/app/src/main/jniLibs/arm64-v8a/libgoshell-server.so
	@wta build -c wta-sick.yaml -out $@

# ---- Staging (simple, no ifs) ----
stage-headless:  ## Stage Java sources for headless (goRO/goRW)
	@rm -rf app/android/app/src/main/java/com/x2v0/goshell
	@mkdir -p app/android/app/src/main/java/com/x2v0/goshell app/android/app/src/main/jniLibs/arm64-v8a app/android/app/src/main/java/dev/mtapi
	@cp android/BaseMainActivity.java android/ServerService.java android/ServerLauncher.java android/ImportHelper.java app/android/app/src/main/java/com/x2v0/goshell/
	@cp android/AndroidAPI.java android/AndroidApiImpl.java android/JavaBridge.java android/AndroidPermissions.java android/DiagLog.java app/android/app/src/main/java/dev/mtapi/
	@cp android/MainActivity.headless.java app/android/app/src/main/java/com/x2v0/goshell/MainActivity.java
	@cp android/AndroidManifest.headless.xml app/android/app/src/main/AndroidManifest.xml

bindings:  ## Generate JS/TS bindings from Go code (scripts/gen_bindings.py)
	@python3 scripts/gen_bindings.py

stage-web: bindings  ## Stage Java sources for web (webRO/webRW)
	@rm -rf app/android/app/src/main/java/com/x2v0/goshell
	@mkdir -p app/android/app/src/main/java/com/x2v0/goshell app/android/app/src/main/jniLibs/arm64-v8a app/android/app/src/main/java/dev/mtapi
	@cp android/BaseMainActivity.java android/ServerService.java android/ServerLauncher.java android/ImportHelper.java app/android/app/src/main/java/com/x2v0/goshell/
	@cp android/AndroidAPI.java android/AndroidApiImpl.java android/JavaBridge.java android/AndroidPermissions.java android/DiagLog.java app/android/app/src/main/java/dev/mtapi/
	@cp android/MainActivity.web.java app/android/app/src/main/java/com/x2v0/goshell/MainActivity.java
	@cp android/AndroidManifest.web.xml app/android/app/src/main/AndroidManifest.xml

# ---- Demo (just install) ----
inspect:  ## Inspect all 7 APKs via wta inspect --json (rule #22)
	@for f in build/base.apk build/goRO.apk build/goROF.apk build/goRW.apk build/webRO.apk build/webRW.apk build/sick.apk; do \
		echo "=== $$f ==="; \
		wta inspect "$$f" --json || exit 1; \
	done

verify:  ## Verify 7 APKs: versionCode=5, versionName=0.3.0, 6 unique jniLibs sha256
	@python3 tests/verify_apks.py

release: clean all verify inspect  ## Clean, build 5 APK, verify, inspect
	@echo "✅ release: 5 APK built + verified + inspected"

goRO: $(BUILD_DIR)/goRO.apk  ## Install goRO.apk (headless RO)
	@echo "=== Installing goRO ==="
	@termux-open $<

goRW: $(BUILD_DIR)/goRW.apk  ## Install goRW.apk (headless RW)
	@echo "=== Installing goRW ==="
	@termux-open $<

webRO: $(BUILD_DIR)/webRO.apk  ## Install webRO.apk (WebView RO)
	@echo "=== Installing webRO ==="
	@termux-open $<

webRW: $(BUILD_DIR)/webRW.apk  ## Install webRW.apk (WebView RW)
	@echo "=== Installing webRW ==="
	@termux-open $<

sick: $(BUILD_DIR)/sick.apk  ## Build sick.apk (web + rw + shell allow, for deepsick)
	@echo "=== sick.apk ready ==="
	@echo "=== Installing sick ==="
	@termux-open $<

wdbg:  ## Add webview-dbg (wdbg) to UI (idempotent, scripts/add_wdbg.py)
	@python3 scripts/add_wdbg.py

# ---- Clean ----
clean:  ## Remove build dir, staged Java, jniLibs, manifest
	rm -rf $(BUILD_DIR)
	rm -rf app/android/app/src/main/java/com/x2v0/goshell
	rm -rf app/android/app/src/main/jniLibs
	rm -f app/android/app/src/main/AndroidManifest.xml


# ---- Tests (подключаем test-*.mk) ----
include test-unit.mk
include test-go.mk
include test-web.mk
include test-api.mk
include test-github.mk
include test-mcp.mk
include test-misc.mk

test-andr: $(BUILD_DIR)/server_host  ## /andr/* (all 65 endpoints exist, mock)
	@ps aux | awk '/[b]uild\/server_host/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_host -port 8367 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/andr_endpoints.py 8367 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

# ---- Dev (hot reload) ----
dev:  ## Dev: run server_web_rw (-dev, host) for hot reload
	@echo "=== dev: server_web_rw -dev (host) ==="
	@go build -tags "rw web" -o $(BUILD_DIR)/server_dev ./cmd/server
	@$(BUILD_DIR)/server_dev -dev -ui-dir cmd/server/ui -port 8333 -token $(TOKEN) -root content

dev-apk: $(BUILD_DIR)/webRW.apk  ## Build+install webRW.apk for dev (uses local UI via -dev)
	@echo "=== dev-apk: webRW.apk ==="
	@termux-open $<
