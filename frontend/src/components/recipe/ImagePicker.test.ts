import { mount } from '@vue/test-utils'
import { beforeAll, describe, expect, it, vi } from 'vitest'
import ImagePicker from './ImagePicker.vue'

beforeAll(() => {
  let n = 0
  vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: () => `blob:test/${n++}`, revokeObjectURL: () => undefined }))
})

const file = (name: string) => new File(['x'], name, { type: 'image/jpeg' })

function render(files: File[]) {
  const w = mount(ImagePicker, { props: { modelValue: files, 'onUpdate:modelValue': (v: File[]) => w.setProps({ modelValue: v }) } })
  return w
}

describe('ImagePicker', () => {
  it('marks the first photo as the cover', () => {
    const w = render([file('a.jpg'), file('b.jpg')])
    expect(w.findAll('li')).toHaveLength(2)
    expect(w.findAll('li')[0]!.text()).toContain('Cover')
    expect(w.findAll('li')[1]!.text()).not.toContain('Cover')
  })

  it('promotes a photo to cover', async () => {
    const w = render([file('a.jpg'), file('b.jpg')])
    await w.findAll('li')[1]!.find('button').trigger('click') // "Make cover"
    expect(w.props('modelValue').map((f: File) => f.name)).toEqual(['b.jpg', 'a.jpg'])
  })

  it('removes a photo', async () => {
    const w = render([file('a.jpg'), file('b.jpg')])
    await w.find('button[aria-label="Remove a.jpg"]').trigger('click')
    expect(w.props('modelValue').map((f: File) => f.name)).toEqual(['b.jpg'])
  })

  it('reports how many photos are selected', () => {
    expect(render([file('a.jpg')]).text()).toContain('1 of 10 photos')
  })
})
