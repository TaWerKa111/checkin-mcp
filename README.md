# Check-in MCP

[![Discussions](https://img.shields.io/badge/GitHub-Discussions-9cff48?style=flat-square&logo=github&logoColor=black)](https://github.com/dadg-tech/checkin-mcp/discussions) [![Support via Tribute](https://img.shields.io/badge/Support-Tribute-22b8ff?style=flat-square&logo=telegram&logoColor=white)](https://web.tribute.tg/d/WNc)

> **Free, read-only & open-source — connect your garage in a minute and use it!** Questions or tool ideas? Open a thread in [Discussions](https://github.com/dadg-tech/checkin-mcp/discussions).

Check-in MCP gives a Model Context Protocol client read-only access to an existing Check-in garage database over stdio. The database must already exist and contain an initialized garage.

## Build

Use Go 1.26 or newer.

```sh
CGO_ENABLED=0 go build -o ./bin/checkin-mcp ./cmd/checkin-mcp
```

## Connect a client

Point `DATA_DIR` at the directory containing `checkin.sqlite`. The process needs the same file access as a SQLite reader, including access to any WAL and SHM files. Keep the database on its backend host if the garage runs remotely. An MCP client can launch `checkin-mcp` on that host over SSH using a trusted host key and a restricted account or forced command.

For clients that accept an `mcpServers` configuration, use absolute paths:

```json
{
  "mcpServers": {
    "checkin": {
      "command": "/absolute/path/to/checkin-mcp",
      "env": {
        "DATA_DIR": "/absolute/path/to/garage-data"
      }
    }
  }
}
```

## Tools

| Tool | Result |
| --- | --- |
| `get_car` | Car description, odometer and fuel statistics |
| `get_maintenance` | Maintenance and document deadlines |
| `list_open_issues` | Open vehicle issues |
| `get_expense_summary` | Expenses grouped by category for a month |
| `search_journal` | Expenses and service logs filtered by text, dates, scope or category |

Monetary fields ending in `Kopecks` are integers. The monthly summary accepts `YYYY-MM` and defaults to the current month on the server. Journal totals cover the returned expenses.

---

## More from DADG Labs

- [LocalLLMBar](https://github.com/dadg-tech/LocalLLMBar) — Monitor and unload local LLMs on Apple Silicon
- [MicPin (SteadyMic)](https://github.com/TaWerKa111/MicPin) — Keep your preferred mic selected when AirPods connect
- [handy-ru-mlx](https://github.com/dadg-tech/handy-ru-mlx) — Local Russian dictation on Apple Silicon
- [local-kb](https://github.com/dadg-tech/local-kb) — Local knowledge base for coding agents
- [sync-harnesses](https://github.com/dadg-tech/sync-harnesses) — Sync coding-agent rules and MCP configs
- [Корзина](https://github.com/dadg-tech/vkusvill-codex-marketplace) — Grocery lists and shopping comparisons in Codex

[All DADG Labs projects](https://dadg-tech.github.io)

## Support

**checkin-mcp** is free and open-source — please use it with Claude, Codex, or any MCP client.

If it makes tracking your car easier, you can support the project via **[Tribute](https://web.tribute.tg/d/WNc)** ([open in Telegram](https://t.me/tribute/app?startapp=dWNc)) ☕
