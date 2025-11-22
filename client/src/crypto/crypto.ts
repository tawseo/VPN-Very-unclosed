import * as crypto from 'crypto';

const ALGORITHM = 'aes-256-gcm';
const KEY_LENGTH = 32;
const IV_LENGTH = 12;
const SALT_LENGTH = 32;
const AUTH_TAG_LENGTH = 16;

// Argon2 parameters
const ARGON2_TIME = 3;
const ARGON2_MEMORY = 64 * 1024; // 64 MB
const ARGON2_PARALLELISM = 4;

export class Crypto {
  /**
   * Encrypt data with AES-256-GCM
   */
  encryptAESGCM(plaintext: Buffer, key: Buffer): Buffer {
    const iv = crypto.randomBytes(IV_LENGTH);
    const cipher = crypto.createCipheriv(ALGORITHM, key, iv, {
      authTagLength: AUTH_TAG_LENGTH,
    });

    const encrypted = Buffer.concat([cipher.update(plaintext), cipher.final()]);
    const authTag = cipher.getAuthTag();

    return Buffer.concat([iv, authTag, encrypted]);
  }

  /**
   * Decrypt data with AES-256-GCM
   */
  decryptAESGCM(ciphertext: Buffer, key: Buffer): Buffer {
    const iv = ciphertext.slice(0, IV_LENGTH);
    const authTag = ciphertext.slice(IV_LENGTH, IV_LENGTH + AUTH_TAG_LENGTH);
    const encrypted = ciphertext.slice(IV_LENGTH + AUTH_TAG_LENGTH);

    const decipher = crypto.createDecipheriv(ALGORITHM, key, iv, {
      authTagLength: AUTH_TAG_LENGTH,
    });
    decipher.setAuthTag(authTag);

    return Buffer.concat([decipher.update(encrypted), decipher.final()]);
  }

  /**
   * Derive key from password using PBKDF2 (Node.js doesn't have built-in Argon2)
   * For production, use the 'argon2' npm package
   */
  deriveKey(password: string, salt: Buffer): Buffer {
    // Using PBKDF2 as fallback (use argon2 package in production)
    return crypto.pbkdf2Sync(password, salt, 100000, KEY_LENGTH, 'sha256');
  }

  /**
   * Generate random salt
   */
  generateSalt(): Buffer {
    return crypto.randomBytes(SALT_LENGTH);
  }

  /**
   * Encrypt data with password
   */
  async encryptWithPassword(
    plaintext: Buffer,
    password: string
  ): Promise<Buffer> {
    const salt = this.generateSalt();
    const key = this.deriveKey(password, salt);
    const encrypted = this.encryptAESGCM(plaintext, key);

    return Buffer.concat([salt, encrypted]);
  }

  /**
   * Decrypt data with password
   */
  async decryptWithPassword(
    data: Buffer,
    password: string
  ): Promise<Buffer> {
    const salt = data.slice(0, SALT_LENGTH);
    const encrypted = data.slice(SALT_LENGTH);

    const key = this.deriveKey(password, salt);
    return this.decryptAESGCM(encrypted, key);
  }

  /**
   * Generate random bytes
   */
  generateRandomBytes(length: number): Buffer {
    return crypto.randomBytes(length);
  }
}
