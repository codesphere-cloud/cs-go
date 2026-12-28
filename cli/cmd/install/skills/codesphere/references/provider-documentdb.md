# Codesphere DocumentDB (Managed Service) Reference

> **Last updated:** 2026-12-23 · **Source:** https://docs.codesphere.com/managed-services/providers/documentdb

> The documentation changes regularly. If you are facing issues, please refer to the official documentation:
> <https://docs.codesphere.com/managed-services/providers/documentdb>

## Overview

A MongoDB-compatible document database built on [DocumentDB](https://documentdb.io/), the open-source document engine for PostgreSQL. Applications connect with any MongoDB driver over TLS. **Preview** — schema/plans/behavior may still change.

| Property               | Value                                                |
| ---------------------- | ---------------------------------------------------- |
| Provider name          | `documentdb`                                         |
| Version                | `v1beta1`                                            |
| Category               | `Database`                                           |
| Scope                  | `global`                                             |
| Team singleton         | `false`                                              |
| Pause support          | `true`                                               |
| Backups / PITR         | `true` / `true` (PostgreSQL-format, not `mongodump`) |
| High availability      | Yes, with `instances: 3`                             |
| Updates                | One maintenance item for DocumentDB and PostgreSQL   |
| Storage autoscaling    | Supported; storage can only grow                     |

## Core Concepts

- **One endpoint**: the Mongo endpoint on port `27017` is the only way in. There is no PostgreSQL hostname or SQL access, and no read-only endpoint for replicas.
- **TLS is always on**: the client has to trust the cluster's internal CA. Codesphere base images trust it system-wide; custom images get it at `/etc/codesphere/ca-certificates/ca.pem`.
- **Plans size the whole instance**: CPU and memory of a plan cover PostgreSQL and the gateway together. With `instances: 3`, each instance gets the full plan, so it costs three times as much.
- **Partial MongoDB compatibility**: most, but not all, MongoDB commands and operators are supported. Change streams are **not** available. See the [DocumentDB reference](https://documentdb.io/docs/reference/).
- **Versions are managed by Codesphere**: there is no `version` config field.

## API / Syntax

### Config Schema

| Name       | Type   | Required | Description                                                          |
| ---------- | ------ | -------- | -------------------------------------------------------------------- |
| `userName` | string | No       | Name of the admin user. Default: `admin`. Immutable after creation. |

`userName` must start with a lowercase letter or `_`, contain only lowercase letters, digits and `_`, and be at most 63 characters long. It must not start with `documentdb`, `pg`, `citus` or `internal_role`, and can't be `postgres` or `streaming_replica`.

### Secrets Schema

| Name           | Type   | Required | Description                                                                              |
| -------------- | ------ | -------- | ---------------------------------------------------------------------------------------- |
| `userPassword` | string | No       | Password of the admin user, at least 16 characters. Generated if empty. Can be rotated. |

### Details / Output Schema

| Name            | Type    | Availability       | Description                                                                                             |
| --------------- | ------- | ------------------ | ------------------------------------------------------------------------------------------------------- |
| `hostname`      | string  | after provisioning | Internal hostname of the Mongo endpoint.                                                                |
| `port`          | integer | after provisioning | Mongo port (`27017`).                                                                                   |
| `dsn`           | string  | after provisioning | Connection string without the password: `mongodb://<userName>@<hostname>:27017/?tls=true`.              |
| `postgresImage` | string  | after provisioning | PostgreSQL image with the DocumentDB extension, as tag and digest.                                      |
| `gatewayImage`  | string  | after provisioning | Gateway image, as tag and digest.                                                                       |

### Plans

| Plan               | CPU    | Memory | Default storage |
| ------------------ | ------ | ------ | --------------- |
| `Small` (`id: 0`)  | 1 vCPU | 1 GiB  | 10 GiB          |
| `Medium` (`id: 1`) | 2 vCPU | 4 GiB  | 50 GiB          |
| `Large` (`id: 2`)  | 4 vCPU | 8 GiB  | 150 GiB         |

| Name        | Type    | Min   | Static | Description                                                                 |
| ----------- | ------- | ----- | ------ | --------------------------------------------------------------------------- |
| `cpu`       | number  | -     | Yes    | Set by the plan, priced as `cpu-tenths`.                                    |
| `memory`    | integer | -     | Yes    | Set by the plan (MiB), priced as `ram-mib`.                                 |
| `storage`   | integer | `512` | No     | Persistent storage (MiB), priced as `storage-mib`. Can only grow.           |
| `instances` | integer | -     | No     | `1` (single instance) or `3` (high availability).                           |

### Landscape Example

- **Example:**

```yaml
schemaVersion: v0.4
run:
  docs-db:
    provider:
      name: documentdb
      schemaVersion: v1beta1
    plan:
      id: 0
      parameters:
        storage: 10240
        instances: 1
    config:
      userName: admin
    secrets:
      userPassword: "${{ vault.documentDbPassword }}"
```

### Constructing Hostnames

- **Description:** Deterministic pattern: `ms-{providerName}-{providerVersion}-{teamId}-landscape-{workspaceId}-{serviceName}.rg-{teamId}`, lowercased, invalid chars → hyphens. For `documentdb`/`v1beta1`, service `db`, team `42`, workspace `100`: `ms-documentdb-v1beta1-42-landscape-100-db.rg-42`.
- **Example (shell):**

```bash
mongosh "mongodb://admin@ms-documentdb-v1beta1-$TEAM_ID-landscape-$WORKSPACE_ID-db.rg-$TEAM_ID:27017/?tls=true"
```

- **Example (landscape template):**

```yaml
env:
  MONGO_URL: mongodb://admin:${{ vault.documentDbPassword }}@ms-documentdb-v1beta1-${{ team.id }}-landscape-${{ workspace.id }}-db.rg-${{ team.id }}:27017/?tls=true
```

### Connecting — Terminal (`mongosh`)

- **Example:**

```bash
# Install mongosh
nix-env -iA nixpkgs.mongosh
# Prompts for the password
mongosh "mongodb://admin@<hostname>:27017/?tls=true"
```

### Connecting — Node.js (`mongodb` driver)

- **Example:**

```javascript
const { MongoClient } = require("mongodb");
const client = new MongoClient(process.env.MONGO_URL);
await client.connect();
const result = await client
  .db("app")
  .collection("messages")
  .insertOne({ message: "Hello Codesphere!" });
console.log(result.insertedId);
await client.close();
```

### Connecting — Custom Images

- **Note:** Node.js picks up the CA through `NODE_EXTRA_CA_CERTS`. Other drivers usually need `tlsCAFile=/etc/codesphere/ca-certificates/ca.pem`. The Java driver ignores `tlsCAFile`; import the CA into a trust store instead.

### Further Users

- **Description:** Create users with `createUser` in the `admin` database. Only two role sets are accepted: `readAnyDatabase`, or `readWriteAnyDatabase` together with `clusterAdmin`. Other built-in roles such as `root` or `readWrite` are rejected.

### Backups

- **Description:** Physical PostgreSQL backups with point-in-time recovery to any S3-compatible store, same mechanism as the `postgres` provider. A restore always creates a **new** service with all databases. To export or copy a single database, run `mongodump`/`mongorestore` yourself from a workspace.

## Common Pitfalls

- Using the provider name `ferretdb`: that provider was replaced by `documentdb` and is no longer available.
- Relying on change streams — not supported.
- Setting a `userPassword` with fewer than 16 characters — rejected.
- Turning off certificate verification (e.g. `tlsAllowInvalidCertificates`) instead of passing the CA file.
- Rotating the admin password with the Mongo `updateUser` command — Codesphere reverts it. Change the `userPassword` secret instead.
- Expecting backups to be `mongodump`-compatible — they are PostgreSQL physical backups.

## Known Documentation Discrepancies

> This section may be outdated. Please verify against the official documentation:
> <https://docs.codesphere.com/managed-services/providers/documentdb>

- The provider is a preview feature and may not be enabled on every installation. Check `GET /managed-services/providers`.

## Further Reading

- Official docs: <https://docs.codesphere.com/managed-services/providers/documentdb>
- PostgreSQL provider reference (shared backup mechanism): [provider-postgresql.md](./provider-postgresql.md)
- DocumentDB: <https://documentdb.io/>
- `mongodb` Node.js driver: <https://www.npmjs.com/package/mongodb>
