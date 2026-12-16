TOKEN ?= secret123
.PHONY: help all clean stage-headless stage-web tests tests-web test-unit test-goRO test-goRW test-webRO test-webRW inspect verify demo-goRO demo-goRW demo-webRO demo-webRW test-ipc test-token test-contract release test-idem test-sse test-events test-ws test-github test-github-real test-github-write test-github-write-real test-github-cache test-mcp test-mcp-github test-mcp-shell test-options test-shell-ro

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

all: $(BUILD_DIR)/base.apk $(BUILD_DIR)/goRO.apk $(BUILD_DIR)/goRW.apk $(BUILD_DIR)/webRO.apk $(BUILD_DIR)/webRW.apk  ## Build all 5 APKs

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
	@mkdir -p app/android/app/src/main/java/com/x2v0/goshell app/android/app/src/main/jniLibs/arm64-v8a app/android/app/src/main/java/dev/mtapi
	@cp android/BaseMainActivity.java android/ServerService.java android/ServerLauncher.java android/ImportHelper.java app/android/app/src/main/java/com/x2v0/goshell/
	@cp android/AndroidAPI.java android/AndroidApiImpl.java android/JavaBridge.java android/AndroidPermissions.java android/DiagLog.java app/android/app/src/main/java/dev/mtapi/
	@cp android/MainActivity.headless.java app/android/app/src/main/java/com/x2v0/goshell/MainActivity.java
	@cp android/AndroidManifest.headless.xml app/android/app/src/main/AndroidManifest.xml

stage-web:  ## Stage Java sources for web (webRO/webRW)
	@rm -rf app/android/app/src/main/java/com/x2v0/goshell
	@mkdir -p app/android/app/src/main/java/com/x2v0/goshell app/android/app/src/main/jniLibs/arm64-v8a app/android/app/src/main/java/dev/mtapi
	@cp android/BaseMainActivity.java android/ServerService.java android/ServerLauncher.java android/ImportHelper.java app/android/app/src/main/java/com/x2v0/goshell/
	@cp android/AndroidAPI.java android/AndroidApiImpl.java android/JavaBridge.java android/AndroidPermissions.java android/DiagLog.java app/android/app/src/main/java/dev/mtapi/
	@cp android/MainActivity.web.java app/android/app/src/main/java/com/x2v0/goshell/MainActivity.java
	@cp android/AndroidManifest.web.xml app/android/app/src/main/AndroidManifest.xml

# ---- Demo (just install) ----
inspect:  ## Inspect all 5 APKs via wta inspect --json (rule #22)
	@for f in build/base.apk build/goRO.apk build/goRW.apk build/webRO.apk build/webRW.apk; do \
		echo "=== $$f ==="; \
		wta inspect "$$f" --json || exit 1; \
	done

verify:  ## Verify 5 APKs: versionCode=3, versionName=0.1.8, 4 unique jniLibs sha256
	@python3 tests/verify_apks.py

release: clean all verify inspect  ## Clean, build 5 APK, verify, inspect
	@echo "✅ release: 5 APK built + verified + inspected"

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
tests: test-unit test-goRO test-goRW test-webRO test-webRW test-ipc test-token test-contract test-idem test-sse test-events test-ws test-github test-github-write test-github-cache test-mcp test-mcp-github test-mcp-shell test-shell-ro test-options  ## Run all (Go unit + Python integration)tests-web: test-webRO test-webRW  ## Run web tests onlytest-unit:  ## Run Go unit tests (all 4 variants: RO, RW, webRO, webRW)
	@echo "=== go test (headless RO) ==="
	@cd app/go && go test -count=1 ./cmd/server/
	@echo "=== go test (headless RW) ==="
	@cd app/go && go test -count=1 -tags rw ./cmd/server/
	@echo "=== go test (web RO) ==="
	@cd app/go && go test -count=1 -tags web ./cmd/server/
	@echo "=== go test (web RW) ==="
	@cd app/go && go test -count=1 -tags "rw web" ./cmd/server/

test-goRO: $(BUILD_DIR)/server_ro  ## Test goRO (RO: POST -> 405)
	@echo "=== Testing goRO ==="
	@ps aux | awk '/[b]uild\/server_ro/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_ro -port 8334 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@EXPECT_RO=1 python3 tests/test_api.py 8334 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-goRW: $(BUILD_DIR)/server_rw  ## Test goRW (RW: POST -> 200, mock SAF)
	@echo "=== Testing goRW (with Mock SAF) ==="
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 1
	@$(BUILD_DIR)/server_rw -port 8335 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/test_api.py 8335 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-webRO: $(BUILD_DIR)/server_web_ro  ## Test webRO (web UI + RO: POST -> 405)
	@echo "=== Testing webRO ==="
	@ps aux | awk '/[b]uild\/server_web_ro/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_web_ro -port 8336 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@EXPECT_RO=1 EXPECT_WEB=1 python3 tests/test_api.py 8336 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-webRW: $(BUILD_DIR)/server_web_rw  ## Test webRW (web UI + RW: POST -> 200)
	@echo "=== Testing webRW (with Mock SAF) ==="
	@ps aux | awk '/[b]uild\/server_web_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 1
	@$(BUILD_DIR)/server_web_rw -port 8337 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@EXPECT_WEB=1 python3 tests/test_api.py 8337 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-ipc:  ## Run IPC v1 RED tests (probe_java + bridge_api, BUG-010..013)
	@echo "=== probe_java (safHandle/handleLocal) ==="
	@python3 tests/probe_java.py
	@echo "=== bridge_api (Go safblob + Java handleLocal) ==="
	@python3 tests/bridge_api.py

test-token:  ## BUG-015: пустой token -> отказ старта (SRS API-03)
	@python3 tests/token_required.py

test-contract: $(BUILD_DIR)/server_ro  ## API contract (BUG-016: 405/404/options)
	@ps aux | awk '/[b]uild\/server_ro/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_ro -port 8338 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/api_contract.py 8338 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-idem: $(BUILD_DIR)/server_rw  ## BUG-014: requestId + журнал идемпотентности
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 0.5
	@$(BUILD_DIR)/server_rw -port 8339 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/write_idempotency.py 8339 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-sse: $(BUILD_DIR)/server_rw  ## SSE /api/events + Emit on Save (UC-1)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 0.5
	@$(BUILD_DIR)/server_rw -port 8340 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/events_sse.py 8340 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-events: $(BUILD_DIR)/server_rw  ## UC-2..UC-8: универсальные свойства Bus (replay/topic/long-poll/multi/slow/auth/ring)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 0.5
	@$(BUILD_DIR)/server_rw -port 8341 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/events_uc.py 8341 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-ws: $(BUILD_DIR)/server_rw  ## UC-WS-1..15: WebSocket (stdlib, zero deps)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 0.5
	@$(BUILD_DIR)/server_rw -port 8342 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/ws_uc.py 8342 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-github: $(BUILD_DIR)/server_ro  ## GitHub Repository (mock API, GITHUB_TOKEN env)
	@ps aux | awk '/[b]uild\/server_ro/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@GITHUB_API_BASE=http://127.0.0.1:8343 GITHUB_TOKEN=test $(BUILD_DIR)/server_ro -port 8344 -token $(TOKEN) -storage-url github://owner/repo?branch=main > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/github_repo.py 8343 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-github-real: $(BUILD_DIR)/server_ro  ## GitHub: реальный x2v0/goshell (сеть, GITHUB_TOKEN опц.)
	@ps aux | awk '/[b]uild\/server_ro/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_ro -port 8346 -token $(TOKEN) -storage-url github://x2v0/goshell?branch=main > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/github_goshell.py 8346 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-github-write: $(BUILD_DIR)/server_rw  ## GitHub Write: Save -> PUT /contents/{path} (mock API, GITHUB_TOKEN env)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@GITHUB_API_BASE=http://127.0.0.1:8352 GITHUB_TOKEN=test $(BUILD_DIR)/server_rw -port 8353 -token $(TOKEN) -storage-url github://owner/repo?branch=main > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/github_write.py 8352 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-github-write-real: $(BUILD_DIR)/server_rw  ## GitHub Write real: commit в ветку goshell-test (сеть, GITHUB_TOKEN env)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_rw -port 8354 -token $(TOKEN) -storage-url 'github://x2v0/goshell?branch=goshell-test' > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/github_real_write.py 8354 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-github-cache: $(BUILD_DIR)/server_rw  ## GitHub cache: TTL 60s, List из кэша, Save инвалидирует (mock, port 8355/8356)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@GITHUB_API_BASE=http://127.0.0.1:8355 GITHUB_TOKEN=test $(BUILD_DIR)/server_rw -port 8356 -token $(TOKEN) -storage-url github://owner/repo?branch=main > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/github_cache.py 8355 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-mcp: $(BUILD_DIR)/server_rw  ## MCP /mcp (JSON-RPC 2.0 stateless 2026-07-28): discover, tools, file_* (port 8357)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@ps aux | awk '/[b]uild\/mock_saf/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@cd tests/mock_saf && go build -o ../../$(BUILD_DIR)/mock_saf main.go
	@$(BUILD_DIR)/mock_saf > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/mock_saf.pid
	@sleep 0.5
	@$(BUILD_DIR)/server_rw -port 8357 -token $(TOKEN) -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/mcp_uc.py 8357 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && kill `cat $(BUILD_DIR)/mock_saf.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/mock_saf.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/mock_saf.pid

test-mcp-github: $(BUILD_DIR)/server_rw  ## MCP GitHub: ghRepos (2 repo) + github_* (mock, port 8358/8359)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@GITHUB_API_BASE=http://127.0.0.1:8358 GITHUB_TOKEN=test $(BUILD_DIR)/server_rw -port 8359 -token $(TOKEN) -gh owner/repo1,owner/repo2 > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/mcp_github.py 8358 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-mcp-shell: $(BUILD_DIR)/server_rw  ## MCP shell_exec: whitelist, deny, cwd, timeout, destructiveHint (port 8361/8362)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_rw -port 8361 -token $(TOKEN) -allow-shell > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@$(BUILD_DIR)/server_rw -port 8362 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server2.pid
	@sleep 1
	@python3 tests/mcp_shell.py 8361 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` `cat $(BUILD_DIR)/server2.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/server2.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/server2.pid

test-options: $(BUILD_DIR)/server_rw  ## Options: /api/options + server/discover (github/shell/storage) + tools/list (port 8363/8364)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@GITHUB_API_BASE=http://127.0.0.1:8360 GITHUB_TOKEN=test $(BUILD_DIR)/server_rw -port 8363 -token $(TOKEN) -gh owner/repo1 -allow-shell > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@$(BUILD_DIR)/server_rw -port 8364 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server2.pid
	@sleep 1
	@python3 tests/options_uc.py 8363 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` `cat $(BUILD_DIR)/server2.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@kill `cat $(BUILD_DIR)/server2.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid $(BUILD_DIR)/server2.pid

test-shell-ro: $(BUILD_DIR)/server_ro  ## BUG-021: server_ro -allow-shell -> log.Fatal (shell requires rw)
	@python3 tests/shell_ro_denied.py 8365 $(TOKEN)
