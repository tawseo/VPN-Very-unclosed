import * as tls from 'tls';
import * as fs from 'fs';
import { EventEmitter } from 'events';
import { Crypto } from '../crypto/crypto';

export interface VPNConfig {
  server: {
    host: string;
    port: number;
  };
  certificates: {
    ca: string;
    cert: string;
    key: string;
  };
  username: string;
}

export class VPNClient extends EventEmitter {
  private config: VPNConfig;
  private connection: tls.TLSSocket | null = null;
  private connected: boolean = false;
  private bytesReceived: number = 0;
  private bytesSent: number = 0;
  private crypto: Crypto;

  constructor(config: VPNConfig) {
    super();
    this.config = config;
    this.crypto = new Crypto();
  }

  async connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      const options: tls.ConnectionOptions = {
        host: this.config.server.host,
        port: this.config.server.port,
        ca: this.config.certificates.ca,
        cert: this.config.certificates.cert,
        key: this.config.certificates.key,
        minVersion: 'TLSv1.3' as any,
        rejectUnauthorized: true,
      };

      this.connection = tls.connect(options, () => {
        if (!this.connection?.authorized) {
          reject(new Error('Server certificate verification failed'));
          return;
        }

        this.connected = true;
        this.emit('connected');
        console.log('Connected to VPN server');
        resolve();
      });

      this.connection.on('data', (data: Buffer) => {
        this.handleData(data);
      });

      this.connection.on('error', (error: Error) => {
        this.emit('error', error);
        reject(error);
      });

      this.connection.on('close', () => {
        this.connected = false;
        this.emit('disconnected');
        console.log('Disconnected from VPN server');
      });
    });
  }

  async disconnect(): Promise<void> {
    if (this.connection) {
      this.connection.end();
      this.connection = null;
      this.connected = false;
    }
  }

  private handleData(data: Buffer): void {
    this.bytesReceived += data.length;
    this.emit('data', data);

    // Decrypt and route packet
    // (Simplified - actual implementation would handle IP routing)
  }

  send(data: Buffer): void {
    if (!this.connected || !this.connection) {
      throw new Error('Not connected to VPN server');
    }

    this.bytesSent += data.length;
    this.connection.write(data);
  }

  getStatus() {
    return {
      connected: this.connected,
      server: this.config.server.host,
      bytesReceived: this.bytesReceived,
      bytesSent: this.bytesSent,
      username: this.config.username,
    };
  }

  isConnected(): boolean {
    return this.connected;
  }
}
