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
| `battery.max_payload_bytes` | `ESPLANADE_BATTERY_MAX_PAYLOAD_BYTES` | `1024` | max decoded battery payload size, bytes |
| `battery.max_future_skew` | `ESPLANADE_BATTERY_MAX_FUTURE_SKEW` | `5m` | max accepted clock skew for a device-reported `ts` |
| `battery.stale_after` | `ESPLANADE_BATTERY_STALE_AFTER` | `10m` | record is reported stale after this without an update; must be `< battery.record_ttl` |
| `battery.record_ttl` | `ESPLANADE_BATTERY_RECORD_TTL` | `24h` | records not updated within this are swept |
| `battery.sweep_interval` | `ESPLANADE_BATTERY_SWEEP_INTERVAL` | `1m` | background expiry sweep period |
| `battery.ownership_cache_ttl` | `ESPLANADE_BATTERY_OWNERSHIP_CACHE_TTL` | `30s` | positive ownership lookups are cached this long |
| `battery.rate_limit_per_sec` | `ESPLANADE_BATTERY_RATE_LIMIT_PER_SEC` | `1` | per-device token rate |
| `battery.rate_limit_burst` | `ESPLANADE_BATTERY_RATE_LIMIT_BURST` | `5` | per-device token bucket burst |

Battery keys live under a nested `battery:` mapping in YAML and use the `ESPLANADE_BATTERY_` env prefix. All battery values must be positive, and `battery.stale_after` must be less than `battery.record_ttl`, or `Load()` fails.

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
   `envSeparator:","` for lists). Nested mappings (e.g. `battery`) instead use
   `yaml:"..."` + `envPrefix:"..._"` on the parent struct field and plain
   `env:"..."` tags on the children.
2. Set a default in `defaults()` when one is safe; leave secrets without a default.
3. Document it in `config.yaml.example` (secrets only as a commented placeholder) and in
   the table above.
