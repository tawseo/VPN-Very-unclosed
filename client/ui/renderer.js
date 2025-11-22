const { ipcRenderer } = require('electron');

let currentConfig = null;
let statusInterval = null;

// DOM Elements
const statusEl = document.getElementById('status');
const statusText = document.getElementById('status-text');
const serverEl = document.getElementById('server');
const usernameEl = document.getElementById('username');
const bytesRxEl = document.getElementById('bytes-rx');
const bytesTxEl = document.getElementById('bytes-tx');
const logContent = document.getElementById('log-content');

const btnConnect = document.getElementById('btn-connect');
const btnDisconnect = document.getElementById('btn-disconnect');

// Tab switching
document.querySelectorAll('.tab').forEach(tab => {
  tab.addEventListener('click', () => {
    const tabName = tab.dataset.tab;

    document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
    document.querySelectorAll('.tab-panel').forEach(p => p.classList.remove('active'));

    tab.classList.add('active');
    document.getElementById(`tab-${tabName}`).classList.add('active');
  });
});

// Import CTRU form
document.getElementById('import-form').addEventListener('submit', async (e) => {
  e.preventDefault();

  const fileInput = document.getElementById('ctru-file');
  const password = document.getElementById('ctru-password').value;

  if (!fileInput.files[0]) {
    addLog('Please select a CTRU file', 'error');
    return;
  }

  const filePath = fileInput.files[0].path;
  addLog(`Importing CTRU file: ${filePath}`);

  const result = await ipcRenderer.invoke('import-ctru', filePath, password);

  if (result.success) {
    currentConfig = {
      server: result.data.server,
      certificates: result.data.certificates,
      username: result.data.username,
    };

    document.getElementById('server-host').value = result.data.server.host;
    document.getElementById('server-port').value = result.data.server.port;

    addLog('CTRU file imported successfully', 'success');
    addLog(`Username: ${result.data.username}`);

    // Switch to connection tab
    document.querySelector('[data-tab="connection"]').click();
  } else {
    addLog(`Import failed: ${result.error}`, 'error');
  }
});

// Connect button
btnConnect.addEventListener('click', async () => {
  if (!currentConfig) {
    addLog('Please import a CTRU file first', 'error');
    return;
  }

  addLog('Connecting to VPN server...');
  setStatus('connecting', 'Connecting...');

  const result = await ipcRenderer.invoke('connect-vpn', currentConfig);

  if (result.success) {
    addLog('Connected to VPN server', 'success');
    setStatus('connected', 'Connected');
    btnConnect.disabled = true;
    btnDisconnect.disabled = false;

    // Start status updates
    statusInterval = setInterval(updateStatus, 1000);
  } else {
    addLog(`Connection failed: ${result.error}`, 'error');
    setStatus('disconnected', 'Disconnected');
  }
});

// Disconnect button
btnDisconnect.addEventListener('click', async () => {
  addLog('Disconnecting...');

  const result = await ipcRenderer.invoke('disconnect-vpn');

  if (result.success) {
    addLog('Disconnected from VPN server');
    setStatus('disconnected', 'Disconnected');
    btnConnect.disabled = false;
    btnDisconnect.disabled = true;

    // Stop status updates
    if (statusInterval) {
      clearInterval(statusInterval);
      statusInterval = null;
    }

    // Reset stats
    serverEl.textContent = '-';
    usernameEl.textContent = '-';
    bytesRxEl.textContent = '0 B';
    bytesTxEl.textContent = '0 B';
  } else {
    addLog(`Disconnect failed: ${result.error}`, 'error');
  }
});

// Provision server form
document.getElementById('provision-form').addEventListener('submit', async (e) => {
  e.preventDefault();

  const config = {
    host: document.getElementById('provision-host').value,
    username: document.getElementById('provision-username').value,
    password: document.getElementById('provision-password').value,
  };

  addLog('Starting server provisioning...');

  const result = await ipcRenderer.invoke('provision-server', config);

  if (result.success) {
    addLog('Server provisioning completed', 'success');
  } else {
    addLog(`Provisioning failed: ${result.error}`, 'error');
  }
});

// Update status
async function updateStatus() {
  const status = await ipcRenderer.invoke('get-status');

  if (status.connected) {
    serverEl.textContent = status.server;
    usernameEl.textContent = status.username;
    bytesRxEl.textContent = formatBytes(status.bytesReceived);
    bytesTxEl.textContent = formatBytes(status.bytesSent);
  }
}

// Set status
function setStatus(state, text) {
  statusEl.className = `status ${state}`;
  statusText.textContent = text;
}

// Add log entry
function addLog(message, type = 'info') {
  const timestamp = new Date().toLocaleTimeString();
  const entry = document.createElement('div');
  entry.className = `log-entry log-${type}`;
  entry.innerHTML = `<span class="log-timestamp">[${timestamp}]</span>${message}`;
  logContent.appendChild(entry);
  logContent.scrollTop = logContent.scrollHeight;
}

// Format bytes
function formatBytes(bytes) {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
}

// Initial log
addLog('TorrentVPN Client started');
addLog('Import a CTRU file or provision a new server to get started');
