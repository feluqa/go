import { ownValue } from './ownValue.ts'

export type Condition =
  | { op: 'all' | 'any'; conds: Condition[] }
  | { op: 'not'; cond: Condition }
  | { op: 'server' }
  | { op: 'eq' | 'neq' | 'in' | 'notIn' | 'empty' | 'notEmpty' | 'truthy' | 'gt' | 'gte' | 'lt' | 'lte'; field: string; value?: unknown }

export function readPath(input: unknown, path: string): unknown {
  let value = input
  for (const key of path.split('.')) {
    if (typeof value !== 'object' || value === null) return undefined
    if (Array.isArray(value) && !/^(0|[1-9]\d*)$/.test(key)) return undefined
    value = ownValue(value as Record<string, unknown>, key)
  }
  return value
}

function equal(a: unknown, b: unknown): boolean {
  if (a == null || b == null) return a == null && b == null
  if (a === b) return true
  if (Array.isArray(a) || Array.isArray(b)) {
    return Array.isArray(a) && Array.isArray(b) && a.length === b.length && a.every((item, i) => equal(item, b[i]))
  }
  if (typeof a !== 'object' || typeof b !== 'object') return false
  const other = b as Record<string, unknown>
  return Object.keys(a).length === Object.keys(b).length &&
    Object.entries(a).every(([key, item]) => Object.hasOwn(other, key) && equal(item, other[key]))
}

export function matches(condition: Condition | undefined, scope: unknown, root = scope): boolean {
  if (!condition || condition.op === 'server') return false
  if (condition.op === 'all') return condition.conds.every((item) => matches(item, scope, root))
  if (condition.op === 'any') return condition.conds.some((item) => matches(item, scope, root))
  if (condition.op === 'not') return !matches(condition.cond, scope, root)
  if (!('field' in condition)) return false
  const { field, op, value: expected } = condition
  const value = field.startsWith('/') ? readPath(root, field.slice(1)) : readPath(scope, field)
  if (op === 'eq' || op === 'neq') return equal(value, expected) === (op === 'eq')
  if (op === 'in' || op === 'notIn') {
    const included = Array.isArray(expected) && expected.some((item) => equal(value, item))
    return included === (op === 'in')
  }
  if (op === 'empty' || op === 'notEmpty') {
    const empty = value == null || value === '' || (Array.isArray(value) && value.length === 0)
    return empty === (op === 'empty')
  }
  if (op === 'truthy') return Boolean(value)
  if (typeof value === 'string' && typeof expected === 'string' ||
      typeof value === 'number' && typeof expected === 'number') {
    if (op === 'gt') return value > expected
    if (op === 'gte') return value >= expected
    if (op === 'lt') return value < expected
    if (op === 'lte') return value <= expected
  }
  return false
}
