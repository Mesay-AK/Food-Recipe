// One source for the navbar and the footer, so a page cannot be linked in one and
// forgotten in the other. A test checks that every name here is a real route.

export interface NavLink {
  label: string
  /** A route name from router/index.ts. */
  to: string
}

export const PRIMARY_NAV: readonly NavLink[] = [
  { label: 'Browse', to: 'browse' },
  { label: 'How it works', to: 'how-it-works' },
]

export interface FooterSection {
  title: string
  links: readonly NavLink[]
}

export const FOOTER_SECTIONS: readonly FooterSection[] = [
  {
    title: 'Explore',
    links: [
      { label: 'Browse recipes', to: 'browse' },
      { label: 'Share a recipe', to: 'submit' },
      { label: 'Your library', to: 'library' },
    ],
  },
  {
    title: 'Company',
    links: [
      { label: 'About', to: 'about' },
      { label: 'How it works', to: 'how-it-works' },
      { label: 'FAQ', to: 'faq' },
    ],
  },
  {
    title: 'Legal',
    links: [
      { label: 'Terms of use', to: 'terms' },
      { label: 'Privacy policy', to: 'privacy' },
    ],
  },
]
