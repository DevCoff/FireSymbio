import { access, mkdir, readFile, rename, unlink, writeFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { homedir } from 'node:os';
import { randomUUID } from 'node:crypto';
import { isWithinRoot, validateId } from './security.mjs';

const LEGACY_FIELDS = ['project', 'goal', 'limits', 'criteria', 'history'];

export function getStoreRoot() {
  return resolve(process.env.FIRESYMBIO_HOME || join(homedir(), '.firesymbio-poc'));
}

export function legacyPath(id) {
  return join(getStoreRoot(), `${validateId(id)}.json`);
}

export function projectPath(id) {
  return join(getStoreRoot(), 'projects', `${validateId(id)}.json`);
}

export function assertStoreOutside(realProjectRoot) {
  const storeRoot = getStoreRoot();
  if (isWithinRoot(realProjectRoot, storeRoot, true)) {
    throw new Error('Storage directory must be outside the analyzed project folder.');
  }
}

async function fileExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function readJsonFile(path) {
  let raw;
  try {
    raw = await readFile(path, 'utf8');
  } catch {
    throw new Error('Record is inaccessible. Check the ID and path.');
  }
  try {
    return JSON.parse(raw.replace(/^\uFEFF/, ''));
  } catch {
    throw new Error('Invalid JSON content.');
  }
}

async function writeAtomicJson(dest, data, allowOverwrite) {
  await mkdir(dirname(dest), { recursive: true, mode: 0o700 });
  const temp = allowOverwrite ? `${dest}.${randomUUID()}.tmp` : dest;
  const payload = `${JSON.stringify(data, null, 2)}\n`;
  try {
    await writeFile(temp, payload, { flag: 'wx', mode: 0o600 });
    if (allowOverwrite) await rename(temp, dest);
  } catch (err) {
    if (allowOverwrite) await unlink(temp).catch(() => {});
    if (err.code === 'EEXIST') {
      throw new Error('ID already exists. Choose another ID.');
    }
    throw err;
  }
}

export async function readLegacy(source, isImport = false) {
  const path = isImport ? source : legacyPath(source);
  const data = await readJsonFile(path);
  if (data?.version !== 1) throw new Error('Incompatible v1 context version.');
  const result = { version: 1 };
  for (const field of LEGACY_FIELDS) {
    if (typeof data[field] !== 'string') {
      throw new Error(`Missing or invalid field: ${field}`);
    }
    result[field] = data[field];
  }
  return result;
}

export async function saveLegacy(id, data, allowOverwrite = false) {
  const dest = legacyPath(id);
  if (!allowOverwrite && (await fileExists(projectPath(id)))) {
    throw new Error('ID already exists. Choose another ID.');
  }
  await writeAtomicJson(dest, data, allowOverwrite);
}

export async function hasLegacy(id) {
  return fileExists(legacyPath(id));
}

export async function createProject(id, record) {
  const dest = projectPath(id);
  if (await fileExists(legacyPath(id))) {
    throw new Error('ID already exists in legacy store. Choose another ID.');
  }
  await writeAtomicJson(dest, record, false);
}

export async function readProject(id) {
  const data = await readJsonFile(projectPath(id));
  if (data?.version !== 2 || !Array.isArray(data.decisions) || typeof data.rootPath !== 'string') {
    throw new Error('Invalid project store format.');
  }
  return data;
}

export async function saveProject(id, record) {
  await writeAtomicJson(projectPath(id), record, true);
}

export async function hasProject(id) {
  return fileExists(projectPath(id));
}
