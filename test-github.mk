# test-github.mk — тесты github (вынесено из Makefile)

test-github: $(BUILD_DIR)/server_roF  ## GitHub Repository (mock API, GITHUB_TOKEN env)
	@ps aux | awk '/[b]uild\/server_roF/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@GITHUB_API_BASE=http://127.0.0.1:8343 GITHUB_TOKEN=test $(BUILD_DIR)/server_roF -port 8344 -token $(TOKEN) -storage-url github://owner/repo?branch=main > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
	@sleep 1
	@python3 tests/github_repo.py 8343 $(TOKEN) || (kill `cat $(BUILD_DIR)/server.pid` && exit 1)
	@kill `cat $(BUILD_DIR)/server.pid` 2>/dev/null || true
	@rm -f $(BUILD_DIR)/server.pid

test-github-real: $(BUILD_DIR)/server_roF  ## GitHub: реальный x2v0/goshell (сеть, GITHUB_TOKEN опц.)
	@ps aux | awk '/[b]uild\/server_roF/ {print $$2}' | xargs -r kill -9 2>/dev/null || true
	@sleep 0.3
	@$(BUILD_DIR)/server_roF -port 8346 -token $(TOKEN) -storage-url github://x2v0/goshell?branch=main > /dev/null 2>&1 & echo $$! > $(BUILD_DIR)/server.pid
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

