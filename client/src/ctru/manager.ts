import * as fs from 'fs/promises';
import { Crypto } from '../crypto/crypto';

export interface CTRUFile {
  version: string;
  username: string;
  user_id: string;
  server: {
    host: string;
    port: number;
  };
  certificates: {
    ca: string;
    cert: string;
    key: string;
  };
  created_at: string;
  metadata?: Record<string, string>;
}

export class CTRUManager {
  private crypto: Crypto;

  constructor() {
    this.crypto = new Crypto();
  }

  async import(filePath: string, password: string): Promise<CTRUFile> {
    // Read encrypted file
    const encrypted = await fs.readFile(filePath);

    // Decrypt with password
    const decrypted = await this.crypto.decryptWithPassword(
      encrypted,
      password
    );

    // Parse JSON
    const ctru: CTRUFile = JSON.parse(decrypted.toString('utf-8'));

    // Validate
    this.validate(ctru);

    return ctru;
  }

  async export(
    ctru: CTRUFile,
    password: string,
    outputPath: string
  ): Promise<void> {
    // Serialize to JSON
    const data = JSON.stringify(ctru, null, 2);

    // Encrypt with password
    const encrypted = await this.crypto.encryptWithPassword(
      Buffer.from(data, 'utf-8'),
      password
    );

    // Write to file
    await fs.writeFile(outputPath, encrypted, { mode: 0o600 });
  }

  private validate(ctru: CTRUFile): void {
    if (!ctru.version || ctru.version !== '1.0') {
      throw new Error('Unsupported CTRU version');
    }

    if (!ctru.username || !ctru.user_id) {
      throw new Error('Invalid CTRU file: missing user information');
    }

    if (!ctru.server?.host || !ctru.server?.port) {
      throw new Error('Invalid CTRU file: missing server information');
    }

    if (
      !ctru.certificates?.ca ||
      !ctru.certificates?.cert ||
      !ctru.certificates?.key
    ) {
      throw new Error('Invalid CTRU file: missing certificates');
    }
  }

  async saveCertificates(
    ctru: CTRUFile,
    certDir: string
  ): Promise<{ ca: string; cert: string; key: string }> {
    await fs.mkdir(certDir, { recursive: true });

    const caPath = `${certDir}/ca.crt`;
    const certPath = `${certDir}/${ctru.username}.crt`;
    const keyPath = `${certDir}/${ctru.username}.key`;

    await fs.writeFile(caPath, ctru.certificates.ca);
    await fs.writeFile(certPath, ctru.certificates.cert);
    await fs.writeFile(keyPath, ctru.certificates.key, { mode: 0o600 });

    return { ca: caPath, cert: certPath, key: keyPath };
  }
}
