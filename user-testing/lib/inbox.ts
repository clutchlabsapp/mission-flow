// The email a server with a mail catcher (server/cmd/usertesting/mail.go)
// would have sent: each one a file in the inbox's folder, whole, as the
// person it went to would read it.
import { existsSync, readFileSync, readdirSync, rmSync } from 'node:fs'
import { join } from 'node:path'
import { expect } from '@playwright/test'

export interface Letter {
  account: string
  from: string
  /** Every To address, separated by ", ". */
  to: string
  cc?: string[]
  bcc?: string[]
  subject: string
  body: string
}

export class Inbox {
  constructor(readonly folder: string) {
    rmSync(folder, { recursive: true, force: true })
  }

  /** Every email so far, oldest first. */
  all(): Letter[] {
    if (!existsSync(this.folder)) return []
    return readdirSync(this.folder).filter((name) => name.endsWith('.json')).sort()
      .map((name) => JSON.parse(readFileSync(join(this.folder, name), 'utf8')) as Letter)
  }

  /** The newest email to `address`, once it has gone. Sending is a moment
   *  after the screen says it is queued. */
  async newestTo(address: string): Promise<Letter> {
    let found: Letter | undefined
    await expect(() => {
      found = this.all().reverse().find((one) => [one.to, ...(one.cc ?? []), ...(one.bcc ?? [])].join(', ').toLowerCase().includes(address.toLowerCase()))
      expect(found, `an email to ${address}`).toBeTruthy()
    }).toPass({ timeout: 30_000 })
    return found!
  }
}
