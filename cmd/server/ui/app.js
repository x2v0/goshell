const token = window.API_TOKEN || "";
const headers = { "Authorization": "Bearer " + token };

// Tab switching
document.querySelectorAll('.nav-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.tab-content').forEach(t => t.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById('tab-' + btn.dataset.tab).classList.add('active');
    });
});

// Execute API from Overview buttons
async function runApi(type) {
    const out = document.getElementById('exec-output');
    out.style.color = "var(--text)";
    out.textContent = "Executing...";
    
    try {
        let url = '/api/' + type;
        let useHeaders = true;
        if (type === 'noauth') { url = '/api/options'; useHeaders = false; }
        
        const res = await fetch(url, { headers: useHeaders ? headers : {} });
        const text = await res.text();
        
        if (res.ok) out.style.color = "var(--success)";
        else out.style.color = "var(--danger)";
        
        out.textContent = `HTTP ${res.status}\n\n` + text;
    } catch (e) {
        out.textContent = "Error: " + e;
    }
}

// Load files (Table)
async function loadFiles() {
    try {
        const res = await fetch('/api/files', { headers });
        const data = await res.json();
        const tbody = document.querySelector('#files-table tbody');
        tbody.innerHTML = data.map(f => `
            <tr>
                <td>${f.Path}</td>
                <td>${f.Size} B</td>
                <td>${f.IsDir ? '📁 Dir' : '📄 File'}</td>
            </tr>
        `).join('');
    } catch (e) { console.error(e); }
}

// Load logs
async function loadLogs() {
    try {
        const res = await fetch('/api/logs', { headers });
        const data = await res.json();
        const out = document.getElementById('logs-output');
        out.textContent = data.logs || "No logs yet.";
        out.scrollTop = out.scrollHeight;
    } catch (e) {}
}

// Standalone Auth Test
document.getElementById('btn-test-auth').addEventListener('click', async () => {
    const out = document.getElementById('auth-output');
    out.style.color = "var(--text)";
    out.textContent = "Sending request...";
    try {
        const res = await fetch('/api/options');
        const text = await res.text();
        out.style.color = res.status === 401 ? "var(--success)" : "var(--danger)";
        out.textContent = `Status: ${res.status}\n\n${text}`;
    } catch (e) { out.textContent = "Error: " + e; }
});

// SAF Folder Picker
const btnPickSaf = document.getElementById('btn-pick-saf');
if (btnPickSaf) {
    btnPickSaf.addEventListener('click', () => {
        if (window.AndroidShell) {
            document.getElementById('saf-spinner').style.display = 'block';
            document.getElementById('btn-pick-saf').disabled = true;
            window.AndroidShell.chooseSafFolder();
        } else {
            alert("AndroidShell not available. Are you in a WebView?");
        }
    });
}

// Form state preservation
const editPath = document.getElementById('edit-path');
const editContent = document.getElementById('edit-content');

if (editPath && editContent) {
    // Restore saved state
    if (sessionStorage.getItem('edit-path')) editPath.value = sessionStorage.getItem('edit-path');
    if (sessionStorage.getItem('edit-content')) editContent.value = sessionStorage.getItem('edit-content');

    // Save state on input
    editPath.addEventListener('input', () => sessionStorage.setItem('edit-path', editPath.value));
    editContent.addEventListener('input', () => sessionStorage.setItem('edit-content', editContent.value));
}

// Save File (Write / Edit)
const btnSave = document.getElementById('btn-save');
if (btnSave) {
    btnSave.addEventListener('click', async () => {
        const path = editPath.value;
        const content = editContent.value;
        const out = document.getElementById('save-output');
        const spinner = document.getElementById('save-spinner');
        
        if (!path) { alert("Please enter a file path."); return; }
        
        out.style.display = 'none';
        spinner.style.display = 'block';
        btnSave.disabled = true;
        
        try {
            const res = await fetch('/api/files', {
                method: 'POST',
                headers: { ...headers, 'Content-Type': 'application/json' },
                body: JSON.stringify({ path: path, content: content })
            });
            
            spinner.style.display = 'none';
            btnSave.disabled = false;
            out.style.display = 'block';
            
            if (res.ok) {
                out.style.color = 'var(--success)';
                out.textContent = "✅ Saved successfully to: " + path + "\nSize: " + content.length + " bytes";
                loadFiles();
                sessionStorage.removeItem('edit-content'); // Очищаем только после успеха
                editContent.value = '';
            } else {
                out.style.color = 'var(--danger)';
                out.textContent = "❌ Server error (" + res.status + "): " + await res.text();
            }
        } catch (e) {
            spinner.style.display = 'none';
            btnSave.disabled = false;
            out.style.display = 'block';
            out.style.color = 'var(--danger)';
            out.textContent = "❌ Network error (server might be restarting): " + e;
        }
    });
}

// Init
loadFiles();
loadLogs();

// W-14: reactive file list updates via SSE (Bus event topic=file)
if (window.EventSource) {
  try {
    const esFiles = new EventSource('/api/events?topic=file');
    esFiles.addEventListener('file', () => { loadFiles(); });
    esFiles.addEventListener('error', () => { /* reconnect by browser */ });
  } catch (e) { /* no EventSource */ }
}
// W-14: reactive log updates via SSE (Bus event topic=log)
// Replaces polling — no setInterval.
if (window.EventSource) {
  try {
    const esLogs = new EventSource('/api/events?topic=log');
    esLogs.addEventListener('log', (e) => {
      try {
        const ev = JSON.parse(e.data);
        const out = document.getElementById('logs-output');
        if (out && ev && ev.data) {
          const line = (ev.data.line !== undefined) ? ev.data.line : JSON.stringify(ev.data);
          out.textContent += (out.textContent ? '\n' : '') + line;
          out.scrollTop = out.scrollHeight;
        }
      } catch (err) { /* ignore */ }
    });
    esLogs.addEventListener('error', () => { /* reconnect by browser */ });
  } catch (e) { /* no EventSource */ }
}

// Dev mode: hot reload on /api/dev-version change
if (window.GOSHELL_DEV) {
    let lastVer = null;
    setInterval(async () => {
        try {
            const r = await fetch('/api/dev-version');
            const v = await r.text();
            if (lastVer === null) { lastVer = v; return; }
            if (v !== lastVer) { location.reload(); }
        } catch (e) {}
    }, 1500);
}

// ---- wdbg (webview-dbg: __WEBVIEW_DBG__ — DOM/logs/net/eval) ----
(function(){
  var fab = document.getElementById('wdbg-fab');
  var panel = document.getElementById('wdbg-panel');
  if (!fab || !panel) return;
  var out = document.getElementById('wdbg-out');
  var evalRow = document.getElementById('wdbg-eval-row');
  var evalIn = document.getElementById('wdbg-eval-in');
  var evalBtn = document.getElementById('wdbg-eval-btn');
  var cur = 'dom';
  function dbg() { return window.__WEBVIEW_DBG__; }
  function render(tab) {
    cur = tab;
    if (!dbg()) { out.textContent = 'debug.js not loaded'; return; }
    if (tab === 'dom') { try { out.textContent = JSON.stringify(dbg().domTree(4), null, 2); } catch(e) { out.textContent = 'err: '+e; } }
    else if (tab === 'logs') { out.textContent = JSON.stringify(dbg().logs().slice(-50), null, 2); }
    else if (tab === 'net') { out.textContent = JSON.stringify(dbg().net().slice(-30), null, 2); }
    else if (tab === 'eval') { evalRow.style.display = 'flex'; out.textContent = 'Enter JS and press Run'; }
    if (tab !== 'eval') evalRow.style.display = 'none';
  }
  fab.addEventListener('click', function(){ var open = panel.style.display !== 'none'; panel.style.display = open ? 'none' : 'block'; if (!open) render(cur); });
  document.getElementById('wdbg-close').addEventListener('click', function(){ panel.style.display = 'none'; });
  panel.querySelectorAll('[data-wtab]').forEach(function(b){ b.addEventListener('click', function(){ render(b.dataset.wtab); }); });
  if (evalBtn) evalBtn.addEventListener('click', async function(){ if (!dbg()) { out.textContent = 'debug.js not loaded'; return; } try { var v = await dbg().eval(evalIn.value); out.textContent = typeof v === 'string' ? v : JSON.stringify(v, null, 2); } catch(e) { out.textContent = 'err: '+e; } });
})();

// ---- демо кубиков: Events/MCP/Android/Shell/DevTools/Mesh ----
async function jfetch(url, opts) { const r = await fetch(url, Object.assign({headers}, opts||{})); const t = await r.text(); return 'HTTP ' + r.status + '\n' + t; }
async function loadEvents() { const out = document.getElementById('events-output'); if (!out) return; out.textContent = 'SSE open...'; if (window.EventSource) { const es = new EventSource('/api/events?topic=*'); es.addEventListener('message', function(e){ out.textContent += '\n' + e.data; }); } else { out.textContent = 'no EventSource'; } }
async function mcpToolsList() { const out = document.getElementById('mcp-output'); if (!out) return; out.textContent = '...'; out.textContent = await jfetch('/mcp', {method:'POST', headers: Object.assign({}, headers, {'Content-Type':'application/json'}), body: JSON.stringify({jsonrpc:'2.0', id:1, method:'tools/list'})}); }
async function mcpCall(name, args) { const out = document.getElementById('mcp-output'); if (!out) return; out.textContent = '...'; out.textContent = await jfetch('/mcp', {method:'POST', headers: Object.assign({}, headers, {'Content-Type':'application/json'}), body: JSON.stringify({jsonrpc:'2.0', id:1, method:'tools/call', params:{name:name, arguments:args||{}}})}); }
async function andrCall(m) { const out = document.getElementById('andr-output'); if (!out) return; out.textContent = '...'; out.textContent = await jfetch('/api/andr/' + m); }
async function shellExec(cmd, args) { const out = document.getElementById('shell-output'); if (!out) return; out.textContent = '...'; out.textContent = await jfetch('/shell', {method:'POST', headers: Object.assign({}, headers, {'Content-Type':'application/json'}), body: JSON.stringify({cmd:cmd, args:args||[]})}); }
async function devtoolsJson() { const out = document.getElementById('devtools-output'); if (!out) return; out.textContent = '...'; out.textContent = await jfetch('/api/devtools/json'); }

