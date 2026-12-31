import assert from 'node:assert/strict'
import { test } from 'node:test'
import { type Action, type Edit, apply } from './markdownEdit.ts'

/** Words with the selection shown as [ and ], or one | for the cursor. */
function marked(said: string): Edit {
  if (said.includes('|')) {
    const at = said.indexOf('|')
    return { text: said.replace('|', ''), start: at, end: at }
  }
  const start = said.indexOf('[')
  const end = said.indexOf(']') - 1
  return { text: said.replace('[', '').replace(']', ''), start, end }
}
function show({ text, start, end }: Edit): string {
  return start === end ? text.slice(0, start) + '|' + text.slice(start) : text.slice(0, start) + '[' + text.slice(start, end) + ']' + text.slice(end)
}
const press = (action: Action, said: string) => show(apply(action, marked(said)))

test('bold and italic wrap the selection and keep it selected', () => {
  assert.equal(press('bold', 'Say [hello] now'), 'Say **[hello]** now')
  assert.equal(press('italic', 'Say [hello] now'), 'Say *[hello]* now')
})

test('with nothing selected, the marks go in with the cursor between them', () => {
  assert.equal(press('bold', 'Say | now'), 'Say **|** now')
  assert.equal(press('italic', '|'), '*|*')
})

test('pressing again takes the marks off', () => {
  assert.equal(press('bold', 'Say **[hello]** now'), 'Say [hello] now')
  assert.equal(press('italic', 'Say *[hello]* now'), 'Say [hello] now')
})

test('bold and italic tell each other apart', () => {
  // Italic inside bold adds a star rather than taking bold's off.
  assert.equal(press('italic', '**[hello]**'), '***[hello]***')
  assert.equal(press('italic', '***[hello]***'), '**[hello]**')
  assert.equal(press('bold', '***[hello]***'), '*[hello]*')
  assert.equal(press('bold', '*[hello]*'), '***[hello]***')
})

test('a link takes the selection as its words and puts the cursor where the address goes', () => {
  assert.equal(press('link', 'See [our site] today'), 'See [our site](|) today')
  assert.equal(press('link', 'See | today'), 'See [|]() today')
})

test('headings and lists mark the start of each line the selection touches', () => {
  assert.equal(press('heading', 'Intro\nSo|me words'), 'Intro\n## So|me words')
  assert.equal(press('bullets', '[One\nTwo]\nThree'), '[- One\n- Two]\nThree')
  assert.equal(press('numbers', 'Before\nO[ne\nTw]o'), 'Before\n[1. One\n2. Two]')
})

test('pressing a line mark again takes it off', () => {
  assert.equal(press('heading', '## Ti|tle'), 'Ti|tle')
  assert.equal(press('bullets', '[- One\n- Two]'), '[One\nTwo]')
  // A heading of another size becomes this one.
  assert.equal(press('heading', '# Ti|tle'), '## Ti|tle')
})
