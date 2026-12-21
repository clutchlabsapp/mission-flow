# AI Assistant Tools: an MCP server as a plugin

A sample MissionFlow plugin that lets an AI assistant use MissionFlow through a
short list of tools. It speaks MCP (Model Context Protocol), the standard many
assistants use to work with other software.

It has two addresses, and both start turned off:

| Endpoint | Tools |
| --- | --- |
| **Look things up** (`/api/plugins/mcp/read`) | `find_person`, `read_record`, `list_records` |
| **Look things up, and add tasks and notes** (`/api/plugins/mcp/write`) | The same three, plus `add_task` and `add_note` |

The tools reach people, groups, initiatives, participation, tasks, and
interactions. They don't reach gifts. Nothing can change or delete an existing
record.

## Trying the plugin

1. Publish this folder as its own git repository and tag it `v1.0.0`.
2. Install it in **Setup › Plugins** by the repository's address.
3. Select **Endpoints** on its row, and turn on the one you want.
4. In **Setup › API tokens**, issue a token. The assistant sees and adds only
   what that token's user can, so pick a user with a limited profile.
5. Give the assistant the address and the token. In Claude Code, for example:

```sh
claude mcp add --transport http missionflow https://crm.example.org/api/plugins/mcp/read \
  --header "Authorization: Bearer mf_..."
```

The assistant must let you set an `Authorization` header. One that only offers
to sign in through a web page (OAuth) can't connect.

What the assistant reads goes to the company that runs it. Check that your
organization allows that before you connect one.

The [plugins documentation](../../../docs/admin/plugins.md#endpoints) explains
endpoints.
