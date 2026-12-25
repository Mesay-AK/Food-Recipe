// One source for the navbar and the footer, so a page cannot be linked in one and
// forgotten in the other. A test checks that every path here is a real page.

export interface NavLink {
  label: string
  /** A path from utils/paths.ts. */
  to: string
}

export const PRIMARY_NAV: readonly NavLink[] = [
  { label: 'Browse', to: paths.browse },
  { label: 'How it works', to: paths.howItWorks },
]

export interface FooterSection {
  title: string
  links: readonly NavLink[]
}

export const FOOTER_SECTIONS: readonly FooterSection[] = [
  {
    title: 'Explore',
    links: [
      { label: 'Browse recipes', to: paths.browse },
      { label: 'Share a recipe', to: paths.submit },
      { label: 'Your library', to: paths.library },
    ],
  },
  {
    title: 'Company',
    links: [
      { label: 'About', to: paths.about },
      { label: 'How it works', to: paths.howItWorks },
      { label: 'FAQ', to: paths.faq },
    ],
  },
  {
    title: 'Legal',
    links: [
      { label: 'Terms of use', to: paths.terms },
      { label: 'Privacy policy', to: paths.privacy },
    ],
  },
]
