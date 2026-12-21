// The Model Context Protocol in its simplest form: each POST holds one
// JSON-RPC message and gets one JSON answer. No sessions and no streaming.

export interface Tool {
  name: string
  description: string
  inputSchema: object
  annotations: { readOnlyHint: boolean; destructiveHint?: boolean }
  run(input: any): unknown
}

// Protocol versions this speaks, newest first.
const versions = ["2025-06-18", "2025-03-26"]

const json = (body: object, status = 200) => ({ status, body })
const problem = (id: unknown, code: number, message: string, status = 200) =>
  json({ jsonrpc: "2.0", id: id ?? null, error: { code, message } }, status)

export function answer(request: any, tools: Tool[]) {
  let message: any
  try {
    message = JSON.parse(request.body)
  } catch {
    return problem(null, -32700, "The request is not JSON", 400)
  }
  if (!message || message.jsonrpc !== "2.0" || typeof message.method !== "string") {
    return problem(null, -32600, "Send one JSON-RPC 2.0 request", 400)
  }
  const { id, method, params } = message
  // A message without an id is a notification, which gets no answer.
  if (id === undefined) return { status: 202 }

  switch (method) {
    case "initialize":
      return json({
        jsonrpc: "2.0",
        id,
        result: {
          protocolVersion: versions.includes(params?.protocolVersion) ? params.protocolVersion : versions[0],
          capabilities: { tools: {} },
          serverInfo: { name: "MissionFlow", version: "1.0.0" },
        },
      })
    case "ping":
      return json({ jsonrpc: "2.0", id, result: {} })
    case "tools/list":
      return json({ jsonrpc: "2.0", id, result: { tools: tools.map(({ run, ...tool }) => tool) } })
    case "tools/call": {
      const tool = tools.find((t) => t.name === params?.name)
      if (!tool) return problem(id, -32602, `No such tool: ${params?.name}`)
      try {
        const text = JSON.stringify(tool.run(params.arguments ?? {}))
        return json({ jsonrpc: "2.0", id, result: { content: [{ type: "text", text }] } })
      } catch (e) {
        // The assistant sees why, and can try again.
        const text = e instanceof Error ? e.message : String(e)
        return json({ jsonrpc: "2.0", id, result: { content: [{ type: "text", text }], isError: true } })
      }
    }
  }
  return problem(id, -32601, `Unknown method: ${method}`)
}
