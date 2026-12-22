// Given, When and Then for the step files, and the words their sentences
// share.
import { createBdd, defineParameterType } from 'playwright-bdd'
import { test } from './fixtures.ts'

/** Someone the feature made up, in braces: {member}. */
defineParameterType({ name: 'someone', regexp: /\{(\w+)\}/, transformer: (name: string) => name })

/** An object by its label, such as Person or Food Donation. */
defineParameterType({ name: 'object', regexp: /[A-Z][\w-]*(?: [A-Z][\w-]*)*/, transformer: (label: string) => label })

export const { Given, When, Then } = createBdd(test)
