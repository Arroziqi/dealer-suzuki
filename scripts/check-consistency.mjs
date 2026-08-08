#!/usr/bin/env node
/**
 * Consistency checker — gerbang kontrak + konstitusi.
 * Jalankan: node scripts/check-consistency.mjs
 * Keluar exit code 1 bila ada pelanggaran.
 */
import { readFileSync, existsSync, readdirSync, statSync } from 'node:fs'
import { join, extname, relative } from 'node:path'

const ROOT = process.cwd()
const MAX_LOC = 200
const failures = []
const passes = []

function filesUnder(dir, filter = () => true) {
  if (!existsSync(dir)) return []
  const out = []
  const walk = (d) => {
    for (const e of readdirSync(d)) {
      const p = join(d, e)
      if (e === 'node_modules' || e === '.git' || e === 'dist' || e === '.astro' || e === 'storybook-static') continue
      if (statSync(p).isDirectory()) walk(p)
      else if (filter(p)) out.push(p)
    }
  }
  walk(dir)
  return out
}

const isExcluded = (p) =>
  /(^|\/)(node_modules|dist|\.astro|storybook-static|migrations)\//.test(p) ||
  /\.(sql|sum|mod)$/.test(p) ||
  /generated/.test(p) ||
  /_test\.go$/.test(p) ||
  /\.test\.(ts|tsx)$/.test(p) ||
  /\.stories\.(tsx|ts)$/.test(p) ||
  /\.(css|json|svg|png|jpg|webp|ico|config\.(mjs|js|ts))$/.test(p)

function checkLoc() {
  const targets = [
    ...filesUnder(join(ROOT, 'backend'), (p) => /\.go$/.test(p)),
    ...filesUnder(join(ROOT, 'frontend', 'src'), (p) => /\.(ts|tsx)$/.test(p)),
  ]
  for (const p of targets) {
    if (isExcluded(p)) continue
    const lines = readFileSync(p, 'utf8').split('\n').length
    if (lines > MAX_LOC) {
      failures.push(`LOC: ${relative(ROOT, p)} = ${lines} baris (> ${MAX_LOC})`)
    } else {
      passes.push(`LOC ok: ${relative(ROOT, p)}`)
    }
  }
}

function checkNoFetch() {
  const targets = filesUnder(join(ROOT, 'frontend', 'src'), (p) => /\.(ts|tsx)$/.test(p))
  for (const p of targets) {
    if (isExcluded(p)) continue
    const content = readFileSync(p, 'utf8')
    // izinkan fetch hanya di shared/api/axios.ts atau untuk download non-API
    if (/\bfetch\s*\(/.test(content) && !p.includes('shared/api')) {
      failures.push(`fetch() dilarang untuk API state: ${relative(ROOT, p)}`)
    } else {
      passes.push(`fetch check ok: ${relative(ROOT, p)}`)
    }
  }
}

function checkSwaggerAnnotations() {
  const handlers = filesUnder(join(ROOT, 'backend'), (p) => /handler\/.+\.go$/.test(p))
  if (handlers.length === 0) return // belum ada handler
  for (const p of handlers) {
    const content = readFileSync(p, 'utf8')
    if (!/@Summary/.test(content) || !/@Router/.test(content)) {
      failures.push(`Handler tanpa anotasi swagger: ${relative(ROOT, p)}`)
    } else {
      passes.push(`swagger ok: ${relative(ROOT, p)}`)
    }
  }
}

function checkStorybook() {
  const shared = filesUnder(join(ROOT, 'frontend', 'src', 'shared', 'components'), (p) => /\.tsx$/.test(p))
  for (const p of shared) {
    if (isExcluded(p)) continue
    const dir = join(ROOT, 'frontend', 'src', 'shared', 'components')
    const rel = p.replace(dir + '/', '').replace(/\.tsx$/, '')
    const storyPath = p.replace(/\.tsx$/, '.stories.tsx')
    if (!existsSync(storyPath)) {
      failures.push(`Shared component tanpa Storybook story: ${rel}`)
    } else {
      passes.push(`story ok: ${rel}`)
    }
  }
}

function checkQueryKeys() {
  const qk = join(ROOT, 'frontend', 'src', 'shared', 'lib', 'queryKeys.ts')
  const api = filesUnder(join(ROOT, 'frontend', 'src'), (p) => /\.(ts|tsx)$/.test(p))
  for (const p of api) {
    if (isExcluded(p) || p.includes('queryKeys')) continue
    const content = readFileSync(p, 'utf8')
    if (/useQuery|useMutation/.test(content) && !/queryKeys/.test(content)) {
      failures.push(`Query tanpa queryKeys factory: ${relative(ROOT, p)}`)
    } else {
      passes.push(`queryKeys ok: ${relative(ROOT, p)}`)
    }
  }
}

checkLoc()
checkNoFetch()
checkSwaggerAnnotations()
checkStorybook()
checkQueryKeys()

console.log(`\n=== Consistency Check ===`)
for (const p of passes) console.log(`  ✓ ${p}`)
for (const f of failures) console.log(`  ✗ ${f}`)
console.log(`\n${passes.length} pass · ${failures.length} fail`)
process.exit(failures.length > 0 ? 1 : 0)
