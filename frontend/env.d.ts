/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** "true" serves built-in sample data instead of calling Hasura. */
  readonly VITE_USE_MOCKS?: string
  /** GraphQL endpoint; same-origin by default. */
  readonly VITE_GRAPHQL_URL?: string
  /** Shown on the About page; optional. */
  readonly VITE_CONTACT_EMAIL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
