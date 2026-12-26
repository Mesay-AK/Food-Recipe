import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { ValidationError } from '@/application/publishingService'
import { emptyDraft, validateDraft, type RecipeDraft } from '@/domain/recipeDraft'
import RecipeForm from './RecipeForm.vue'

const categories = [{ id: '3', name: 'Dinner', slug: 'dinner', description: '', recipeCount: 0 }]

function render(action = vi.fn<(d: RecipeDraft, i: File[]) => Promise<void>>(async () => undefined)) {
  return { action, w: mount(RecipeForm, { props: { initial: emptyDraft(), categories, submitLabel: 'Save', action } }) }
}

describe('RecipeForm', () => {
  it('adds, reorders and removes ingredient rows and step rows', async () => {
    const { w } = render()
    const ingredientInputs = () => w.findAll('input[aria-label$="name"]')
    expect(ingredientInputs()).toHaveLength(1)
    await w.findAll('button').find((b) => b.text().includes('Add ingredient'))!.trigger('click')
    await w.findAll('button').find((b) => b.text().includes('Add step'))!.trigger('click')
    expect(ingredientInputs()).toHaveLength(2)
    expect(w.findAll('textarea[aria-label$="instructions"]')).toHaveLength(2)

    await ingredientInputs()[0]!.setValue('Onion')
    await ingredientInputs()[1]!.setValue('Garlic')
    await w.find('button[aria-label="Move ingredient 2 up"]').trigger('click')
    expect((ingredientInputs()[0]!.element as HTMLInputElement).value).toBe('Garlic')

    await w.find('button[aria-label="Remove ingredient 1"]').trigger('click')
    expect(ingredientInputs()).toHaveLength(1)
    expect((ingredientInputs()[0]!.element as HTMLInputElement).value).toBe('Onion')
  })

  it('does not save an incomplete recipe and says what is missing', async () => {
    const { w, action } = render()
    await w.find('form').trigger('submit')
    await vi.waitFor(() => expect(w.text()).toContain('Give your recipe a title'))
    expect(action).not.toHaveBeenCalled()
  })

  it('hands the finished draft to the action', async () => {
    const { w, action } = render()
    await w.find('#basics + div input').setValue('Shiro')
    await w.find('input[aria-label="Ingredient 1 name"]').setValue('Shiro powder')
    await w.find('input[aria-label="Ingredient 1 quantity"]').setValue('0.5')
    await w.find('textarea[aria-label="Step 1 instructions"]').setValue('Simmer')
    await w.find('form').trigger('submit')
    await vi.waitFor(() => expect(action).toHaveBeenCalledTimes(1))
    const [draft] = action.mock.calls[0]!
    expect(draft).toMatchObject({ title: 'Shiro', servings: '4', difficulty: 'easy' })
    expect(draft.ingredients[0]).toMatchObject({ name: 'Shiro powder', quantity: '0.5' })
  })

  it('shows row errors raised by the service next to their rows', async () => {
    const draft = { ...emptyDraft(), title: 'T' }
    draft.ingredients[0]!.quantity = '2' // no name
    const errors = validateDraft(draft)
    const action = vi.fn(async () => {
      throw new ValidationError(errors)
    })
    const w = mount(RecipeForm, { props: { initial: draft, categories, submitLabel: 'Save', action } })
    await w.find('input[aria-label="Ingredient 1 name"]').setValue('') // keep the form valid for the text fields
    await w.find('form').trigger('submit')
    await vi.waitFor(() => expect(w.text()).toContain('Name this ingredient'))
    expect(w.text()).toContain('Add at least one step')
  })
})
