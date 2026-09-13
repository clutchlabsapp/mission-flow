[Documentation](../README.md) › [Development](architecture.md)

# LLM features — design notes

> **Nothing here is built.** This is a working plan, written so someone else can
> pick the thread up without re-deriving the reasoning. Where it says "would",
> it means no code exists yet.

## The short version

Start with three things and no retrieval at all:

1. **Provider configuration** in Setup — one adapter for Anthropic, one for
   anything OpenAI-compatible, so SaaS and a local Ollama are the same feature.
2. **Record summarise** — "summarise this donor's history" on a record page.
3. **Natural language → View** — a sentence becomes a saved
   [View](../admin/views.md), which the user can see, correct and keep.

No embeddings, no vector store, no chat. Those come later, if at all.

## Why that order

**Most CRM questions are queries, not retrieval.** "How much did they give last
year" has an exact answer that the query engine already computes. Reaching for
RAG first solves a problem this data mostly doesn't have, and does it less
accurately than a `WHERE` clause.

**`ViewDef` is the thing to generate.** It is a small, closed, Codable struct —
`objectApiName`, `columns`, `filters`, `filterLogic`, `sorts`, `rowLimit`,
`summarizeBy`, `aggregates` (`server/Sources/App/Metadata/ViewDef.swift`). As a
model output target it beats prose or SQL on every axis that matters here:

- It is **validatable** — `ViewController.validate` already rejects unknown
  columns, unknown filter fields and unsummarizable shapes.
- It is **inspectable** — the user sees the filters, not just an answer. A wrong
  filter is visible; a wrong sentence is not.
- It is **correctable and reusable** — it saves as a View, which already drives
  list screens, reports and dashboard tiles.
- It **cannot bypass permissions**, because running it goes through
  `RecordService` like every other read.

That last point is the whole argument. A model that emits a query definition
can be wrong; a model that emits an answer can be wrong *and* unfalsifiable.

**Chat is the natural second step**, not the first. It is the same tools with a
conversation on top, and it is much harder to make trustworthy over financial
records.

## What already exists that this should use

| Piece | Where | Why it matters |
| --- | --- | --- |
| Object metadata | `Metadata/ObjectSchema.swift` | Tool and prompt schemas can be **generated** from the live schema rather than hand-written, so a new custom object is usable the moment it is saved |
| `ViewDef` | `Metadata/ViewDef.swift` | The output target above |
| `RecordService` | `Services/RecordService.swift` | The only permission-correct read path. Object, field and row rules all live here |
| `AuthContext` | `Middleware/Auth.swift` | `object(_:)`, `fieldAccess(object:field:)`, and the sharing model decide what a given user may see |
| Search index | `Services/SearchIndexService.swift` | FTS5-with-trigram on SQLite, `pg_trgm` on Postgres. **Lexical retrieval already exists and is already maintained** |
| Event feed | `Events/`, `Controllers/EventController.swift` | If an embedding index is ever built, this is how it stays current — the change stream is already there, with cursors |
| Audit log | `Services/AuditLog.swift` | Where "who sent what to which model" belongs |
| Branding | `Models/Branding.swift`, `Controllers/BrandingController.swift` | The pattern to copy for provider settings: one singleton row, an admin screen, a public read |

## The hard constraint: permissions

**Retrieval must never be the authority on who sees what.**

The safe shape is: retrieval returns *candidate record ids only*, then the rows
are re-fetched through `RecordService` as the asking user. Object permission,
field-level `hidden`, and row-level sharing then all apply exactly as they do on
a screen, and anything the user cannot see is dropped before it reaches a
prompt.

The tempting shortcut — embedding record text and answering from the index — is
how a donor list leaks. An index inherits no ACL of its own; two users asking
the same question must get different context.

Specifics to get right:

- Hidden fields must be stripped **before** the prompt is built, not after.
- A summary of a record the user may not read is still a disclosure.
- If embeddings are ever stored, they are derived from record content and must
  be treated as having the same sensitivity as the record.

## Data egress

A SaaS provider means donor PII leaves the building. For the organisations this
product is for, that is a governance decision, not a technical one:

- Off by default.
- An explicit, admin-visible choice naming the provider and endpoint.
- Recorded in the [audit log](../admin/audit-log.md) — the table exists, and
  "who sent what to which model, and when" is exactly what an auditor asks.
  Record the *fact and shape* of the call (user, feature, object, record count,
  provider, model), not the prompt body.

A local provider (Ollama, llama.cpp, LM Studio, vLLM) sidesteps this entirely,
which is why both must work from day one rather than local being a later
retrofit.

## Providers

Two adapters cover effectively the whole field:

**Anthropic** — there is **no official Swift SDK**, so this is raw HTTP against
`POST https://api.anthropic.com/v1/messages`.

| | |
| --- | --- |
| Headers | `x-api-key: <key>`, `anthropic-version: 2023-06-01`, `content-type: application/json` |
| Model ids | `claude-opus-5`, `claude-sonnet-5`, `claude-haiku-4-5` — **exact strings, never date-suffixed** |
| Thinking | `"thinking": {"type": "adaptive"}`. On Opus 5 / Sonnet 5 the old `budget_tokens` form is **rejected with a 400** |
| Effort | `"output_config": {"effort": "low"…"max"}` — nested in `output_config`, not top-level |
| Structured output | `"output_config": {"format": {…}}` — the older `output_format` is deprecated |
| Tools | `tools: [{name, description, input_schema}]`; add `"strict": true` on the tool definition for schema-valid arguments |
| Prefill | **Not supported** — an assistant prefill returns 400. Use structured outputs to constrain the shape instead |
| Long output | Stream (`"stream": true`) rather than raising `max_tokens` on a blocking request |
| Refusals | Check `stop_reason` **before** reading `content`; `"refusal"` carries `stop_details` |
| Caching | `cache_control: {type: "ephemeral"}` on the last stable block; verify with `usage.cache_read_input_tokens` |

Response shape: `content` is an **array of blocks** — filter to `type == "text"`
rather than assuming `content[0]`.

**OpenAI-compatible** — `POST {base}/v1/chat/completions` covers Ollama,
llama.cpp, LM Studio, vLLM, OpenAI and most hosted providers. Config is base
URL + model + optional key.

Config shape, following `Branding`: a singleton row holding provider kind, base
URL, model, and an encrypted key, with an admin screen and an on/off switch.
The key must never reach the browser — the branding controller's split between a
public read and an admin write is the right precedent.

## Retrieval, when it is needed

Only reach for this once structured tools are working and notes-style questions
are demonstrably unanswered.

| Approach | Notes |
| --- | --- |
| **Lexical** (`SearchIndexService`) | Free — the index exists and maintains itself. Reuse it before building anything |
| **pgvector** | Fine on Postgres; not available on SQLite, and not in the stock `postgres:16-alpine` image |
| **sqlite-vec** | `sqlite-nio` vendors SQLite but exposes **no Swift wrapper for `sqlite3_enable_load_extension`** — needs a C shim or a patch. Verify before promising it |
| **Brute-force cosine in Swift** | Embeddings stored as JSON, scanned per query. Ugly, but portable across both engines with no new dependency, and fine at nonprofit scale |

The engine split is the real constraint. Anything that works only on Postgres
breaks the single-file SQLite install, which is the deployment this product has
been deliberately shaped around.

## Open questions

- Does record summarise need the related lists, or just the record? Related
  lists are where the value is, and also where the context budget goes.
- For NL → View: one shot with the schema in the prompt, or a tool loop that
  lets the model ask about fields it needs? The first is cheaper and probably
  enough given the schema is small.
- Should a generated View be saved automatically, or previewed and saved on
  confirmation? Previewing is safer and matches how the builder already works.
- Per-user or per-org rate limiting, and who pays for tokens.
- Is there an appetite for the feature to be *removable* — a build without any
  LLM code — for installs whose funders forbid it?

## What has been checked, and what has not

Verified in this repository: the `ViewDef` shape, `RecordService` as the sole
permission-correct path, the search index's two engine backends, and that
`sqlite-nio` ships no extension-loading wrapper.

Taken from the Claude API reference rather than memory: model ids, the adaptive
thinking form, `output_config` placement, the prefill removal, and the refusal
handling. These have changed before and are worth re-checking against the
current reference before writing the client.

Not checked: any of it running. No LLM code exists.
