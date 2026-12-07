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
