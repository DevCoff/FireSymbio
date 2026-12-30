// SPDX-License-Identifier: MPL-2.0
import { readdir, realpath, stat } from 'node:fs/promises';
import { basename, resolve } from 'node:path';

const MARKERS = [
  ['package.json', 'Node.js'],
  ['composer.json', 'PHP'],
  ['pyproject.toml', 'Python'],
  ['requirements.txt', 'Python'],
  ['pom.xml', 'Java/Maven'],
  ['build.gradle', 'Gradle'],
  ['build.gradle.kts', 'Gradle'],
  ['Cargo.toml', 'Rust'],
  ['go.mod', 'Go'],
  ['Dockerfile', 'Docker'],
  ['ProjectSettings', 'possível projeto Unity'],
];

const GUIDES = ['AGENTS.md', 'README.md', 'CONTRIBUTING.md', 'CLAUDE.md', 'GEMINI.md'];

export async function resolveProjectDir(folder) {
  if (typeof folder !== 'string' || !folder.trim()) {
    throw new Error('Explicit project folder path is required.');
  }
  const abs = resolve(folder);
  let info;
  try {
    info = await stat(abs);
  } catch {
    throw new Error(`Project folder does not exist or is inaccessible: ${folder}`);
  }
  if (!info.isDirectory()) {
    throw new Error(`Project path is not a directory: ${folder}`);
  }
  return realpath(abs);
}

export async function scanRoot(folder) {
  const resolved = resolve(folder);
  const names = new Set(await readdir(resolved));
  const signals = MARKERS
    .filter(([file]) => names.has(file))
    .map(([, label]) => label);
  if ([...names].some((n) => n.endsWith('.csproj'))) signals.push('C#');
  const guides = GUIDES.filter((n) => names.has(n));
  return {
    nome: basename(resolved),
    indicios: [...new Set(signals)],
    guias: guides,
  };
}
