# test-web.mk — тесты web (вынесено из Makefile)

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

