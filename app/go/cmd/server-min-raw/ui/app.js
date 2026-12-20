async function run(url) {
  const out = document.getElementById('out');
  out.textContent = 'Executing ' + url + '...';
  out.style.color = 'var(--text)';
  try {
    const res = await fetch(url);
    const text = await res.text();
    out.style.color = res.ok ? 'var(--success)' : 'var(--danger)';
    out.textContent = 'HTTP ' + res.status + '\n\n' + text;
  } catch (e) {
    out.style.color = 'var(--danger)';
    out.textContent = 'Error: ' + e;
  }
}
