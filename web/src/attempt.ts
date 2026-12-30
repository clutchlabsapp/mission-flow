import type { Ref } from 'vue'

/** Runs work after clearing error, and puts what went wrong in error. */
export async function attempt(error: Ref<string>, work: () => Promise<unknown>): Promise<void> {
  error.value = ''
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  }
}
