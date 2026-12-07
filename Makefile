.PHONY: all clean base goRO goRW webRO webRW

all: webRW goRW

clean:
	rm -rf build/*
	rm -rf app/android/app/src/main/java/com/x2v0/goshell/*
	rm -rf app/android/app/src/main/jniLibs/*
	rm -f app/android/app/src/main/AndroidManifest.xml

PKG_DIR = app/android/app/src/main/java/com/x2v0/goshell
JNI_DIR = app/android/app/src/main/jniLibs/arm64-v8a

# 0. Базовый пустой APK
base:
	@echo "=== Building base.apk ==="
	@mkdir -p build
	@wta build -c wta-base.yaml -out build/base.apk

prepare_java:
	@mkdir -p $(PKG_DIR) $(JNI_DIR)
	@cp android/BaseMainActivity.java $(PKG_DIR)/
	@cp android/ServerService.java $(PKG_DIR)/
	@cp android/ServerLauncher.java $(PKG_DIR)/
	@cp android/ImportHelper.java $(PKG_DIR)/

# 1. goRO на базе base.apk
goRO: base prepare_java
	@echo "=== Building goRO (Headless Read-Only) ==="
	@cp android/MainActivity.headless.java $(PKG_DIR)/MainActivity.java
	@cp android/AndroidManifest.headless.xml app/android/app/src/main/AndroidManifest.xml
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../../build/server_ro ./cmd/server
	@cp build/server_ro $(JNI_DIR)/libgoshell-server.so
	@wta build -c wta-goRO.yaml -out build/goRO.apk

# 2. goRW на базе goRO.apk
goRW: goRO prepare_java
	@echo "=== Building goRW (Headless Read-Write) ==="
	@cp android/MainActivity.headless.java $(PKG_DIR)/MainActivity.java
	@cp android/AndroidManifest.headless.xml app/android/app/src/main/AndroidManifest.xml
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags rw -trimpath -ldflags="-s -w" -o ../../build/server_rw ./cmd/server
	@cp build/server_rw $(JNI_DIR)/libgoshell-server.so
	@wta build -c wta-goRW.yaml -out build/goRW.apk

# 3. webRO на базе goRO.apk
webRO: goRO prepare_java
	@echo "=== Building webRO (WebView Read-Only) ==="
	@cp android/MainActivity.web.java $(PKG_DIR)/MainActivity.java
	@cp android/AndroidManifest.web.xml app/android/app/src/main/AndroidManifest.xml
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags web -trimpath -ldflags="-s -w" -o ../../build/server_web_ro ./cmd/server
	@cp build/server_web_ro $(JNI_DIR)/libgoshell-server.so
	@wta build -c wta-webRO.yaml -out build/webRO.apk

# 4. webRW на базе webRO.apk
webRW: webRO prepare_java
	@echo "=== Building webRW (WebView Read-Write) ==="
	@cp android/MainActivity.web.java $(PKG_DIR)/MainActivity.java
	@cp android/AndroidManifest.web.xml app/android/app/src/main/AndroidManifest.xml
	@cd app/go && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags "rw web" -trimpath -ldflags="-s -w" -o ../../build/server_web_rw ./cmd/server
	@cp build/server_web_rw $(JNI_DIR)/libgoshell-server.so
	@wta build -c wta-webRW.yaml -out build/webRW.apk


.PHONY: test-goRO test-goRW demo-webRO demo-webRW tests

tests: test-goRO test-goRW

test-goRO: goRO
	@echo "=== Testing goRO ==="
	@cd app/go && go build -o ../../build/server_test_ro ./cmd/server
	@./build/server_test_ro -port 8334 -token secret123 > /dev/null 2>&1 & echo $$! > build/server.pid
	@sleep 1
	@python3 tests/test_api.py 8334 secret123 || (kill `cat build/server.pid` && exit 1)
	@kill `cat build/server.pid` 2>/dev/null || true
	@rm -f build/server.pid

test-goRW: goRW
	@echo "=== Testing goRW (with Mock SAF) ==="
	@cd tests/mock_saf && go build -o ../../build/mock_saf main.go
	@./build/mock_saf > /dev/null 2>&1 & echo $$! > build/mock_saf.pid
	@sleep 1
	@cd app/go && go build -tags rw -o ../../build/server_test_rw ./cmd/server
	@./build/server_test_rw -port 8335 -token secret123 -storage-url safblob://app/test > /dev/null 2>&1 & echo $$! > build/server.pid
	@sleep 1
	@python3 tests/test_api.py 8335 secret123 || (kill `cat build/server.pid` && kill `cat build/mock_saf.pid` && exit 1)
	@kill `cat build/server.pid` 2>/dev/null || true
	@kill `cat build/mock_saf.pid` 2>/dev/null || true
	@rm -f build/server.pid build/mock_saf.pid

demo-webRO: webRO
	@echo "=== Installing webRO ==="
	@termux-open build/webRO.apk

demo-webRW: webRW
	@echo "=== Installing webRW ==="
	@termux-open build/webRW.apk

demo-goRO: goRO
	@echo "=== Installing goRO (headless RO) ==="
	@termux-open build/goRO.apk

demo-goRW: goRW
	@echo "=== Installing goRW (headless RW) ==="
	@termux-open build/goRW.apk
