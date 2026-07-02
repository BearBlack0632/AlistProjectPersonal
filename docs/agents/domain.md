# Domain Docs

This project uses a **single-context** layout.

## Layout

```
/
├── CONTEXT.md          ← domain glossary (at repo root)
├── docs/
│   └── adr/            ← architectural decision records
│   └── agents/         ← agent configuration docs
└── src/                ← source code
```

## Consumer rules

- Read `CONTEXT.md` first to understand the domain vocabulary
- Check `docs/adr/` for past architectural decisions before proposing new ones
- Use the glossary terms from `CONTEXT.md` consistently in code, tests, and documentation
- When a new domain term is resolved, update `CONTEXT.md` immediately
