import type { CodegenConfig } from '@graphql-codegen/cli'

// Types are generated from schema/schema.graphql by default. That file is the contract
// the UI was built against; once Hasura is running, regenerate from the real thing with
//   npm run codegen:remote
// (introspects http://localhost:8080/v1/graphql, sending HASURA_ADMIN_SECRET if set) and
// fix whatever the compiler then flags. It is the cheapest way to find schema drift.
const remote = process.env.GRAPHQL_SCHEMA
const schema = remote
  ? [
      {
        [remote]: {
          headers: process.env.HASURA_ADMIN_SECRET
            ? { 'x-hasura-admin-secret': process.env.HASURA_ADMIN_SECRET }
            : {},
        },
      },
    ]
  : ['schema/schema.graphql']

const config: CodegenConfig = {
  schema,
  documents: ['src/graphql/**/*.graphql'],
  generates: {
    'src/gql/': {
      preset: 'client',
      presetConfig: { fragmentMasking: false },
      config: {
        useTypeImports: true,
        enumsAsTypes: true,
        skipTypename: true,
        scalars: { numeric: 'number | string', timestamptz: 'string' },
      },
    },
  },
  ignoreNoDocuments: false,
}

export default config
