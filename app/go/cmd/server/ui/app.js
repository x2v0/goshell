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
// W-14: reactive file list updates via SSE (Bus event topic=file)
if (window.EventSource) {
  try {
    const esFiles = new EventSource('/api/events?topic=file');
    esFiles.addEventListener('file', () => { loadFiles(); });
    esFiles.addEventListener('error', () => { /* reconnect by browser */ });
  } catch (e) { /* no EventSource */ }
}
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
// W-14: reactive log updates via SSE (Bus event topic=log)
// Replaces setInterval(loadLogs, 3000) — no polling.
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
