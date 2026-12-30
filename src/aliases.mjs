// SPDX-License-Identifier: MPL-2.0
import { sanitizeInlineText } from './security.mjs';
import { updateProject } from './storage.mjs';

export function foldText(text) {
  return sanitizeInlineText(text)
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '');
}

export function stemToken(token) {
  if (token.length > 5 && token.endsWith('oes')) return `${token.slice(0, -3)}ao`;
  if (token.length > 4 && token.endsWith('ens')) return `${token.slice(0, -2)}m`;
  if (token.length > 3 && token.endsWith('s') && !token.endsWith('ss')) {
    return token.slice(0, -1);
  }
  return token;
}

function cleanAliasTerm(raw) {
  const folded = foldText(raw).replace(/[^a-z0-9-]+/g, '');
  return folded.length >= 2 ? folded : '';
}

export async function setProjectAlias(id, rawTerm, rawTargets) {
  const term = cleanAliasTerm(rawTerm);
  if (!term) throw new Error('Alias term must contain at least 2 alphanumeric characters.');
  const targets = String(rawTargets || '')
    .split(',')
    .map(cleanAliasTerm)
    .filter((t) => t && t !== term);
  const unique = [...new Set(targets)];
  if (!unique.length) throw new Error('Provide at least one valid target alias.');

  return updateProject(id, (project) => {
    const aliases = { ...(project.aliases || {}) };
    const merged = new Set([...(aliases[term] || []), ...unique]);
    aliases[term] = [...merged].sort();
    project.aliases = aliases;
    return { term, targets: aliases[term] };
  });
}

export function buildAliasLookup(aliasMap) {
  const lookup = new Map();
  if (!aliasMap || typeof aliasMap !== 'object') return lookup;
  for (const [key, list] of Object.entries(aliasMap)) {
    if (!Array.isArray(list)) continue;
    const group = [key, ...list].map((t) => stemToken(cleanAliasTerm(t))).filter(Boolean);
    for (const item of group) {
      if (!lookup.has(item)) lookup.set(item, new Set());
      for (const peer of group) {
        if (peer !== item) lookup.get(item).add(peer);
      }
    }
  }
  return lookup;
}

export function expandWithAliases(taskTokens, aliasMap) {
  const expanded = new Map();
  const lookup = buildAliasLookup(aliasMap);
  for (const token of taskTokens) {
    const peers = lookup.get(token);
    if (!peers) continue;
    for (const peer of peers) {
      if (!taskTokens.has(peer) && !expanded.has(peer)) {
        expanded.set(peer, token);
      }
    }
  }
  return expanded;
}
