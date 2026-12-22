// Who is signed in. A scenario says who does the next piece of work, and
// whoever was at the keyboard before signs out first.
import type { Page } from '@playwright/test'
import type { Model } from './models.ts'
import type { Notes } from './notes.ts'
import { signIn, signOut } from './ui/basics.ts'

export async function logOut(page: Page, notes: Notes) {
  if (notes.signedIn) await signOut(page)
  notes.signedIn = ''
}

export async function logInAs({ page, notes, model }: { page: Page; notes: Notes; model: Model }, who: string) {
  const { email, password } = model.staff(who)
  if (notes.signedIn === email) return
  await logOut(page, notes)
  await signIn(page, email, password)
  notes.signedIn = email
}
