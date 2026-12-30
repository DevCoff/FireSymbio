// SPDX-License-Identifier: MPL-2.0
import { access, mkdir, readFile, realpath, unlink, writeFile } from 'node:fs/promises';
import { basename, dirname, join, resolve } from 'node:path';
import { homedir } from 'node:os';
import { randomUUID } from 'node:crypto';
import { renameWithRetry, withFileLock } from './lock.mjs';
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

async function canonicalizePath(target) {
  let cursor = resolve(target);
  const suffix = [];
  while (true) {
    try {
      const real = await realpath(cursor);
      return join(real, ...suffix);
    } catch {
      const parent = dirname(cursor);
      if (parent === cursor) return resolve(target);
      suffix.unshift(basename(cursor));
      cursor = parent;
    }
  }
}

export async function assertStoreOutside(realProjectRoot) {
  const storeRoot = getStoreRoot();
  for (const candidate of [storeRoot, join(storeRoot, 'projects')]) {
    const canonical = await canonicalizePath(candidate);
    if (isWithinRoot(realProjectRoot, canonical, true)
      || isWithinRoot(realProjectRoot, candidate, true)) {
      throw new Error('Storage directory must be outside the analyzed project folder.');
    }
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
    throw new Error('Corrupted record: invalid JSON content.');
  }
}

async function writeAtomicJson(dest, data, allowOverwrite) {
  await mkdir(dirname(dest), { recursive: true, mode: 0o700 });
  const temp = allowOverwrite ? `${dest}.${randomUUID()}.tmp` : dest;
  const payload = `${JSON.stringify(data, null, 2)}\n`;
  try {
    await writeFile(temp, payload, { flag: 'wx', mode: 0o600 });
    if (allowOverwrite) await renameWithRetry(temp, dest);
  } catch (err) {
    if (allowOverwrite) await unlink(temp).catch(() => {});
    if (err.code === 'EEXIST') {
      throw new Error('ID already exists. Choose another ID.');
    }
    throw err;
  }
}

function validateDecisionsArray(decisions) {
  const seenIds = new Set();
  for (const item of decisions) {
    if (!item || typeof item !== 'object') {
      throw new Error('Corrupted project record: invalid decision entry.');
    }
    const validStatus = item.status === 'active' || item.status === 'superseded';
    if (typeof item.id !== 'string' || !item.id.trim() || typeof item.decision !== 'string'
      || typeof item.why !== 'string' || !validStatus || !Array.isArray(item.refs)) {
      throw new Error(`Corrupted project record: malformed decision "${item.id || '?'}".`);
    }
    const key = item.id.trim().toUpperCase();
    if (seenIds.has(key)) {
      throw new Error(`Corrupted project record: duplicate decision ID "${item.id}".`);
    }
    seenIds.add(key);
  }
}

function validateProjectRecord(data) {
  if (!data || data.version !== 2 || typeof data.id !== 'string'
    || typeof data.rootPath !== 'string' || !Array.isArray(data.decisions)) {
    throw new Error('Corrupted project record: invalid store format.');
  }
  validateDecisionsArray(data.decisions);
  if (data.aliases !== undefined) {
    if (!data.aliases || typeof data.aliases !== 'object' || Array.isArray(data.aliases)) {
      throw new Error('Corrupted project record: invalid aliases structure.');
    }
    for (const list of Object.values(data.aliases)) {
      if (!Array.isArray(list) || list.some((v) => typeof v !== 'string')) {
        throw new Error('Corrupted project record: invalid alias targets.');
      }
    }
  }
  return data;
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
  validateProjectRecord(record);
  await withFileLock(dest, async () => {
    if (await fileExists(legacyPath(id))) {
      throw new Error('ID already exists in legacy store. Choose another ID.');
    }
    await writeAtomicJson(dest, record, false);
  });
}

export async function readProject(id) {
  const data = await readJsonFile(projectPath(id));
  return validateProjectRecord(data);
}

export async function updateProject(id, mutator) {
  const dest = projectPath(id);
  return withFileLock(dest, async () => {
    const project = validateProjectRecord(await readJsonFile(dest));
    const outcome = await mutator(project);
    validateProjectRecord(project);
    await writeAtomicJson(dest, project, true);
    return outcome;
  });
}

export async function hasProject(id) {
  return fileExists(projectPath(id));
}
