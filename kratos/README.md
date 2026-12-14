# Sign-in service (Ory Kratos)

[Ory Kratos](https://www.ory.sh/docs/kratos/) handles accounts for the site:
sign-up, sign-in, sessions, email verification, password reset and optional
two-factor sign-in. It is self-hosted and stores its data in its own
`kratos` database on our Postgres server. Our React app draws every page
itself; Kratos only answers JSON.

| File                  | What it is                                                     |
| --------------------- | -------------------------------------------------------------- |
| `kratos.yml`          | Settings shared by dev and production (no secrets)             |
| `identity.schema.json`| What an account holds: just an email address for now           |
| `google.jsonnet`      | Maps a Google sign-in to an account (copies a verified email)  |
| `init-db.sh`          | Creates the `kratos` Postgres role and database if missing     |
| `smoke_test.py`       | Checks a running Kratos is set up as expected (CI runs it)     |

## How the browser reaches it

```text
browser ──/auth/*──> web (Vite in dev, Caddy in production) ──> kratos:4433 (public API)
```

The `/auth` prefix is removed on the way through, so `/auth/sessions/whoami`
reaches Kratos as `/sessions/whoami`. Because Kratos sits on the site's own
origin, its session cookie (`pwhfl_session`) is first-party and no CORS is
needed. The admin API (port 4434) is never published or proxied.

## What's turned on

- **Email + password.** Passwords need 10+ characters, can't be too close
  to the email, and are checked against known data breaches with
  [Have I Been Pwned](https://haveibeenpwned.com/API/v3#PwnedPasswords).
  Only the first 5 characters of the password's SHA-1 hash leave the server.
  If that service can't be reached, sign-up still works (`ignore_network_errors`).
- **Optional 2FA:** an authenticator app (TOTP) plus one-time backup codes.
  Once someone turns it on, every sign-in asks for it.
- **Email codes** for verifying an address and resetting a password. Reset
  doesn't reveal whether an email has an account.
- **Sessions** last 30 days. Changing a password or 2FA needs a sign-in in
  the last 15 minutes.
- **Google sign-in** is wired up but off until real keys exist (below).
- Apple sign-in comes after launch.

## Local development

`docker compose up` starts `kratos-db` and `kratos-migrate` (one-shot jobs),
then `kratos` and `mailpit`. Every email Kratos sends lands in Mailpit at
<http://localhost:8025>; nothing leaves your machine.

Check it's up: <http://localhost:5173/auth/health/ready> should say
`{"status":"ok"}`.

Run the smoke test against your local stack (Linux, where container IPs are
reachable; on a Mac, CI runs it for you):

```sh
ip() { docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$(docker compose ps -q "$1")"; }
python3 kratos/smoke_test.py "http://$(ip kratos):4433" "http://$(ip mailpit):8025"
```

In CI, the required "Sign-in service (Kratos)" job runs it with
`--no-breach-check`. The live Have I Been Pwned lookup runs in its own job,
"Breached-password check (live)", with `--require-breach-check`: it fails if
that service can't be reached, so a green run always means the lookup ran.
It isn't a required check because it depends on an outside service.

## Production settings

Production sets these environment variables on the `kratos` service. Never
commit real values. Give the `kratos` service only the `kratos` role's
password, never the Postgres admin's or the app's, so a compromised Kratos
can't reach the app's tables. (In dev every password is a public local
value, so this only matters in production.)

| Variable                                     | Value                                                                 |
| -------------------------------------------- | --------------------------------------------------------------------- |
| `DSN`                                        | `postgres://kratos:<password>@db:5432/kratos?sslmode=disable&max_conns=10` |
| `SECRETS_COOKIE`                             | Random, at least 32 characters (`openssl rand -hex 32`)               |
| `SECRETS_CIPHER`                             | Random, exactly 32 characters (`openssl rand -hex 16`)                |
| `SECRETS_PAGINATION`                         | Random (`openssl rand -hex 32`). Must be set: see CVE-2026-33503.     |
| `SERVE_PUBLIC_BASE_URL`                      | `https://<site>/auth/`                                                |
| `SELFSERVICE_DEFAULT_BROWSER_RETURN_URL`     | `https://<site>/`                                                     |
| `SELFSERVICE_ALLOWED_RETURN_URLS`            | A JSON list: `["https://<site>"]`                                   |
| `SELFSERVICE_FLOWS_*_UI_URL`                 | `https://<site>/sign-in` and so on, matching `kratos.yml`             |
| `COURIER_SMTP_CONNECTION_URI`                | `smtps://resend:<Resend API key>@smtp.resend.com:465`                 |
| `COURIER_SMTP_FROM_ADDRESS`                  | An address on a domain verified in Resend                             |
| `SQA_OPT_OUT`                                | `true` (no usage telemetry to Ory)                                    |

To turn on Google sign-in, create an OAuth client in Google Cloud
(redirect URI `https://<site>/auth/self-service/methods/oidc/callback/google`)
and set:

```sh
SELFSERVICE_METHODS_OIDC_ENABLED=true
SELFSERVICE_METHODS_OIDC_CONFIG_PROVIDERS='[{"id":"google","provider":"google","client_id":"<id>","client_secret":"<secret>","mapper_url":"file:///etc/config/kratos/google.jsonnet","scope":["openid","email"]}]'
```

Locally the same two settings come from `KRATOS_GOOGLE_ENABLED` and
`KRATOS_OIDC_PROVIDERS` in `.env` (see `.env.example`).

## Updating Kratos

The image is pinned by digest in `compose.yaml` (two places share it via a
YAML anchor). To update: pick a release at least a day old, check
[OSV](https://osv.dev/list?q=github.com%2Fory%2Fkratos) for advisories, read
the release notes for config changes, update the tag and digest together,
and set `version:` in `kratos.yml` to match. `kratos-migrate` applies the
new release's database changes on the next start.
