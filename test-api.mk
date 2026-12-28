# test-api.mk — тесты api (вынесено из Makefile)

test-ipc:  ## Run IPC v1 RED tests (probe_java + bridge_api, BUG-010..013)
	@echo "=== probe_java (safHandle/handleLocal) ==="
	@python3 tests/probe_java.py
	@echo "=== bridge_api (Go safblob + Java handleLocal) ==="
	@python3 tests/bridge_api.py

test-token: $(BUILD_DIR)/server_roF  ## BUG-015: пустой token -> отказ старта (SRS API-03)
	@python3 tests/token_required.py

test-contract: $(BUILD_DIR)/server_roF  ## API contract (BUG-016: 405/404/options)
	@ps aux | awk '/[b]uild\/server_roF/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_roF -port 8338 -token $(TOKEN) > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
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

test-shell-ro: $(BUILD_DIR)/server_roF  ## BUG-021: server_roF -allow-shell -> log.Fatal (shell requires rw)
	@python3 tests/shell_ro_denied.py 8365 $(TOKEN)

