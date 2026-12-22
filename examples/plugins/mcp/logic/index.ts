import { answer } from "./protocol"
import { readTools, writeTools } from "./tools"

// Two addresses, so an administrator can allow looking without adding.
export const endpoints = {
  read: (request: any) => answer(request, readTools),
  write: (request: any) => answer(request, [...readTools, ...writeTools]),
}
