# test-misc.mk — остальные тесты (вынесено из Makefile)

tests: test-unit test-goRO test-goRW test-webRO test-webRW test-ipc test-token test-contract test-idem test-sse test-events test-ws test-github test-github-write test-github-cache test-mcp test-mcp-github test-mcp-shell test-shell-ro test-options test-mcp-android test-mcp-events test-mcp-ui test-bindings-events test-doctor  ## Run all (Go unit + Python integration)


test-bindings-events:  ## bindings_events: events.d.ts generated (W-2)
	@python3 tests/bindings_events.py

test-doctor:  ## doctor: env check (tools, files, versions)
	@python3 tests/doctor_ok.py
