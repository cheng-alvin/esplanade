# Esplanade Server Docs

The Esplanade server is a Go REST API backed by MongoDB. These docs describe the code as
built; when code and docs disagree, the code wins and the doc should be fixed.

| Doc | Covers |
| --- | --- |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | Package map, startup and shutdown, request pipeline, response format, known gaps |
| [CONFIGURATION.md](./CONFIGURATION.md) | Every config key, its env var, default, and production requirements |
| [AUTHENTICATION.md](./AUTHENTICATION.md) | Token model, endpoints, flows, error codes, security rules, protecting routes |
| [REALTIME.md](./REALTIME.md) | Module-owned event endpoints over the shared broker, push wake-ups, delivery limits, and error codes |
| [DATA_ACCESS.md](./DATA_ACCESS.md) | MongoDB primitives, collections, indexes, soft delete and TTL, conventions |
| [ADDING_ENDPOINTS.md](./ADDING_ENDPOINTS.md) | How handlers, error mapping, and routes fit together when adding an endpoint |

Task playbooks for agents live in the repository's `.skills/` folder.
