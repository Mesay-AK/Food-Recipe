export interface Faq {
  question: string
  answer: string
}

// Every answer describes what the product actually does today.
export const FAQS: readonly Faq[] = [
  {
    question: 'Is Beautiful Plate free?',
    answer:
      'Browsing, searching, cook mode and the shopping list are free. Some creators sell premium recipes: you can see the price and the photos for free, and the ingredients and method unlock when you buy.',
  },
  {
    question: 'How do I pay for a premium recipe?',
    answer:
      'Payments are in Ethiopian birr (ETB) through Chapa. You are taken to Chapa’s secure page to pay and brought back here. We never see or store your card or mobile-money details.',
  },
  {
    question: 'When does a premium recipe unlock?',
    answer:
      'As soon as our server has confirmed the payment with Chapa and checked that the amount is right. This is usually instant; if your payment is still processing, the confirmation page keeps checking and you can check again at any time.',
  },
  {
    question: 'I paid but the recipe is still locked. What now?',
    answer:
      'Open the confirmation page from your library or go back to the recipe and choose “Check again”. Payments are confirmed with Chapa, so a payment that has not settled yet cannot unlock the recipe until it does.',
  },
  {
    question: 'Can I share my own recipes?',
    answer:
      'Yes. Create a free account, choose “Share a recipe”, and add a title, a description and up to 10 photos (JPEG, PNG or WebP, up to 5 MB each). The first photo is the cover, and you can change the cover or remove photos later from your library.',
  },
  {
    question: 'Can I sell my recipes?',
    answer:
      'Premium pricing is supported by the platform, but setting a price from the website is not available yet. Ingredient and step entry is also coming; today a published recipe has a title, description and photos.',
  },
  {
    question: 'What is Cook Mode?',
    answer:
      'A distraction-free view with larger text, tick-off ingredients and one highlighted step at a time. On supported phones and tablets it keeps the screen awake so you do not have to touch it with messy hands. Use the arrow keys or the Next step button to move on.',
  },
  {
    question: 'Where are my saved recipes and shopping list stored?',
    answer:
      'On your device, in your browser. They are not tied to your account yet, so they will not follow you to another browser or device, and clearing your browser data removes them.',
  },
  {
    question: 'I forgot my password.',
    answer:
      'Use “Forgot password?” on the sign-in page. We email a link that works once and expires after an hour. Resetting your password signs you out everywhere.',
  },
  {
    question: 'How long do I stay signed in?',
    answer:
      'Up to a week of activity on a device. If anything looks suspicious, such as a sign-in link being reused, we end all your sessions for your safety and you simply sign in again.',
  },
]
