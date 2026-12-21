# test-mcp.mk — MCP tests (включая android)

# server_host — host-сборка (GOOS=linux, !android -> android_mock.go)
$(BUILD_DIR)/server_host: $(GO_SRCS) | $(BUILD_DIR)
	@echo "=== Building server_host ==="
	@cd app/go && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags rw -trimpath -ldflags="-s -w" -o ../../$@ ./cmd/server

# test-mcp.mk — тесты mcp (вынесено из Makefile)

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

test-mcp-android: $(BUILD_DIR)/server_host  ## MCP android: android + android_methods (mock !android, port 8366)
	@ps aux | awk '/[b]uild\/server_host/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_host -port 8366 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/mcp_android.py 8366 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid
test-mcp-events: $(BUILD_DIR)/server_host  ## MCP events: emit_event + wait_for_event (Bus, port 8368)
	@ps aux | awk '/[b]uild\/server_host/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_host -port 8368 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/mcp_events.py 8368 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid


test-mcp-ui: $(BUILD_DIR)/server_host  ## MCP ui_*: 6 UI tools (webview-dbg CDP; port 8369)
	@ps aux | awk '/[b]uild\/server_host/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_host -port 8369 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/mcp_ui.py 8369 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

