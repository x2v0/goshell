# test-misc.mk — остальные тесты (вынесено из Makefile)

tests: test-unit test-goRO test-goRW test-webRO test-webRW test-ipc test-token test-contract test-idem test-sse test-events test-ws test-github test-github-write test-github-cache test-mcp test-mcp-github test-mcp-shell test-shell-ro test-options test-mcp-android test-mcp-events test-mcp-ui test-bindings-events test-doctor test-events-android test-shell-rest test-demo-pages test-reactive-ui  ## Run all (Go unit + Python integration)


test-bindings-events:  ## bindings_events: events.d.ts generated (W-2)
	@python3 tests/bindings_events.py

test-doctor:  ## doctor: env check (tools, files, versions)
	@python3 tests/doctor_ok.py


test-events-android: $(BUILD_DIR)/server_host  ## Android events (polling): battery/network/theme/screen-lock/low-memory (port 8370)
	@ps aux | awk '/[b]uild\/server_host/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_host -port 8370 -token $(TOKEN) -poll-events -poll-interval 1s > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1.5
	@python3 tests/events_android.py 8370 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid


test-demo-pages:  ## demo_pages: docs/demo/ (GitHub Pages mock demo)
	@python3 tests/demo_pages.py


test-reactive-ui:  ## reactive_ui: EventSource (SSE) for log/file, FakeEventSource in mock.js
	@python3 tests/reactive_ui.py


test-shell-rest: $(BUILD_DIR)/server_rw  ## /shell REST: POST /shell (whitelist, deny, cwd, timeout; port 8371)
	@ps aux | awk '/[b]uild\/server_rw/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_rw -port 8371 -token $(TOKEN) -allow-shell > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/shell_rest.py 8371 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid
