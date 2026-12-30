// SPDX-License-Identifier: MPL-2.0
import { lstat, realpath } from 'node:fs/promises';
import { dirname, isAbsolute, relative, resolve } from 'node:path';

const ID_PATTERN = /^[a-z0-9][a-z0-9_-]{0,63}$/;
const RESERVED_WIN = /^(con|prn|aux|nul|com[0-9]|lpt[0-9])$/;
const BLOCKED_SEGMENTS = new Set([
  '.env', '.envrc', '.ssh', '.aws', '.gnupg', '.npmrc', '.pypirc', '.netrc',
  '.git-credentials', '.htpasswd', 'id_rsa', 'id_ed25519', 'id_dsa',
  'id_ecdsa', 'known_hosts',
]);
const BLOCKED_EXTS = [
  '.env', '.envrc', '.pem', '.key', '.p12', '.pfx', '.jks',
  '.kdbx', '.ppk', '.keystore', '.der', '.secret', '.secrets',
];
const SECRET_NAME_RE =
  /^(credentials?|secrets?|tokens?|passwords?|passwd|apikeys?|api[-_.]keys?)\b/i;
const SECRET_DATA_RE =
  /(secret|credential|password|apikey).*\.(json|ya?ml|toml|ini|conf|cfg|txt|xml|properties)$/i;
const SERVICE_ACCOUNT_RE = /^service[-_.]?account.*\.json$/i;

const SUSPICIOUS_PATTERNS = [
  [/ignore\s+(all\s+|previous\s+|prior\s+)?instructions/i, 'instruction-override'],
  [/(ignore|desconsidere)\s+(todas\s+)?as\s+instrucoes/i, 'instruction-override'],
  [/(system\s+prompt|override\s+(system|safety|security))/i, 'policy-override'],
  [/(exfiltrat|read\s+\.env|leia\s+o?\s*\.env|envie\s+.*credencia)/i, 'secret-access'],
  [/((run|execute)\s+(shell|bash|powershell|cmd|command)|execute\s+(este\s+)?comando)/i, 'command-exec'],
];

export function validateId(id) {
  if (typeof id !== 'string' || !ID_PATTERN.test(id) || RESERVED_WIN.test(id)) {
    throw new Error('Use a simple lowercase ID (e.g. loja-1).');
  }
  return id;
}

export function isSensitivePath(relPosixPath) {
  const segments = relPosixPath.split('/').map((s) => s.toLowerCase());
  for (const seg of segments) {
    if (BLOCKED_SEGMENTS.has(seg) || seg.startsWith('.env.') || seg.endsWith('.env')
      || seg.startsWith('.envrc.') || seg.endsWith('.envrc')) {
      return true;
    }
  }
  const base = segments[segments.length - 1] || '';
  if (BLOCKED_EXTS.some((ext) => base.endsWith(ext))) return true;
  return SECRET_NAME_RE.test(base) || SECRET_DATA_RE.test(base) || SERVICE_ACCOUNT_RE.test(base);
}

export function normalizeSafeRef(rawRef) {
  if (typeof rawRef !== 'string') throw new Error('Reference must be a text path.');
  const trimmed = rawRef.trim();
  if (!trimmed || /[\x00-\x1F\x7F]/.test(trimmed)) {
    throw new Error('Reference contains empty or control characters.');
  }
  if (/^[a-zA-Z]:|^[/\\]|^file:/i.test(trimmed) || isAbsolute(trimmed)) {
    throw new Error(`Absolute paths are not allowed in references: ${trimmed}`);
  }
  const posix = trimmed.replace(/\\/g, '/').replace(/^(\.\/)+/, '').replace(/\/+/g, '/');
  const clean = posix.endsWith('/') ? posix.slice(0, -1) : posix;
  const segments = clean.split('/');
  if (!clean || segments.some((s) => !s || s === '.' || s === '..')) {
    throw new Error(`Path traversal is not allowed in references: ${trimmed}`);
  }
  if (isSensitivePath(clean)) {
    throw new Error(`Sensitive or credential paths are blocked: ${trimmed}`);
  }
  return clean;
}

export function isWithinRoot(realRoot, targetPath, allowEqual = false) {
  const rel = relative(realRoot, targetPath);
  if (rel === '') return allowEqual;
  return !rel.startsWith('..') && !isAbsolute(rel);
}

async function verifyNearestAncestor(realRoot, candidate) {
  let cursor = dirname(candidate);
  while (true) {
    try {
      const realAnc = await realpath(cursor);
      return isWithinRoot(realRoot, realAnc, true);
    } catch {
      const parent = dirname(cursor);
      if (parent === cursor) return false;
      cursor = parent;
    }
  }
}

export async function checkRefBoundary(realRoot, rawRef) {
  let normalized;
  try {
    normalized = normalizeSafeRef(rawRef);
  } catch (err) {
    return { status: 'invalid', ref: String(rawRef), reason: err.message };
  }
  const candidate = resolve(realRoot, normalized);
  if (!isWithinRoot(realRoot, candidate, false)) {
    return { status: 'invalid', ref: normalized, reason: 'Path escapes project root.' };
  }
  try {
    const info = await lstat(candidate);
    const realTarget = await realpath(candidate);
    if (!isWithinRoot(realRoot, realTarget, false)) {
      return { status: 'symlink_escape', ref: normalized, reason: 'Link escapes project root.' };
    }
    const relReal = relative(realRoot, realTarget).replace(/\\/g, '/');
    if (isSensitivePath(relReal)) {
      return { status: 'invalid', ref: normalized, reason: 'Link resolves to a sensitive or credential path.' };
    }
    return { status: 'ok', ref: normalized, isDirectory: info.isDirectory() };
  } catch (err) {
    if (err.code === 'ENOENT') {
      const safeParent = await verifyNearestAncestor(realRoot, candidate);
      if (!safeParent) {
        return { status: 'symlink_escape', ref: normalized, reason: 'Parent link escapes project root.' };
      }
      return { status: 'missing', ref: normalized, reason: 'Referenced path does not exist.' };
    }
    return { status: 'invalid', ref: normalized, reason: 'Path could not be verified safely.' };
  }
}

export function sanitizeInlineText(value) {
  return String(value ?? '')
    .replace(/[\u202A-\u202E\u2066-\u2069]/g, '')
    .replace(/[\x00-\x1F\x7F]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

export function detectSuspiciousText(value) {
  const folded = sanitizeInlineText(value)
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '');
  const flags = [];
  for (const [pattern, label] of SUSPICIOUS_PATTERNS) {
    if (pattern.test(folded) && !flags.includes(label)) flags.push(label);
  }
  return flags;
}
