// SPDX-License-Identifier: MPL-2.0
import {
  checkRefBoundary,
  detectSuspiciousText,
  normalizeSafeRef,
  sanitizeInlineText,
  validateId,
} from './security.mjs';
import { resolveProjectDir, scanRoot } from './project.mjs';
import {
  assertStoreOutside,
  createProject,
  readProject,
  updateProject,
} from './storage.mjs';

function parseTags(rawTags) {
  if (!rawTags) return [];
  const list = Array.isArray(rawTags) ? rawTags : [rawTags];
  const seen = new Set();
  for (const item of list) {
    for (const part of String(item).split(',')) {
      const clean = sanitizeInlineText(part).toLowerCase();
      if (clean) seen.add(clean);
    }
  }
  return [...seen];
}

async function validateRefs(realRoot, rawRefs) {
  const refs = [];
  const missingRefs = [];
  const seen = new Set();
  for (const raw of rawRefs || []) {
    const clean = normalizeSafeRef(raw);
    if (seen.has(clean)) continue;
    seen.add(clean);
    if (realRoot) {
      const check = await checkRefBoundary(realRoot, clean);
      if (check.status === 'invalid' || check.status === 'symlink_escape') {
        throw new Error(check.reason);
      }
      if (check.status === 'missing') missingRefs.push(clean);
    }
    refs.push(clean);
  }
  return { refs, missingRefs };
}

function findReplacementTarget(decisions, replaceId) {
  if (!replaceId) return null;
  const targetId = replaceId.trim().toUpperCase();
  const target = decisions.find((d) => d.id.toUpperCase() === targetId);
  if (!target) {
    throw new Error(`Decision to replace not found in this project: ${replaceId}`);
  }
  if (target.status === 'superseded') {
    throw new Error(`Decision ${target.id} was already superseded by ${target.supersededBy}.`);
  }
  return target;
}

export async function initProject(id, folder) {
  const safeId = validateId(id);
  const realRoot = await resolveProjectDir(folder);
  await assertStoreOutside(realRoot);
  const info = await scanRoot(realRoot);
  const record = {
    version: 2,
    id: safeId,
    name: info.nome || safeId,
    rootPath: realRoot,
    createdAt: new Date().toISOString(),
    signals: info.indicios,
    guides: info.guias,
    decisions: [],
  };
  await createProject(safeId, record);
  return record;
}

function nextDecisionId(decisions) {
  const used = new Set(decisions.map((d) => d.id.toUpperCase()));
  let maxNum = decisions.length;
  for (const d of decisions) {
    const match = /^DEC-(\d+)$/i.exec(d.id);
    if (match) maxNum = Math.max(maxNum, Number(match[1]));
  }
  let candidateNum = maxNum + 1;
  while (used.has(`DEC-${String(candidateNum).padStart(3, '0')}`)) {
    candidateNum += 1;
  }
  return `DEC-${String(candidateNum).padStart(3, '0')}`;
}

export async function addDecision(id, text, opts = {}) {
  const cleanText = sanitizeInlineText(text);
  const cleanWhy = sanitizeInlineText(opts.why);
  if (!cleanText) throw new Error('Decision summary is required.');
  if (!cleanWhy) throw new Error('Reason is required (--why).');

  return updateProject(id, async (project) => {
    const realRoot = await resolveProjectDir(project.rootPath).catch(() => null);
    const target = findReplacementTarget(project.decisions, opts.replaces);
    const { refs, missingRefs } = await validateRefs(realRoot, opts.refs);
    const now = new Date().toISOString();
    const newId = nextDecisionId(project.decisions);

    if (target) {
      target.status = 'superseded';
      target.supersededBy = newId;
      target.supersededAt = now;
    }
    const entry = {
      id: newId,
      decision: cleanText,
      why: cleanWhy,
      tags: parseTags(opts.tags),
      refs,
      status: 'active',
      replaces: target ? target.id : null,
      supersededBy: null,
      createdAt: now,
    };
    project.decisions.push(entry);
    return { entry, missingRefs };
  });
}

export async function inspectDecisionRefs(realRoot, decision) {
  const results = [];
  for (const ref of decision.refs || []) {
    if (!realRoot) {
      results.push({ status: 'missing', ref, reason: 'Project root is missing.' });
      continue;
    }
    results.push(await checkRefBoundary(realRoot, ref));
  }
  return results;
}

export async function checkProject(id) {
  const project = await readProject(id);
  const realRoot = await resolveProjectDir(project.rootPath).catch(() => null);
  const active = project.decisions.filter((d) => d.status === 'active');
  const supersededCount = project.decisions.length - active.length;
  const findings = [];
  const advisories = [];

  if (!realRoot) {
    findings.push({ decisionId: null, ref: project.rootPath, status: 'root_missing', reason: 'Project root directory is missing.' });
  }
  for (const dec of active) {
    const refChecks = await inspectDecisionRefs(realRoot, dec);
    for (const r of refChecks) {
      if (r.status !== 'ok') {
        findings.push({ decisionId: dec.id, ref: r.ref, status: r.status, reason: r.reason });
      }
    }
    const flags = detectSuspiciousText(`${dec.decision} ${dec.why}`);
    if (flags.length) advisories.push({ decisionId: dec.id, flags });
  }
  return {
    id: project.id,
    rootPath: project.rootPath,
    rootOk: Boolean(realRoot),
    activeCount: active.length,
    supersededCount,
    findings,
    advisories,
    exitCode: findings.length > 0 ? 2 : 0,
    note: 'An existing file does not prove the decision is still technically valid.',
  };
}

export function formatCheckReport(report) {
  const lines = [
    `FireSymbio check | ${report.id} (${report.rootPath})`,
    `Active decisions: ${report.activeCount} | Superseded: ${report.supersededCount}`,
  ];
  if (report.findings.length === 0) {
    lines.push('Status: OK (no missing or invalid references detected).');
  } else {
    lines.push(`Status: ISSUES FOUND (${report.findings.length})`);
    for (const f of report.findings) {
      const prefix = f.decisionId ? `[${f.decisionId}]` : '[ROOT]';
      lines.push(`- ${prefix} ${f.status}: ${f.ref} — ${f.reason}`);
    }
  }
  for (const a of report.advisories) {
    lines.push(`- [${a.decisionId}] warning: suspicious instruction-like text (${a.flags.join(', ')})`);
  }
  lines.push(`Note: ${report.note}`);
  return lines.join('\n');
}
