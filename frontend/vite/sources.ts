import { readFileSync, statSync } from 'node:fs'
import { dirname, resolve } from 'node:path'

// This version describes Feluqa page names, props, and UI models over Inertia.
export const inertiaContractVersion = 1

export type FrontendExtension = { id: string; root: string }

export function checkInertiaContract(version: number, source: string): void {
  if (version !== inertiaContractVersion) {
    throw new Error(`Feluqa Inertia contract mismatch: ${source} declares ${version}; the frontend requires ${inertiaContractVersion}.`)
  }
}

export function readSources(manifest: string): FrontendExtension[] {
  const value = JSON.parse(readFileSync(manifest, 'utf8'))
  checkInertiaContract(value?.inertiaContract, manifest)
  if (!Array.isArray(value.extensions)) {
    throw new Error(`${manifest}: extensions must be an array`)
  }
  const ids = new Set<string>()
  return value.extensions.map((entry: Partial<FrontendExtension> | null) => {
    if (typeof entry?.id !== 'string' || !/^(?:modules\/)?[a-z][a-z0-9-]*$/.test(entry.id) || ids.has(entry.id)) {
      throw new Error(`${manifest}: invalid or duplicate extension ID ${JSON.stringify(entry?.id)}`)
    }
    if (typeof entry.root !== 'string' || entry.root.trim() === '') {
      throw new Error(`${manifest}: extension "${entry.id}" must declare its source directory`)
    }
    ids.add(entry.id)
    const root = resolve(dirname(manifest), entry.root)
    if (!statSync(root, { throwIfNoEntry: false })?.isDirectory()) {
      throw new Error(`${manifest}: source directory for "${entry.id}" is missing: ${root}`)
    }
    return { id: entry.id, root }
  }).sort((a: FrontendExtension, b: FrontendExtension) => a.id.localeCompare(b.id))
}
