import type { RecipeByIdQuery } from '@/gql/graphql'
import { placeholderImage } from './placeholder'

/** A recipe in exactly the shape the GraphQL documents select. */
export type RecipeRow = NonNullable<RecipeByIdQuery['recipes_by_pk']>

/** Authors of the sample recipes. The ids are UUIDs, like the real ones. */
export const MOCK_AUTHORS = [
  { id: '00000000-0000-4000-8000-000000000001', name: 'Selam Tesfaye' },
  { id: '00000000-0000-4000-8000-000000000002', name: 'Daniel Bekele' },
] as const
export const MOCK_OWNER_ID = MOCK_AUTHORS[0].id

export const MOCK_CATEGORIES = [
  { id: 1, name: 'Breakfast', slug: 'breakfast', description: 'Start the day well' },
  { id: 2, name: 'Lunch', slug: 'lunch', description: 'Midday meals' },
  { id: 3, name: 'Dinner', slug: 'dinner', description: 'Mains for the evening table' },
  { id: 6, name: 'Salads', slug: 'salads', description: 'Fresh and light' },
  { id: 8, name: 'Desserts', slug: 'desserts', description: 'Something sweet' },
  { id: 10, name: 'Traditional Ethiopian', slug: 'traditional-ethiopian', description: 'Wat, tibs, injera and more' },
] as const

/** recipe id -> category id */
const CATEGORY_OF: Record<number, number> = { 1: 10, 2: 10, 3: 10, 4: 3, 5: 1, 6: 10, 7: 6, 8: 8, 9: 1, 10: 1, 11: 10 }

type Ing = [name: string, quantity: number | null, unit?: string, note?: string]
type Stp = [instruction: string, minutes?: number]

interface Spec {
  id: number
  title: string
  glyph: string
  description: string
  prep: number
  cook: number
  servings: number
  calories: number
  difficulty: 'easy' | 'medium' | 'hard'
  rating: number
  votes: number
  price?: number
  tags: string[]
  ingredients: Ing[]
  steps: Stp[]
}

function row(s: Spec): RecipeRow {
  const author = MOCK_AUTHORS[s.id % 2 === 0 ? 1 : 0]
  const category = MOCK_CATEGORIES.find((c) => c.id === CATEGORY_OF[s.id])
  return {
    id: s.id,
    user_id: author.id,
    author: { id: author.id, name: author.name },
    category: category ? { id: category.id, name: category.name, slug: category.slug } : null,
    title: s.title,
    description: s.description,
    prep_minutes: s.prep,
    cook_minutes: s.cook,
    total_minutes: s.prep + s.cook,
    servings: s.servings,
    calories: s.calories,
    difficulty: s.difficulty,
    price: s.price ?? null,
    rating_average: s.rating,
    rating_count: s.votes,
    recipe_images: [{ id: s.id * 10, image_url: placeholderImage(s.title, s.glyph), is_featured: true }],
    recipe_tags: s.tags.map((tag) => ({ tag })),
    recipe_ingredients: s.ingredients.map(([name, quantity, unit, note], i) => ({
      id: s.id * 100 + i,
      position: i + 1,
      name,
      quantity,
      unit: unit ?? null,
      note: note ?? null,
    })),
    recipe_steps: s.steps.map(([instruction, minutes], i) => ({
      id: s.id * 100 + i,
      position: i + 1,
      instruction,
      duration_minutes: minutes ?? null,
    })),
  }
}

const specs: Spec[] = [
  {
    id: 1, title: 'Doro Wat', glyph: '🍗', prep: 30, cook: 90, servings: 6, calories: 520, difficulty: 'hard',
    rating: 4.9, votes: 412, price: 150, tags: ['spicy', 'gluten-free'],
    description: 'Ethiopia’s celebratory chicken stew: red onions cooked down for an hour with berbere and niter kibbeh until deep and glossy.',
    ingredients: [
      ['Red onions, finely chopped', 6], ['Niter kibbeh (spiced butter)', 0.5, 'cup'], ['Berbere', 4, 'tbsp'],
      ['Garlic, minced', 5, 'cloves'], ['Fresh ginger, grated', 1, 'tbsp'], ['Chicken legs and thighs', 1.5, 'kg'],
      ['Hard-boiled eggs', 6], ['Salt', null, undefined, 'to taste'],
    ],
    steps: [
      ['Cook the onions dry in a heavy pot over medium heat, stirring often, until they soften and start to stick.', 25],
      ['Add the niter kibbeh, garlic and ginger and cook gently until fragrant.', 5],
      ['Stir in the berbere and a splash of water; simmer until the oil separates from the sauce.', 20],
      ['Add the chicken, cover and simmer, turning the pieces now and then.', 40],
      ['Score the eggs lightly, add them to the pot and simmer to heat through. Season with salt.', 10],
      ['Serve hot with injera.'],
    ],
  },
  {
    id: 2, title: 'Shiro Wat', glyph: '🥣', prep: 10, cook: 30, servings: 4, calories: 310, difficulty: 'easy',
    rating: 4.7, votes: 298, tags: ['vegan', 'vegetarian', 'gluten-free'],
    description: 'Silky chickpea-flour stew simmered with onion, garlic and berbere. Everyday comfort food, and naturally vegan.',
    ingredients: [
      ['Red onion, finely chopped', 1, undefined, 'large'], ['Olive oil', 3, 'tbsp'], ['Garlic, minced', 3, 'cloves'],
      ['Berbere', 1, 'tbsp'], ['Shiro powder (ground chickpeas)', 0.5, 'cup'], ['Water', 2, 'cups'], ['Salt', null, undefined, 'to taste'],
    ],
    steps: [
      ['Soften the onion in oil over medium heat.', 8],
      ['Add the garlic and berbere and cook until fragrant.', 2],
      ['Whisk the shiro into the water until smooth, then pour into the pot, stirring.', 2],
      ['Simmer, stirring often, until thick and glossy. Add water if it gets too stiff.', 18],
    ],
  },
  {
    id: 3, title: 'Misir Wat', glyph: '🌶️', prep: 15, cook: 35, servings: 4, calories: 340, difficulty: 'easy',
    rating: 4.8, votes: 250, tags: ['vegan', 'vegetarian', 'spicy', 'gluten-free'],
    description: 'Red lentils slow-cooked in berbere until they collapse into a fiery, spoonable stew.',
    ingredients: [
      ['Red lentils, rinsed', 1.5, 'cups'], ['Red onion, finely chopped', 1], ['Olive oil', 3, 'tbsp'],
      ['Garlic, minced', 4, 'cloves'], ['Berbere', 2, 'tbsp'], ['Tomato paste', 1, 'tbsp'], ['Water', 3, 'cups'],
    ],
    steps: [
      ['Cook the onion in oil until golden.', 10],
      ['Add garlic, berbere and tomato paste; cook for a few minutes.', 4],
      ['Add the lentils and water. Bring to a boil, then simmer, stirring occasionally.', 25],
      ['Season and serve with injera or rice.'],
    ],
  },
  {
    id: 4, title: 'Lemon Garlic Spaghetti', glyph: '🍝', prep: 5, cook: 15, servings: 2, calories: 480, difficulty: 'easy',
    rating: 4.5, votes: 540, tags: ['vegetarian', 'quick'],
    description: 'Pantry pasta with butter, garlic, lemon and plenty of parmesan. On the table in twenty minutes.',
    ingredients: [
      ['Spaghetti', 200, 'g'], ['Butter', 3, 'tbsp'], ['Garlic, sliced', 3, 'cloves'], ['Lemon', 1, undefined, 'zest and juice'],
      ['Parmesan, grated', 0.5, 'cup'], ['Black pepper', null, undefined, 'to taste'],
    ],
    steps: [
      ['Boil the spaghetti in well-salted water until al dente. Reserve a cup of pasta water.', 10],
      ['Melt the butter over low heat and soften the garlic without browning it.', 3],
      ['Toss in the drained pasta, lemon zest and juice, parmesan and a splash of pasta water until glossy.', 2],
    ],
  },
  {
    id: 5, title: 'Shakshuka', glyph: '🍳', prep: 10, cook: 20, servings: 3, calories: 360, difficulty: 'easy',
    rating: 4.8, votes: 366, tags: ['vegetarian', 'spicy', 'gluten-free'],
    description: 'Eggs poached in a smoky tomato and pepper sauce. Breakfast, brunch or dinner.',
    ingredients: [
      ['Olive oil', 2, 'tbsp'], ['Onion, diced', 1], ['Red bell pepper, diced', 1], ['Garlic, minced', 3, 'cloves'],
      ['Ground cumin', 1, 'tsp'], ['Smoked paprika', 1, 'tsp'], ['Crushed tomatoes', 800, 'g'], ['Eggs', 6],
    ],
    steps: [
      ['Soften the onion and pepper in the oil.', 7],
      ['Add the garlic and spices, then the tomatoes. Simmer until thickened.', 10],
      ['Make wells in the sauce, crack in the eggs, cover and cook until the whites are set.', 6],
      ['Scatter with herbs and serve with bread.'],
    ],
  },
  {
    id: 6, title: 'Awaze Tibs', glyph: '🥩', prep: 15, cook: 15, servings: 4, calories: 450, difficulty: 'medium',
    rating: 4.6, votes: 188, tags: ['spicy', 'gluten-free'],
    description: 'Seared beef cubes tossed with onion, jalapeño and awaze chili paste.',
    ingredients: [
      ['Beef sirloin, cubed', 700, 'g'], ['Red onion, sliced', 2], ['Niter kibbeh or butter', 2, 'tbsp'],
      ['Awaze paste', 2, 'tbsp'], ['Jalapeño, sliced', 2], ['Rosemary', 1, 'sprig'],
    ],
    steps: [
      ['Sear the beef in a very hot pan in batches so it browns rather than steams.', 8],
      ['Cook the onions in the same pan with the niter kibbeh.', 4],
      ['Return the beef, add awaze, jalapeño and rosemary, and toss for a minute.', 3],
    ],
  },
  {
    id: 7, title: 'Greek Chickpea Salad', glyph: '🥗', prep: 12, cook: 0, servings: 4, calories: 290, difficulty: 'easy',
    rating: 4.3, votes: 120, tags: ['vegan', 'vegetarian', 'quick', 'gluten-free'],
    description: 'Crunchy cucumber, tomato and olives with chickpeas and a sharp lemon-oregano dressing.',
    ingredients: [
      ['Chickpeas, drained', 400, 'g'], ['Cucumber, diced', 1], ['Tomatoes, chopped', 3], ['Kalamata olives', 0.5, 'cup'],
      ['Olive oil', 3, 'tbsp'], ['Lemon juice', 2, 'tbsp'], ['Dried oregano', 1, 'tsp'],
    ],
    steps: [
      ['Whisk the oil, lemon juice and oregano with a pinch of salt.', 2],
      ['Combine everything in a bowl and toss. Rest for a few minutes before serving.', 10],
    ],
  },
  {
    id: 8, title: 'Molten Chocolate Cake', glyph: '🍫', prep: 15, cook: 12, servings: 4, calories: 560, difficulty: 'medium',
    rating: 4.9, votes: 610, tags: ['vegetarian', 'dessert'],
    description: 'Individual cakes with a warm, flowing chocolate center. Bake just until the edges set.',
    ingredients: [
      ['Dark chocolate', 150, 'g'], ['Butter', 100, 'g'], ['Eggs', 2], ['Egg yolks', 2], ['Sugar', 0.25, 'cup'], ['Flour', 2, 'tbsp'],
    ],
    steps: [
      ['Melt the chocolate and butter together; cool slightly.', 5],
      ['Whisk the eggs, yolks and sugar until thick, then fold in the chocolate and flour.', 5],
      ['Divide among buttered ramekins and bake at 220°C until the edges are set but the centers wobble.', 12],
      ['Rest for one minute, turn out and serve immediately.'],
    ],
  },
  {
    id: 9, title: 'Avocado Chili Toast', glyph: '🥑', prep: 5, cook: 3, servings: 1, calories: 320, difficulty: 'easy',
    rating: 4.1, votes: 95, tags: ['vegan', 'vegetarian', 'quick'],
    description: 'Thick toast, ripe avocado, lime and chili flakes. A five-minute breakfast.',
    ingredients: [
      ['Sourdough bread', 2, 'slices'], ['Ripe avocado', 1], ['Lime juice', 1, 'tsp'], ['Chili flakes', 0.25, 'tsp'], ['Salt', null, undefined, 'to taste'],
    ],
    steps: [
      ['Toast the bread until deeply golden.', 3],
      ['Mash the avocado with lime juice and salt, pile it on and finish with chili.', 2],
    ],
  },
  {
    id: 10, title: 'Coconut Banana Pancakes', glyph: '🥞', prep: 10, cook: 15, servings: 4, calories: 380, difficulty: 'easy',
    rating: 4.4, votes: 210, tags: ['vegetarian', 'dessert'],
    description: 'Fluffy pancakes with mashed banana and toasted coconut. Weekend-morning food.',
    ingredients: [
      ['Flour', 1.5, 'cups'], ['Baking powder', 2, 'tsp'], ['Ripe bananas, mashed', 2], ['Milk', 1, 'cup'], ['Egg', 1], ['Shredded coconut', 0.25, 'cup'],
    ],
    steps: [
      ['Whisk the dry ingredients; mix the banana, milk and egg separately, then combine briefly.', 5],
      ['Cook ladlefuls on a medium griddle until bubbles form, flip and cook through.', 15],
    ],
  },
  {
    id: 11, title: 'Fasting Platter (Beyaynetu)', glyph: '🍽️', prep: 40, cook: 80, servings: 6, calories: 610, difficulty: 'hard',
    rating: 4.7, votes: 164, price: 90, tags: ['vegan', 'vegetarian', 'spicy', 'gluten-free'],
    description: 'A shared platter of lentils, split peas, greens and vegetables on injera. A feast with no animal products.',
    ingredients: [
      ['Injera', 6, undefined, 'pieces'], ['Red lentils', 1, 'cup'], ['Yellow split peas', 1, 'cup'], ['Collard greens', 500, 'g'],
      ['Carrots and potatoes', 500, 'g'], ['Berbere', 2, 'tbsp'], ['Onions', 3],
    ],
    steps: [
      ['Simmer the lentils and split peas separately with onion and berbere until soft.', 35],
      ['Braise the greens with garlic and ginger.', 20],
      ['Cook the carrots and potatoes gently with turmeric until tender.', 25],
      ['Arrange everything on injera and serve for sharing.'],
    ],
  },
]

export const MOCK_RECIPES: readonly RecipeRow[] = specs.map(row)
