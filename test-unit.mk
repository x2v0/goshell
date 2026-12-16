# test-unit.mk — Go unit tests (4 variants)

test-unit:  ## Run Go unit tests (all 4 variants: RO, RW, webRO, webRW)
	@echo "=== go test (headless RO) ==="
	@cd app/go && go test -count=1 ./cmd/server/
	@echo "=== go test (headless RW) ==="
	@cd app/go && go test -count=1 -tags rw ./cmd/server/
	@echo "=== go test (web RO) ==="
	@cd app/go && go test -count=1 -tags web ./cmd/server/
	@echo "=== go test (web RW) ==="
	@cd app/go && go test -count=1 -tags "rw web" ./cmd/server/
