import { app, BrowserWindow, ipcMain, Menu, Tray, nativeImage, shell, dialog, Notification } from 'electron';
import * as path from 'path';
import { VPNClient } from './vpn/client';
import { CTRUManager } from './ctru/manager';

let mainWindow: BrowserWindow | null = null;
let vpnClient: VPNClient | null = null;
let tray: Tray | null = null;

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 980,
    height: 720,
    minWidth: 800,
    minHeight: 600,
    webPreferences: {
      nodeIntegration: true,
      contextIsolation: false,
    },
    title: 'TorrentVPN',
    titleBarStyle: 'hiddenInset', // macOS native titlebar
    vibrancy: 'sidebar', // macOS blur effect
    backgroundColor: '#f5f5f7',
    show: false,
  });

  // Load the app UI
  mainWindow.loadFile(path.join(__dirname, '../ui/index.html'));

  // Show window when ready
  mainWindow.once('ready-to-show', () => {
    mainWindow?.show();
  });

  // Create application menu
  createMenu();

  // Create tray icon
  createTray();

  mainWindow.on('closed', () => {
    mainWindow = null;
  });

  // Handle window close (minimize to tray on macOS)
  mainWindow.on('close', (event) => {
    if (process.platform === 'darwin' && !(app as any).isQuitting) {
      event.preventDefault();
      mainWindow?.hide();
    }
  });
}

function createMenu() {
  const isMac = process.platform === 'darwin';

  const template: any[] = [
    ...(isMac ? [{
      label: app.name,
      submenu: [
        { label: 'About TorrentVPN', selector: 'orderFrontStandardAboutPanel:' },
        { type: 'separator' },
        {
          label: 'Preferences...',
          accelerator: 'Cmd+,',
          click: () => {
            mainWindow?.webContents.send('menu-preferences');
          }
        },
        { type: 'separator' },
        { label: 'Services', submenu: [] },
        { type: 'separator' },
        { label: 'Hide TorrentVPN', accelerator: 'Cmd+H', role: 'hide' },
        { label: 'Hide Others', accelerator: 'Cmd+Alt+H', role: 'hideOthers' },
        { label: 'Show All', role: 'unhide' },
        { type: 'separator' },
        { label: 'Quit TorrentVPN', accelerator: 'Cmd+Q', click: () => {
          (app as any).isQuitting = true;
          app.quit();
        }}
      ]
    }] : []),
    {
      label: 'File',
      submenu: [
        {
          label: 'Import CTRU File...',
          accelerator: 'CmdOrCtrl+O',
          click: async () => {
            const result = await dialog.showOpenDialog(mainWindow!, {
              properties: ['openFile'],
              filters: [
                { name: 'CTRU Files', extensions: ['ctru'] },
                { name: 'All Files', extensions: ['*'] }
              ]
            });

            if (!result.canceled && result.filePaths.length > 0) {
              mainWindow?.webContents.send('import-ctru-file', result.filePaths[0]);
            }
          },
        },
        { type: 'separator' },
        isMac ? { label: 'Close', accelerator: 'Cmd+W', role: 'close' } : { label: 'Exit', role: 'quit' }
      ],
    },
    {
      label: 'Connection',
      submenu: [
        {
          label: 'Connect',
          accelerator: 'CmdOrCtrl+K',
          click: () => {
            mainWindow?.webContents.send('menu-connect');
          },
        },
        {
          label: 'Disconnect',
          accelerator: 'CmdOrCtrl+D',
          click: () => {
            mainWindow?.webContents.send('menu-disconnect');
          },
        },
        { type: 'separator' },
        {
          label: 'Server Status',
          click: () => {
            mainWindow?.webContents.send('menu-status');
          },
        },
      ],
    },
    {
      label: 'Edit',
      submenu: [
        { label: 'Undo', accelerator: 'CmdOrCtrl+Z', role: 'undo' },
        { label: 'Redo', accelerator: 'Shift+CmdOrCtrl+Z', role: 'redo' },
        { type: 'separator' },
        { label: 'Cut', accelerator: 'CmdOrCtrl+X', role: 'cut' },
        { label: 'Copy', accelerator: 'CmdOrCtrl+C', role: 'copy' },
        { label: 'Paste', accelerator: 'CmdOrCtrl+V', role: 'paste' },
        { label: 'Select All', accelerator: 'CmdOrCtrl+A', role: 'selectAll' },
      ],
    },
    {
      label: 'View',
      submenu: [
        { label: 'Reload', accelerator: 'CmdOrCtrl+R', role: 'reload' },
        { label: 'Toggle Developer Tools', accelerator: 'Alt+CmdOrCtrl+I', role: 'toggleDevTools' },
        { type: 'separator' },
        { label: 'Actual Size', accelerator: 'CmdOrCtrl+0', role: 'resetZoom' },
        { label: 'Zoom In', accelerator: 'CmdOrCtrl+Plus', role: 'zoomIn' },
        { label: 'Zoom Out', accelerator: 'CmdOrCtrl+-', role: 'zoomOut' },
        { type: 'separator' },
        { label: 'Toggle Full Screen', accelerator: isMac ? 'Ctrl+Cmd+F' : 'F11', role: 'togglefullscreen' },
      ],
    },
    {
      label: 'Window',
      submenu: [
        { label: 'Minimize', accelerator: 'CmdOrCtrl+M', role: 'minimize' },
        { label: 'Zoom', role: 'zoom' },
        ...(isMac ? [
          { type: 'separator' },
          { label: 'Bring All to Front', role: 'front' }
        ] : [])
      ],
    },
    {
      label: 'Help',
      submenu: [
        {
          label: 'Documentation',
          click: async () => {
            await shell.openExternal('https://github.com/tawseo/VPN-Very-unclosed/docs');
          },
        },
        {
          label: 'Report Issue',
          click: async () => {
            await shell.openExternal('https://github.com/tawseo/VPN-Very-unclosed/issues');
          },
        },
        { type: 'separator' },
        {
          label: 'About TorrentVPN',
          click: () => {
            dialog.showMessageBox(mainWindow!, {
              type: 'info',
              title: 'About TorrentVPN',
              message: 'TorrentVPN v0.1.0',
              detail: 'Decentralized VPN Alternative\n\nBuilt with military-grade encryption and torrent protocol technology.\n\n© 2025 TorrentVPN',
            });
          },
        },
      ],
    },
  ];

  const menu = Menu.buildFromTemplate(template);
  Menu.setApplicationMenu(menu);
}

function createTray() {
  // Create a simple tray icon from text (for now - you can replace with actual icon)
  const icon = nativeImage.createEmpty();
  tray = new Tray(icon);

  const contextMenu = Menu.buildFromTemplate([
    {
      label: 'Show TorrentVPN',
      click: () => {
        mainWindow?.show();
      }
    },
    { type: 'separator' },
    {
      label: 'Connect',
      click: () => {
        mainWindow?.webContents.send('menu-connect');
      }
    },
    {
      label: 'Disconnect',
      click: () => {
        mainWindow?.webContents.send('menu-disconnect');
      }
    },
    { type: 'separator' },
    {
      label: 'Quit',
      click: () => {
        (app as any).isQuitting = true;
        app.quit();
      }
    }
  ]);

  tray.setToolTip('TorrentVPN - Disconnected');
  tray.setContextMenu(contextMenu);

  // Click tray icon to show window
  tray.on('click', () => {
    mainWindow?.show();
  });
}

app.whenReady().then(() => {
  createWindow();

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow();
    } else {
      mainWindow?.show();
    }
  });
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

app.on('before-quit', async () => {
  // Disconnect VPN before quitting
  if (vpnClient) {
    await vpnClient.disconnect();
  }
});

// IPC Handlers

ipcMain.handle('import-ctru', async (event, filePath: string, password: string) => {
  try {
    const ctruManager = new CTRUManager();
    const ctru = await ctruManager.import(filePath, password);

    // Show success notification
    new Notification({
      title: 'CTRU Imported',
      body: `Successfully imported credentials for ${ctru.username}`,
    }).show();

    return { success: true, data: ctru };
  } catch (error: any) {
    // Show error notification
    new Notification({
      title: 'Import Failed',
      body: error.message,
    }).show();

    return { success: false, error: error.message };
  }
});

ipcMain.handle('connect-vpn', async (event, config: any) => {
  try {
    vpnClient = new VPNClient(config);

    vpnClient.on('connected', () => {
      new Notification({
        title: 'VPN Connected',
        body: `Connected to ${config.server.host}`,
      }).show();

      // Update tray icon
      tray?.setToolTip(`TorrentVPN - Connected to ${config.server.host}`);
    });

    vpnClient.on('disconnected', () => {
      new Notification({
        title: 'VPN Disconnected',
        body: 'Disconnected from VPN server',
      }).show();

      // Update tray icon
      tray?.setToolTip('TorrentVPN - Disconnected');
    });

    vpnClient.on('error', (error: Error) => {
      new Notification({
        title: 'VPN Error',
        body: error.message,
      }).show();
    });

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
    new Notification({
      title: 'Server Provisioning',
      body: 'Server provisioning started...',
    }).show();

    return { success: true, message: 'Server provisioning started' };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
});
