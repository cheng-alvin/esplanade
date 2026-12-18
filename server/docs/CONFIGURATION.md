# Server Configuration

`config.Load()` builds a `Config` in this precedence, highest first:

1. Environment variables prefixed `ESPLANADE_` (`github.com/caarlos0/env/v11`)
2. `config.yaml` in the working directory (optional; see `config.yaml.example`)
3. Built-in defaults (`config/config.go`, `defaults()`)

Durations use Go syntax (`15m`, `720h`). `ESPLANADE_CORS_ORIGINS` is comma-separated.
`server/config.yaml` is git-ignored; never commit real secrets.

## Keys

| YAML key | Env var | Default | Notes |
| --- | --- | --- | --- |
| `env` | `ESPLANADE_ENV` | `production` | `development` enables zap dev logging and the log-only email sender; `production` enforces TLS on the Mongo URI |
| `host` / `port` | `ESPLANADE_HOST` / `_PORT` | `0.0.0.0` / `8080` | |
| `log_level` | `ESPLANADE_LOG_LEVEL` | `info` | zap level name |
| `shutdown_timeout` | `ESPLANADE_SHUTDOWN_TIMEOUT` | `15s` | graceful shutdown bound |
| `cors_origins` | `ESPLANADE_CORS_ORIGINS` | none | `*` allows all; use only for local development |
| `mongo_uri` | `ESPLANADE_MONGO_URI` | **none** | required; credentials; env or secret store only |
| `mongo_database` | `ESPLANADE_MONGO_DATABASE` | `esplanade` | |
| `mongo_connect_timeout` | `ESPLANADE_MONGO_CONNECT_TIMEOUT` | `10s` | also bounds the initial ping |
| `mongo_server_selection_timeout` | `ESPLANADE_MONGO_SERVER_SELECTION_TIMEOUT` | `10s` | |
| `mongo_max_pool_size` / `mongo_min_pool_size` | `ESPLANADE_MONGO_MAX_POOL_SIZE` / `_MIN_POOL_SIZE` | `100` / `0` | |
| `jwt_secret` | `ESPLANADE_JWT_SECRET` | **none** | required; startup is fatal when empty |
| `access_token_ttl` | `ESPLANADE_ACCESS_TOKEN_TTL` | `15m` | |
| `refresh_token_ttl` | `ESPLANADE_REFRESH_TOKEN_TTL` | `720h` | sliding: each rotation extends it |
| `purge_retention` | `ESPLANADE_PURGE_RETENTION` | `720h` | added to expiry/invalidation to get `purge_at` |
| `verification_token_ttl` | `ESPLANADE_VERIFICATION_TOKEN_TTL` | `24h` | |
| `password_reset_token_ttl` | `ESPLANADE_PASSWORD_RESET_TOKEN_TTL` | `1h` | |
| `app_base_url` | `ESPLANADE_APP_BASE_URL` | empty | prefix for verify/reset links; empty yields relative links |
| `google_client_id` | `ESPLANADE_GOOGLE_CLIENT_ID` | empty | unset disables Google sign-in (logs a warning at startup) |
| `smtp_host` | `ESPLANADE_SMTP_HOST` | empty | unset is allowed only when `env` is `development` |
| `smtp_port` | `ESPLANADE_SMTP_PORT` | `587` | `465` switches to implicit SSL |
| `smtp_username` / `smtp_password` | `ESPLANADE_SMTP_USERNAME` / `_PASSWORD` | empty | plain auth is used only when a username is set |
| `smtp_from` | `ESPLANADE_SMTP_FROM` | empty | e.g. `Esplanade <no-reply@example.com>` |
| `rate_limit_requests` / `rate_limit_window` | `ESPLANADE_RATE_LIMIT_REQUESTS` / `_WINDOW` | `100` / `1m` | per client IP; non-positive values fall back to these defaults |
| `realtime_heartbeat_interval` | `ESPLANADE_REALTIME_HEARTBEAT_INTERVAL` | `30s` | SSE comment heartbeat; non-positive values use the default |
| `realtime_max_payload_bytes` | `ESPLANADE_REALTIME_MAX_PAYLOAD_BYTES` | `16384` | maximum raw JSON payload size; non-positive values use the default |
| `realtime_max_subscribers_per_user` | `ESPLANADE_REALTIME_MAX_SUBSCRIBERS_PER_USER` | `16` | active SSE streams per user; non-positive values use the default |
| `apns_key_path` | `ESPLANADE_APNS_KEY_PATH` | empty | path to a token-auth `.p8` key; mutually exclusive with `apns_key_pem` |
| `apns_key_pem` | `ESPLANADE_APNS_KEY_PEM` | empty | `.p8` private key PEM; env or secret store only, never committed |
| `apns_key_id` / `apns_team_id` / `apns_bundle_id` | `ESPLANADE_APNS_KEY_ID` / `_TEAM_ID` / `_BUNDLE_ID` | empty | required with an APNs key |
| `apns_environment` | `ESPLANADE_APNS_ENVIRONMENT` | `production` | `production` or `sandbox` |
| `fcm_credentials_path` | `ESPLANADE_FCM_CREDENTIALS_PATH` | empty | service-account JSON path; mutually exclusive with `fcm_credentials_json` |
| `fcm_credentials_json` | `ESPLANADE_FCM_CREDENTIALS_JSON` | empty | service-account JSON; env or secret store only, never committed |
| `fcm_project_id` | `ESPLANADE_FCM_PROJECT_ID` | empty | required with FCM credentials |

Push delivery is optional in every environment. With both providers unset, startup
logs a warning, native wake-ups are disabled, registration storage remains available,
and realtime delivery continues over SSE. Each provider may be enabled independently.
An incomplete enabled provider (for example, an APNs key without its key ID) is a
startup error. APNs and FCM wake-ups carry only an event ID and event type, never the
realtime payload.

## Production requirements

- `ESPLANADE_MONGO_URI` must use `mongodb+srv://`, or include `tls=true` / `ssl=true`;
  otherwise `esmongo.New` refuses to start. The database user should have `readWrite` on
  the application database only.
- `ESPLANADE_JWT_SECRET` must be set (HS256 signing key).
- SMTP must be configured (`smtp_host`); the log-only sender writes one-time tokens into
  logs and is rejected outside `development`. SMTP always requires TLS (mandatory
  policy, no plaintext fallback).

## Adding a setting

1. Add a field to `Config` with both `yaml:"..."` and `env:"..."` tags (add
   `envSeparator:","` for lists).
2. Set a default in `defaults()` when one is safe; leave secrets without a default.
3. Document it in `config.yaml.example` (secrets only as a commented placeholder) and in
   the table above.
