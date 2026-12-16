# test-go.mk — тесты go (вынесено из Makefile)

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

