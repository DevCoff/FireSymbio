// SPDX-License-Identifier: MPL-2.0
import { mkdir, rename, unlink, writeFile } from 'node:fs/promises';
import { dirname } from 'node:path';

const TRANSIENT_CODES = new Set(['EPERM', 'EACCES', 'EBUSY']);

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export async function renameWithRetry(tempPath, destPath, retries = 6) {
  for (let attempt = 0; attempt <= retries; attempt += 1) {
    try {
      await rename(tempPath, destPath);
      return;
    } catch (err) {
      if (!TRANSIENT_CODES.has(err.code) || attempt === retries) {
        throw err;
      }
      await sleep(20 * (attempt + 1));
    }
  }
}

export async function withFileLock(targetPath, fn, timeoutMs = 4000) {
  const lockPath = `${targetPath}.lock`;
  await mkdir(dirname(targetPath), { recursive: true, mode: 0o700 });
  const deadline = Date.now() + timeoutMs;
  let acquired = false;

  while (!acquired) {
    try {
      const payload = JSON.stringify({ pid: process.pid, at: Date.now() });
      await writeFile(lockPath, payload, { flag: 'wx', mode: 0o600 });
      acquired = true;
    } catch (err) {
      if (err.code !== 'EEXIST') throw err;
      if (Date.now() >= deadline) {
        throw new Error('Store is busy (lock timeout). Previous data preserved.');
      }
      await sleep(15 + Math.floor(Math.random() * 20));
    }
  }

  try {
    return await fn();
  } finally {
    await unlink(lockPath).catch(() => {});
  }
}
