// Mock backend for goshell UI (used when ?mock=1 or window.GOSHELL_MOCK).
// Intercepts window.fetch and returns deterministic responses — no Go server needed.
(function () {
  const params = new URLSearchParams(location.search);
  if (!params.has('mock') && !window.GOSHELL_MOCK) return;
  window.GOSHELL_MOCK = true;

  const origFetch = window.fetch.bind(window);

  function jsonResponse(obj, status) {
    return new Response(JSON.stringify(obj), {
      status: status || 200,
      headers: { 'Content-Type': 'application/json' }
    });
  }
  function textResponse(text, status) {
    return new Response(text, {
      status: status || 200,
      headers: { 'Content-Type': 'text/plain' }
    });
  }

  const MOCK = {
    '/api/options': () => jsonResponse({
      root: 'content', mode: 'ro', variant: 'goRO', version: '0.1.8',
      endpoints: ['/api/logs', '/api/files', '/api/options', '/api/events', '/api/ws', '/mcp'],
      github: ['x2v0/goshell'],
      shell: { allow: false },
      storage: 'safblob'
    }),
    '/api/files': () => jsonResponse([
      { Path: 'README.md', Size: 1234, IsDir: false },
      { Path: 'BUGS.txt', Size: 5678, IsDir: false },
      { Path: 'docs', Size: 0, IsDir: true }
    ]),
    '/api/logs': () => jsonResponse({
      logs: 'mock: server started\nmock: listening on 127.0.0.1:8333\nmock: ready'
    }),
    '/api/dev-version': () => textResponse('static')
  };

  const MOCK_PREFIX = {
    '/andr/': (method) => jsonResponse({ method: method, ok: true, mock: true, value: 'mock-' + method }),
  };

  window.fetch = async function (input, init) {
    const url = (typeof input === 'string') ? input : (input && input.url) || '';
    const path = url.split('?')[0];

    // exact endpoints
    // POST /api/files (write) -> mock ok — BEFORE exact endpoints
    if (path === '/api/files' && init && init.method === 'POST') {
      return jsonResponse({ ok: true, mock: true });
    }

    if (MOCK[path]) {
      // special: /api/options without auth should return 401 for Auth Test
      const hdr = (init && init.headers) || {};
      const auth = hdr['Authorization'] || hdr['authorization'] || '';
      if (path === '/api/options' && !auth) {
        return textResponse('Unauthorized', 401);
      }
      return MOCK[path]();
    }

    // prefixes
    for (const pref in MOCK_PREFIX) {
      if (path.startsWith(pref)) {
        return MOCK_PREFIX[pref](path.slice(pref.length));
      }
    }

    // MCP: tools/list, tools/call, server/discover
    if (path === '/mcp') {
      let body = {};
      try { body = JSON.parse((init && init.body) || '{}'); } catch (e) {}
      const id = body.id || 1;
      if (body.method === 'tools/list') {
        return jsonResponse({ jsonrpc: '2.0', id: id, result: { tools: [
          { name: 'file_list' }, { name: 'file_read' }, { name: 'file_write' },
          { name: 'android' }, { name: 'android_methods' }, { name: 'shell_exec' }
        ] } });
      }
      if (body.method === 'server/discover') {
        return jsonResponse({ jsonrpc: '2.0', id: id, result: { protocolVersion: '2026-07-28', serverInfo: { name: 'goshell', version: '0.1.8' }, capabilities: { tools: {} } } });
      }
      if (body.method === 'tools/call') {
        return jsonResponse({ jsonrpc: '2.0', id: id, result: { content: [{ type: 'text', text: 'mock-ok: ' + ((body.params && body.params.name) || '?') }] } });
      }
      return jsonResponse({ jsonrpc: '2.0', id: id, error: { code: -32601, message: 'method not found: ' + body.method } });
    }


    // fallback: real fetch
    return origFetch(input, init);
  };
  // W-14: fake EventSource for mock mode (no real /api/events).
  // Keeps app.js reactive subscription working in GitHub Pages demo.
  if (!window.__MOCK_EVENTSOURCE__) {
    window.__MOCK_EVENTSOURCE__ = true;
    function FakeEventSource(url) {
      this.url = url;
      this.readyState = 1;
      this._listeners = {};
      const self = this;
      setTimeout(function () {
        if (typeof self.onopen === 'function') self.onopen({ type: 'open' });
      }, 0);
    }
    FakeEventSource.prototype.addEventListener = function (type, fn) {
      if (!this._listeners[type]) this._listeners[type] = [];
      this._listeners[type].push(fn);
    };
    FakeEventSource.prototype.removeEventListener = function (type, fn) {
      const arr = this._listeners[type] || [];
      const i = arr.indexOf(fn);
      if (i >= 0) arr.splice(i, 1);
    };
    FakeEventSource.prototype.close = function () {
      this.readyState = 2;
    };
    // fake emit (for tests / manual)
    FakeEventSource.prototype._emit = function (type, data) {
      const arr = this._listeners[type] || [];
      const ev = { type: type, data: JSON.stringify(data) };
      for (let i = 0; i < arr.length; i++) {
        try { arr[i](ev); } catch (e) {}
      }
    };
    window.EventSource = FakeEventSource;
  }
})();
