import { readFileSync, writeFileSync } from 'node:fs'
import ts from 'typescript'

const names = ['conditions.ts', 'contract.ts']
const output = new URL('../src/runtime/contract.schema.json', import.meta.url)
const definitions = {}
const scalars = new Map([
  [ts.SyntaxKind.StringKeyword, 'string'],
  [ts.SyntaxKind.NumberKeyword, 'number'],
  [ts.SyntaxKind.BooleanKeyword, 'boolean'],
])
for (const name of names) {
  const path = new URL(`../src/runtime/${name}`, import.meta.url)
  const source = ts.createSourceFile(name, readFileSync(path, 'utf8'), ts.ScriptTarget.Latest, true)
  for (const type of source.statements.filter(ts.isTypeAliasDeclaration)) {
    definitions[type.name.text] = schema(type.type)
  }
}
const encoded = JSON.stringify({ $schema: 'https://json-schema.org/draft/2020-12/schema', $defs: definitions }, null, 2) + '\n'
if (process.argv.includes('--write')) writeFileSync(output, encoded)
else if (readFileSync(output, 'utf8') !== encoded) throw new Error('Wire schema is stale. Run npm run contract:generate.')

function schema(type) {
  if (type.kind === ts.SyntaxKind.AnyKeyword || type.kind === ts.SyntaxKind.UnknownKeyword) return {}
  if (scalars.has(type.kind)) return { type: scalars.get(type.kind) }
  if (ts.isArrayTypeNode(type)) return { type: 'array', items: schema(type.elementType) }
  if (ts.isUnionTypeNode(type)) return { anyOf: type.types.map(schema) }
  if (ts.isLiteralTypeNode(type) && ts.isStringLiteral(type.literal)) return { const: type.literal.text }
  if (ts.isLiteralTypeNode(type) && type.literal.kind === ts.SyntaxKind.NullKeyword) return { type: 'null' }
  if (ts.isTypeReferenceNode(type)) {
    if (type.typeName.getText() === 'Record') return { type: 'object', additionalProperties: schema(type.typeArguments[1]) }
    return { $ref: '#/$defs/' + type.typeName.getText() }
  }
  if (ts.isTypeLiteralNode(type)) {
    const object = { type: 'object', properties: {} }
    const required = []
    for (const member of type.members) {
      if (ts.isIndexSignatureDeclaration(member)) object.additionalProperties = schema(member.type)
      else if (ts.isPropertySignature(member) && member.name && ts.isIdentifier(member.name)) {
        object.properties[member.name.text] = schema(member.type)
        if (!member.questionToken) required.push(member.name.text)
      } else throw new Error(`Unsupported wire property: ${member.getText()}`)
    }
    if (required.length) object.required = required
    return object
  }
  throw new Error(`Unsupported wire type: ${type.getText()}`)
}
