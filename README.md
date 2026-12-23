# Technex 2027 CA backend

Go/Fiber API with MongoDB. The database connection comes from `MONGO_URI`;
`MONGO_DB_NAME` defaults to `ca_portal`. The repository contains no production
database credentials. The local setup below uses `ca_portal_local`.

## Run locally

Prerequisites: Go 1.25+ and Docker Compose. From this directory:

```sh
docker compose -f docker-compose.local.yml up -d --wait
# First setup only: copy .env.local.example to .env, then replace its two secret placeholders.
go run .
```

The local `.env` created during setup already contains random development secrets.
It is ignored by Git. MongoDB is bound to `127.0.0.1:27027`, uses a named Docker
volume, and requires no Atlas account. It is deliberately only reachable locally.
The backend runs at `http://localhost:6969`; `/health` checks database connectivity
and session configuration. Local recovery emails appear in Mailpit at
`http://localhost:8025` and are never sent to real inboxes.

In the frontend directory, set `.env.local`:

```dotenv
NEXT_PUBLIC_API_BASE_URL=http://localhost:6969
```

Then run `npm ci` and `npm run dev`. Open `http://localhost:3000/register`.
Registration, login, profiles, tasks and referrals use MongoDB. For local password
recovery, set the `SMTP_*` values in `.env.local.example` in your ignored `.env`,
restart `go run .`, and use `/forgot-password` on the frontend. In production,
replace Mailpit with a real SMTP service and configure `RECOVERY_SECRET`.

Stop MongoDB with `docker compose -f docker-compose.local.yml down`. Account data
survives this command. Do not add `-v` unless you intend to erase the local database.

## Test

```sh
go test ./...
go vet ./...
docker run -d --rm --name technex-ca-review-mongo -p 127.0.0.1:27028:27017 mongo:7.0
TEST_MONGO_URI=mongodb://127.0.0.1:27028 go test -tags=integration ./... -count=1
docker stop technex-ca-review-mongo
```

Integration tests accept only the disposable localhost MongoDB on port 27028,
create a uniquely named test database, and remove it afterwards. They cover
registration/login/profile, validation, referrals, duplicate accounts, CORS,
admin restrictions, protected profile fields, and missing-session configuration.

## Deployment changes

- Task creation/update/deletion and submission review require a signed-in account
  listed in `ADMIN_USERNAMES`. Leave it empty until organizer accounts have been
  created and verified; never pre-authorize an unclaimed username.
- User profile edits cannot overwrite points, credentials, identity, or referral state.
- Registration checks session configuration before inserting a user.
- Unique MongoDB indexes enforce username, email and phone uniqueness. Existing
  duplicate records must be resolved before startup can create those indexes;
  the application never deletes old records automatically.
- The Docker image runs as a non-root user in `/app`, listens on 6969, and excludes
  local environment files from its build context.

## Cloudflare Containers (deployment deferred)

This native Go server needs Cloudflare Containers, rather than a Pages deployment.
The prepared `wrangler.jsonc` and `cloudflare/worker.ts` route requests to one named
container, pass runtime settings to Go, wait for `/health`, and allow it to sleep
after five minutes of inactivity. MongoDB must be hosted separately for deployment.

Requirements: Workers Paid plan, Docker with the Buildx plugin (`docker buildx version`), Node 22+, an authenticated Cloudflare
account, and a MongoDB deployment reachable from the container. Check the MongoDB
network access rules for your chosen hosting arrangement before deployment.

1. Install the deployment tools with `npm ci`, then run `npm run check:cloudflare`.
2. Set `CORS_ORIGINS` and `FRONTEND_URL` in `wrangler.jsonc` to the real frontend
   origin. Set `MONGO_DB_NAME` to your intended production database.
3. Store `MONGO_URI` and `JWT_SECRET` as Worker secrets using
   `npx wrangler secret put MONGO_URI` and `npx wrangler secret put JWT_SECRET`.
   For recovery emails, also configure `RECOVERY_SECRET`, `SMTP_HOST`, `SMTP_PORT`,
   `SMTP_EMAIL`, and `SMTP_PASSWORD`. Never commit secret values.
4. When ready to deploy, authenticate with `npx wrangler login` and run
   `npm run deploy:cloudflare`. Allow time for initial container provisioning.
5. Confirm the deployed `/health` returns HTTP 200. Set the frontend hosting
   variable `NEXT_PUBLIC_API_BASE_URL` to the backend's HTTPS origin (no `/api`
   suffix), then rebuild and redeploy the frontend.
6. Repeat registration, refresh, logout and login against the deployed URLs.

Local verification passed for the Go tests, database integration tests, frontend
build, browser registration/login flow, Cloudflare Worker TypeScript check, and
Docker image registration/profile flow. Cloudflare's deployment dry run reached
the Docker build step but this workstation is missing Buildx; install that plugin
before the deployment rehearsal. No Cloudflare resources have been deployed.

Runtime environment changes take effect on the container's next start. Restart
the container after changing secrets/settings instead of assuming an already
running Go process has picked them up.

References: [Go container setup](https://developers.cloudflare.com/containers/get-started/),
[runtime environment](https://developers.cloudflare.com/containers/examples/env-vars-and-secrets/),
[pricing](https://developers.cloudflare.com/containers/platform/pricing/).
