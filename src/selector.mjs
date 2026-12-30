import { detectSuspiciousText, sanitizeInlineText } from './security.mjs';
import { resolveProjectDir } from './project.mjs';
import { inspectDecisionRefs } from './decisions.mjs';
import { hasLegacy, hasProject, readProject } from './storage.mjs';

const STOP_WORDS = new Set([
  'de', 'da', 'do', 'das', 'dos', 'para', 'com', 'sem', 'por', 'que',
  'uma', 'uns', 'umas', 'nos', 'nas', 'ao', 'aos', 'em', 'na', 'no',
  'ou', 'os', 'as', 'um', 'se', 'so', 'mais', 'cada', 'pelo', 'pela',
  'the', 'and', 'for', 'with', 'from', 'that', 'this', 'only', 'not',
  'into', 'about', 'each', 'only', 'are', 'was', 'were',
]);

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

export function tokenize(text) {
  const parts = foldText(text).split(/[^a-z0-9]+/).filter(Boolean);
  const tokens = new Set();
  for (const part of parts) {
    if (part.length < 2 || STOP_WORDS.has(part)) continue;
    tokens.add(stemToken(part));
  }
  return tokens;
}

function scoreDecision(decision, taskFolded, taskTokens) {
  const matchedTags = [];
  for (const tag of decision.tags || []) {
    const foldedTag = foldText(tag);
    const tagStem = stemToken(foldedTag);
    if (taskTokens.has(tagStem) || (foldedTag.includes(' ') && taskFolded.includes(foldedTag))) {
      matchedTags.push(tag);
    }
  }
  const summaryTokens = tokenize(decision.decision);
  const whyTokens = tokenize(decision.why);
  const refTokens = tokenize((decision.refs || []).join(' '));
  const matchedTerms = [];
  let score = matchedTags.length * 5;

  for (const token of taskTokens) {
    let hit = false;
    if (summaryTokens.has(token)) { score += 2; hit = true; }
    if (whyTokens.has(token)) { score += 1; hit = true; }
    if (refTokens.has(token)) { score += 2; hit = true; }
    if (hit) matchedTerms.push(token);
  }
  matchedTags.sort();
  matchedTerms.sort();
  return { score, matchedTags, matchedTerms };
}

function compareCandidates(a, b) {
  if (b.score !== a.score) return b.score - a.score;
  if (a.brokenRefs.length !== b.brokenRefs.length) {
    return a.brokenRefs.length - b.brokenRefs.length;
  }
  if (b.matchedTags.length !== a.matchedTags.length) {
    return b.matchedTags.length - a.matchedTags.length;
  }
  return a.decision.id.localeCompare(b.decision.id);
}

export async function selectContext(id, rawTask) {
  const task = sanitizeInlineText(rawTask);
  if (!task) throw new Error('Task description is required.');

  if (!(await hasProject(id))) {
    if (await hasLegacy(id)) {
      return {
        id, task, legacyV1Only: true,
        activeCount: 0, supersededCount: 0, candidates: [],
      };
    }
    throw new Error(`Project "${id}" not found. Initialize it with "init <id> <dir>".`);
  }

  const project = await readProject(id);
  const realRoot = await resolveProjectDir(project.rootPath).catch(() => null);
  const taskFolded = foldText(task);
  const taskTokens = tokenize(task);
  const active = project.decisions.filter((d) => d.status === 'active');
  const candidates = [];

  for (const decision of active) {
    const match = scoreDecision(decision, taskFolded, taskTokens);
    if (match.score <= 0) continue;
    const refChecks = await inspectDecisionRefs(realRoot, decision);
    const brokenRefs = refChecks.filter((r) => r.status !== 'ok');
    const suspiciousFlags = detectSuspiciousText(`${decision.decision} ${decision.why}`);
    candidates.push({ decision, ...match, refChecks, brokenRefs, suspiciousFlags });
  }

  candidates.sort(compareCandidates);
  return {
    id: project.id,
    task,
    legacyV1Only: false,
    activeCount: active.length,
    supersededCount: project.decisions.length - active.length,
    candidates,
  };
}
