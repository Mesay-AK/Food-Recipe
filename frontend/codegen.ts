import type { CodegenConfig } from '@graphql-codegen/cli'

// Types are generated from schema/schema.graphql, a snapshot of what Hasura exposes
// (refresh it with `npm run schema:pull` after changing hasura/migrations or
// hasura/metadata). Keeping the snapshot in git lets CI and fresh clones generate types
// without a running Hasura, while a document that no longer matches the schema fails here.
const config: CodegenConfig = {
  schema: ['schema/schema.graphql'],
  documents: ['src/graphql/**/*.graphql'],
  generates: {
    'src/gql/': {
      preset: 'client',
      presetConfig: { fragmentMasking: false },
      config: {
        useTypeImports: true,
        enumsAsTypes: true,
        skipTypename: true,
        scalars: { numeric: 'number | string', timestamptz: 'string', uuid: 'string' },
      },
    },
  },
  ignoreNoDocuments: false,
}

export default config
