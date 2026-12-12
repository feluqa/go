import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { matches } from '../src/runtime/conditions.ts'

const fixtures = JSON.parse(await readFile(new URL('../../conformance/cases/conditions.json', import.meta.url), 'utf8'))
for (const test of fixtures) assert.equal(matches(test.condition, test.data), test.match, test.name)
assert.equal(matches({ op: 'eq', field: 'status', value: 'draft' }, { status: 'draft' }, { status: 'posted' }), true)
assert.equal(matches({ op: 'eq', field: '/status', value: 'posted' }, { status: 'draft' }, { status: 'posted' }), true)
assert.equal(matches({ op: 'eq', field: 'rows.0.qty', value: 2 }, { rows: [{ qty: 2 }] }), true)
console.log(`Passed ${fixtures.length} shared and 3 path condition cases.`)
