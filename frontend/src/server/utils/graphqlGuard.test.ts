import { describe, expect, it } from 'vitest'
import { inspectGraphql, MAX_DEPTH, MAX_FIELDS } from './graphqlGuard'

const q = (query: string, variables?: unknown) => inspectGraphql({ query, variables })
const nest = (levels: number) => '{ a'.repeat(levels) + ' }'.repeat(levels)

describe('inspectGraphql', () => {
  it('accepts ordinary queries and says whether they write', () => {
    expect(q('query($id:Int!){ recipes_by_pk(id:$id){ title recipe_images{ image_url } } }', { id: 1 })).toEqual({ ok: true, kind: 'query' })
    expect(q('mutation{ delete_likes(where:{recipe_id:{_eq:1}}){ affected_rows } }')).toEqual({ ok: true, kind: 'mutation' })
  })

  it('rejects anything that is not exactly one operation object', () => {
    expect(inspectGraphql([{ query: '{ a }' }]).ok).toBe(false) // batching
    expect(inspectGraphql('{ a }').ok).toBe(false)
    expect(inspectGraphql({}).ok).toBe(false)
    expect(q('query A{ a } query B{ b }').ok).toBe(false)
    expect(q('subscription{ a }').ok).toBe(false)
    expect(q('{ a ').ok).toBe(false)
    expect(q('{ a }', [1]).ok).toBe(false)
  })

  it('limits nesting, including through fragments', () => {
    expect(q(nest(MAX_DEPTH)).ok).toBe(true)
    expect(q(nest(MAX_DEPTH + 1)).ok).toBe(false)
    const viaFragments = `query{ ...F } fragment F on T { a { ...G } } fragment G on T { b ${nest(MAX_DEPTH)} }`
    expect(q(viaFragments).ok).toBe(false)
  })

  it('rejects fragment cycles and unknown fragments', () => {
    expect(q('query{ ...A } fragment A on T { ...B } fragment B on T { ...A }').ok).toBe(false)
    expect(q('query{ ...Nope }').ok).toBe(false)
  })

  it('limits the number of fields (alias amplification)', () => {
    const many = Array.from({ length: MAX_FIELDS + 1 }, (_, i) => `a${i}: recipes{ id }`).join(' ')
    expect(q(`query{ ${many} }`).ok).toBe(false)
  })

  it('blocks introspection unless allowed', () => {
    expect(q('{ __schema { types { name } } }').ok).toBe(false)
    expect(q('{ __type(name:"x"){ name } }').ok).toBe(false)
    expect(inspectGraphql({ query: '{ __schema { types { name } } }' }, { allowIntrospection: true }).ok).toBe(true)
  })

  it('limits the query text', () => {
    expect(q(`query{ ${'a '.repeat(11_000)} }`).ok).toBe(false)
  })
})
