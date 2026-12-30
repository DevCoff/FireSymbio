// SPDX-License-Identifier: MPL-2.0
import { existsSync, lstatSync, realpathSync } from 'node:fs';
import { dirname, isAbsolute, join, relative, resolve } from 'node:path';
import { isSensitivePath, isWithinRoot, validateId } from '../src/security.mjs';

export const MAX_PROTOCOL_BYTES = 1024 * 1024;
const LIMITS = {
  domains: 20, files: 100, decisions: 200, aliases: 100, aliasValues: 50, tasks: 500,
  docText: 16384, fieldText: 4000, relPath: 260,
};
const FORBIDDEN_KEYS = new Set(['__proto__', 'constructor', 'prototype']);
const RESERVED_DOMAIN_IDS = new Set(['store', 'domains']);
const WIN_RESERVED = /^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)/i;

function isPlainObject(v) {
  return Boolean(v) && typeof v === 'object' && !Array.isArray(v);
}

function assertBoundedString(value, name, maxLen, allowEmpty = false) {
  if (typeof value !== 'string') throw new Error(`Invalid protocol: ${name} must be a string.`);
  if (!allowEmpty && value.trim().length === 0) throw new Error(`Invalid protocol: ${name} is required.`);
  if (value.includes('\0')) throw new Error(`Invalid protocol: ${name} contains null byte.`);
  if (value.length > maxLen) throw new Error(`Invalid protocol: ${name} exceeds ${maxLen} characters.`);
}

export function assertSafeDomainRelPath(raw, fieldName) {
  assertBoundedString(raw, fieldName, LIMITS.relPath);
  if (/[\r\n\t]/.test(raw)) throw new Error(`Invalid protocol: ${fieldName} contains control chars.`);
  const unix = raw.replaceAll('\\', '/').trim();
  if (isAbsolute(raw) || unix.startsWith('/') || /^[A-Za-z]:/.test(unix)) {
    throw new Error(`Invalid protocol: absolute path forbidden in ${fieldName}.`);
  }
  const segs = unix.split('/');
  if (segs.some((s) => !s || s === '.' || s === '..' || WIN_RESERVED.test(s))) {
    throw new Error(`Invalid protocol: invalid path segment in ${fieldName} (${raw}).`);
  }
  const normalized = segs.join('/');
  if (isSensitivePath(normalized)) {
    throw new Error(`Invalid protocol: sensitive path forbidden in ${fieldName} (${raw}).`);
  }
  return normalized;
}

function validateDomain(key, domain, seenIds) {
  if (FORBIDDEN_KEYS.has(key) || !isPlainObject(domain)) {
    throw new Error(`Invalid protocol: malformed domain entry "${key}".`);
  }
  const safeId = validateId(domain.id);
  if (RESERVED_DOMAIN_IDS.has(safeId.toLowerCase())) {
    throw new Error(`Invalid protocol: domain id "${safeId}" is reserved.`);
  }
  if (seenIds.has(safeId.toLowerCase())) {
    throw new Error(`Invalid protocol: duplicate domain id "${safeId}".`);
  }
  seenIds.add(safeId.toLowerCase());
  assertBoundedString(domain.readme, `${key}.readme`, LIMITS.docText);
  assertBoundedString(domain.agents, `${key}.agents`, LIMITS.docText);
  if (!Array.isArray(domain.files) || domain.files.length > LIMITS.files) {
    throw new Error(`Invalid protocol: ${key}.files must be an array (<= ${LIMITS.files}).`);
  }
  const fileSet = new Set();
  for (const rel of domain.files) {
    const norm = assertSafeDomainRelPath(rel, `${key}.files`);
    const lower = norm.toLowerCase();
    if (lower === 'readme.md' || lower === 'agents.md') {
      throw new Error(`Invalid protocol: ${key}.files cannot overwrite README.md or AGENTS.md.`);
    }
    fileSet.add(norm);
  }
  const delList = domain.deleteAfterSeed ?? [];
  if (!Array.isArray(delList) || delList.length > LIMITS.files) {
    throw new Error(`Invalid protocol: ${key}.deleteAfterSeed must be an array.`);
  }
  for (const del of delList) {
    const norm = assertSafeDomainRelPath(del, `${key}.deleteAfterSeed`);
    if (!fileSet.has(norm)) {
      throw new Error(`Invalid protocol: deleteAfterSeed "${del}" was not declared in ${key}.files.`);
    }
  }
  validateDomainDecisions(key, domain);
  validateDomainAliases(key, domain);
}

function validateDomainDecisions(key, domain) {
  if (!Array.isArray(domain.decisions) || domain.decisions.length > LIMITS.decisions) {
    throw new Error(`Invalid protocol: ${key}.decisions must be an array (<= ${LIMITS.decisions}).`);
  }
  for (const d of domain.decisions) {
    if (!isPlainObject(d)) throw new Error(`Invalid protocol: malformed decision in ${key}.`);
    assertBoundedString(d.summary, `${key}.decision.summary`, LIMITS.fieldText);
    assertBoundedString(d.why, `${key}.decision.why`, LIMITS.fieldText);
    assertBoundedString(d.tags, `${key}.decision.tags`, LIMITS.fieldText, true);
    if (d.ref !== undefined && d.ref !== '') assertSafeDomainRelPath(d.ref, `${key}.decision.ref`);
    if (d.replaces !== undefined) assertBoundedString(d.replaces, `${key}.decision.replaces`, 64);
  }
}

function validateDomainAliases(key, domain) {
  if (domain.aliases === undefined) return;
  if (!isPlainObject(domain.aliases)) throw new Error(`Invalid protocol: ${key}.aliases must be an object.`);
  const entries = Object.entries(domain.aliases);
  if (entries.length > LIMITS.aliases) throw new Error(`Invalid protocol: too many aliases in ${key}.`);
  for (const [term, list] of entries) {
    if (FORBIDDEN_KEYS.has(term)) throw new Error(`Invalid protocol: forbidden alias key in ${key}.`);
    assertBoundedString(term, `${key}.alias.term`, 128);
    if (!Array.isArray(list) || list.length === 0 || list.length > LIMITS.aliasValues) {
      throw new Error(`Invalid protocol: ${key}.aliases["${term}"] must be a non-empty array.`);
    }
    for (const item of list) assertBoundedString(item, `${key}.alias.value`, 128);
  }
}

export function validateProtocol(protocol) {
  if (!isPlainObject(protocol)) throw new Error('Invalid protocol: root must be a JSON object.');
  assertBoundedString(protocol.protocolVersion, 'protocolVersion', 64);
  if (!isPlainObject(protocol.domains)) throw new Error('Invalid protocol: domains must be an object.');
  const domEntries = Object.entries(protocol.domains);
  if (domEntries.length === 0 || domEntries.length > LIMITS.domains) {
    throw new Error(`Invalid protocol: domains count must be 1..${LIMITS.domains}.`);
  }
  const seenDomainIds = new Set();
  for (const [key, dom] of domEntries) validateDomain(key, dom, seenDomainIds);
  if (!Array.isArray(protocol.tasks) || protocol.tasks.length === 0 || protocol.tasks.length > LIMITS.tasks) {
    throw new Error(`Invalid protocol: tasks count must be 1..${LIMITS.tasks}.`);
  }
  const seenTaskIds = new Set();
  for (const t of protocol.tasks) {
    if (!isPlainObject(t)) throw new Error('Invalid protocol: malformed task entry.');
    assertBoundedString(t.id, 'task.id', 64);
    if (seenTaskIds.has(t.id)) throw new Error(`Invalid protocol: duplicate task id "${t.id}".`);
    seenTaskIds.add(t.id);
    if (t.split !== 'public' && t.split !== 'blind') throw new Error(`Invalid protocol: bad split on ${t.id}.`);
    if (!Object.hasOwn(protocol.domains, t.domain)) throw new Error(`Invalid protocol: unknown domain "${t.domain}".`);
    assertBoundedString(t.prompt, `task.${t.id}.prompt`, LIMITS.fieldText);
    if (!Array.isArray(t.expected) || t.expected.some((e) => typeof e !== 'string')) {
      throw new Error(`Invalid protocol: invalid expected array on ${t.id}.`);
    }
    if (typeof t.expectBrokenRef !== 'boolean') {
      throw new Error(`Invalid protocol: expectBrokenRef must be boolean on ${t.id}.`);
    }
    if (t.maxChars !== undefined) {
      if (!Number.isInteger(t.maxChars) || t.maxChars < 120 || t.maxChars > 50000) {
        throw new Error(`Invalid protocol: maxChars must be integer 120..50000 on ${t.id}.`);
      }
    }
  }
}

export function resolveConfinedPath(realDomainDir, rel) {
  const safeRel = assertSafeDomainRelPath(rel, 'path');
  const candidate = resolve(realDomainDir, safeRel);
  if (!isWithinRoot(realDomainDir, candidate, false)) {
    throw new Error(`Refusing path outside domain root: ${rel}`);
  }
  const relBack = relative(realDomainDir, candidate).replaceAll('\\', '/');
  let cursor = realDomainDir;
  for (const seg of relBack.split('/')) {
    cursor = join(cursor, seg);
    if (!existsSync(cursor)) break;
    if (lstatSync(cursor).isSymbolicLink()) {
      throw new Error(`Refusing symlink or junction inside evaluation directory: ${rel}`);
    }
    const realCursor = realpathSync(cursor);
    if (!isWithinRoot(realDomainDir, realCursor, false)) {
      throw new Error(`Refusing link target outside domain root: ${rel}`);
    }
  }
  const parent = dirname(candidate);
  if (existsSync(parent)) {
    const realParent = realpathSync(parent);
    if (!isWithinRoot(realDomainDir, realParent, true)) {
      throw new Error(`Refusing parent outside domain root: ${rel}`);
    }
  }
  return candidate;
}

export function assertTempBaseConfined(base, expectedTmpRoot) {
  const realTmp = realpathSync(expectedTmpRoot);
  const realBase = realpathSync(base);
  if (!isWithinRoot(realTmp, realBase, false)) {
    throw new Error('Refusing cleanup outside temporary evaluation root.');
  }
}
