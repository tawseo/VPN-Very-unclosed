import { app, BrowserWindow, ipcMain, Menu } from 'electron';
import * as path from 'path';
import { VPNClient } from './vpn/client';
import { CTRUManager } from './ctru/manager';

let mainWindow: BrowserWindow | null = null;
let vpnClient: VPNClient | null = null;

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 900,
    height: 700,
    webPreferences: {
      nodeIntegration: true,
      contextIsolation: false,
    },
    title: 'TorrentVPN',
    resizable: true,
  });

  // Load the app UI
  mainWindow.loadFile(path.join(__dirname, '../ui/index.html'));

  // Create menu
  const menu = Menu.buildFromTemplate([
    {
      label: 'File',
      submenu: [
        {
          label: 'Import CTRU',
          click: () => {
            mainWindow?.webContents.send('menu-import-ctru');
          },
        },
        {
          label: 'Exit',
          click: () => {
            app.quit();
          },
        },
      ],
    },
    {
      label: 'Connection',
      submenu: [
        {
          label: 'Connect',
          click: () => {
            mainWindow?.webContents.send('menu-connect');
          },
        },
        {
          label: 'Disconnect',
          click: () => {
            mainWindow?.webContents.send('menu-disconnect');
          },
        },
      ],
    },
    {
      label: 'Help',
      submenu: [
        {
          label: 'About',
          click: () => {
            mainWindow?.webContents.send('menu-about');
          },
        },
      ],
    },
  ]);
  Menu.setApplicationMenu(menu);

  mainWindow.on('closed', () => {
    mainWindow = null;
  });
}

app.whenReady().then(() => {
  createWindow();

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow();
    }
  });
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

// IPC Handlers

ipcMain.handle('import-ctru', async (event, filePath: string, password: string) => {
  try {
    const ctruManager = new CTRUManager();
    const ctru = await ctruManager.import(filePath, password);
    return { success: true, data: ctru };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
});

ipcMain.handle('connect-vpn', async (event, config: any) => {
  try {
    vpnClient = new VPNClient(config);
    await vpnClient.connect();
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
});

ipcMain.handle('disconnect-vpn', async () => {
  try {
    if (vpnClient) {
      await vpnClient.disconnect();
      vpnClient = null;
    }
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
});

ipcMain.handle('get-status', async () => {
  if (!vpnClient) {
    return { connected: false };
  }
  return vpnClient.getStatus();
});

ipcMain.handle('provision-server', async (event, serverConfig: any) => {
  try {
    // This would trigger remote server provisioning
    // For now, return a placeholder
    return { success: true, message: 'Server provisioning started' };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
});
