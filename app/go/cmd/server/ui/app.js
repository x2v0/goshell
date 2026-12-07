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

// Init
loadFiles();
loadLogs();
setInterval(loadLogs, 3000);
