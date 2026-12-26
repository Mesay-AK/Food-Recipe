import { Kind, parse, type DocumentNode, type FragmentDefinitionNode, type SelectionSetNode } from 'graphql'

// Limits for what the browser may send through /v1/graphql. Hasura's permissions decide what
// data a caller may see; these decide how expensive a request is allowed to be, because open
// source Hasura has no query-depth or rate limits of its own.

export const MAX_BODY_BYTES = 8 * 1024 * 1024 // a 5 MB photo travels as ~6.7 MB of base64
export const MAX_QUERY_CHARS = 20_000
export const MAX_DEPTH = 8
export const MAX_FIELDS = 300

export type Inspection = { ok: true; kind: 'query' | 'mutation' } | { ok: false; reason: string }

const fail = (reason: string): Inspection => ({ ok: false, reason })

/** Checks a parsed JSON request body: one operation, bounded depth and size, no introspection. */
export function inspectGraphql(body: unknown, options: { allowIntrospection?: boolean } = {}): Inspection {
  if (body === null || typeof body !== 'object' || Array.isArray(body)) return fail('Send one GraphQL operation as a JSON object.')
  const { query, variables } = body as { query?: unknown; variables?: unknown }
  if (typeof query !== 'string' || query.length === 0) return fail('Missing query.')
  if (query.length > MAX_QUERY_CHARS) return fail('Query is too long.')
  if (variables !== undefined && variables !== null && (typeof variables !== 'object' || Array.isArray(variables))) return fail('Variables must be an object.')

  let doc: DocumentNode
  try {
    doc = parse(query, { maxTokens: 5000 })
  } catch {
    return fail('Query could not be parsed.')
  }

  const operations = doc.definitions.filter((d) => d.kind === Kind.OPERATION_DEFINITION)
  if (operations.length !== 1) return fail('Send exactly one operation.')
  const operation = operations[0]!
  if (operation.kind !== Kind.OPERATION_DEFINITION || operation.operation === 'subscription') return fail('Subscriptions are not supported here.')

  const fragments = new Map<string, FragmentDefinitionNode>()
  for (const d of doc.definitions) if (d.kind === Kind.FRAGMENT_DEFINITION) fragments.set(d.name.value, d)

  let fields = 0
  let introspection = false
  // Fragments are expanded where they are used, so a fragment cannot hide depth or size.
  const walk = (set: SelectionSetNode, depth: number, seen: readonly string[]): number => {
    let deepest = depth
    for (const sel of set.selections) {
      if (sel.kind === Kind.FIELD) {
        fields++
        if (sel.name.value === '__schema' || sel.name.value === '__type') introspection = true
        if (fields > MAX_FIELDS) return Infinity
        deepest = Math.max(deepest, sel.selectionSet ? walk(sel.selectionSet, depth + 1, seen) : depth + 1)
      } else if (sel.kind === Kind.INLINE_FRAGMENT) {
        deepest = Math.max(deepest, walk(sel.selectionSet, depth, seen))
      } else {
        const name = sel.name.value
        const fragment = fragments.get(name)
        if (!fragment || seen.includes(name)) return Infinity // unknown or cyclic
        deepest = Math.max(deepest, walk(fragment.selectionSet, depth, [...seen, name]))
      }
      if (deepest === Infinity) return Infinity
    }
    return deepest
  }

  const depth = walk(operation.selectionSet, 0, [])
  if (fields > MAX_FIELDS) return fail('Query asks for too many fields.')
  if (depth === Infinity || depth > MAX_DEPTH) return fail('Query is nested too deeply.')
  if (introspection && !options.allowIntrospection) return fail('Schema introspection is not available.')
  return { ok: true, kind: operation.operation === 'mutation' ? 'mutation' : 'query' }
}
