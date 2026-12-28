# DocumentDB — Interview Guide

> **Companion to:** `provider-documentdb.md`. If the two disagree, the schema file wins.

> **Used by:** `codesphere-add-managed-service` Phase 3, when the target provider is `documentdb` (the user will likely say "documentdb" or "mongo(db)"). If the user asks for `ferretdb`, tell them it was replaced by `documentdb` and continue with this guide.

## Purpose

A MongoDB-compatible database built on PostgreSQL. The things worth walking a user through are storage, high availability, and the MongoDB compatibility gaps.

## Question flow

### 1. Service name
Same as Postgres.

### 2. Plan
Default silently to `Small` (`id: 0`). **Ask about `storage`** (default `10240` MiB, can only grow later). Suggest a larger plan only if the user mentions load or data size.

### 3. High availability
Default `instances: 1`. Mention `instances: 3` if the user describes a production setup: it survives the loss of an instance but costs three times as much, because every instance gets the full plan.

### 4. Admin user
Default `userName: admin`. Mention that it can't be changed after creation only if the user wants a different name.

### 5. Secrets
One secret: `userPassword` for the admin user, at least 16 characters. Suggest a vault key like `<serviceName>UserPassword`.

### 6. Compatibility caveat — surface this proactively
Change streams are not supported, and neither are some other MongoDB commands and operators. If the user's request depends on them (or they ask "do I need to know anything"), mention this explicitly rather than letting them discover it later. This isn't a question to ask, it's a heads-up to volunteer.

### 7. TLS
Every connection uses TLS. Codesphere base images work as they are. If the consuming service uses a custom image, point to the CA file described in `provider-documentdb.md`.

### 8. Backups
Same mechanism as Postgres underneath (physical PostgreSQL backups, not `mongodump`-compatible) — mention this distinction plainly if the user opts into backups.

### 9. Extensions / plugins
**Not applicable** — there is no SQL access to the underlying PostgreSQL.

## What NOT to ask

- Anything implying full MongoDB feature parity (e.g. change streams) — these aren't configurable options, they're just unsupported. Don't present them as a choice.
- The DocumentDB or PostgreSQL version — Codesphere manages it.
- Extensions — not a concept for this provider.

## Defaults quick-reference

| Field | Default | Ask explicitly? |
|---|---|---|
| `plan.id` | `0` (Small) | No, unless load or data size is mentioned |
| `plan.parameters.storage` | `10240` | **Yes** |
| `plan.parameters.instances` | `1` | No, mention `3` for production |
| `config.userName` | `admin` | No |
| Backups | disabled | **Yes** (opt-in; mention it's Postgres-format, not `mongodump`) |
| MongoDB compatibility gaps | — | Proactively mention if relevant, not a question |
