# Setup guide: deploying on Railway

This guide records the Railway template that deploys an instance, walks the first steps after a deploy, and lists what Railway tells the template's author. The template itself lives in Railway: Railway reads no configuration file from this repository when it deploys a template's services, so this guide is the template's record. A test in `server/cmd/deploysmoke` holds the two variable tables below to the instance's and the migrator's own configuration tables.

Railway's documentation is cited by page under https://docs.railway.com/, as read on 6 October 2026.

## The template

The template is published on Railway's marketplace as `mentor-scaffold`, at https://railway.com/deploy/mentor-scaffold, from the supplier's workspace. It sources this repository, `bird66-coach/bird66-template`, on `main`.

**Maintainer's note.** This repository is never moved or renamed once the template exists. Railway's link from a template's service to its source repository does not survive a move or a rename, so every deploy's link to it would break (Railway staff, 30 March 2026, station.railway.com).

The template has three services: Postgres, the migrator and the instance. The migrator and the instance build from this repository's `Dockerfile`, one image holding both binaries. Nothing under `server/` depends on Railway: the same image runs with plain Docker against the official Postgres image, which CI's deploy check does on every push.

### Postgres

Railway's own Postgres database service, added in the template composer. It brings its own variables (`PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE`, `DATABASE_URL`), its generated password and its volume (databases/postgresql).

| Setting | Value |
| --- | --- |
| Name | `Postgres` |
| Image | `ghcr.io/railwayapp-templates/postgres-ssl:18.6@sha256:359787d899063c1e3bdae85e8999230d251ffbb937e8256195cd81f482cdfc95` |
| Public networking | none: no domain and no TCP proxy |
| Volume | Railway's own, at the image's data directory |

The database is reachable only on Railway's private network. Its certificate is signed by a root the image generates on its own volume, which no other service reads, so both clients use `sslmode=require`: the connection is encrypted, and the certificate is not verified. The trust boundary is therefore Railway's private network itself: a host on it that answered Postgres's private name would be given the password. CI's deploy check runs the same `sslmode=require` against a certificate it generates, and cannot test a verifying mode.

### The migrator

The one-shot migrator. It holds the only superuser URL, and runs as a service of its own so that URL never sits in the instance's environment: a pre-deploy command on the instance would see the instance's variables (deployments/pre-deploy-command).

| Setting | Value |
| --- | --- |
| Name | `migrate` |
| Source | this repository, `bird66-coach/bird66-template` on `main`, root directory `/`, built from `Dockerfile` |
| Start command | `/migrate` |
| Restart policy | On Failure (Railway's default) |
| Public networking | none |
| Volume | none |

Its variables:

| Variable | Value | Description shown to the deployer |
| --- | --- | --- |
| `DATABASE_URL` | `${{Postgres.DATABASE_URL}}?sslmode=require` | The database superuser's URL. Only the migrator holds it. |
| `INSTANCE_SECRET` | `${{secret(64, "abcdef0123456789")}}` | The instance secret: every database role's password and the key that seals stored keys derive from it. Generated once at deploy. Never change this value first: see "Rotating the secret". |

The migrator does not retry its first connection. On a cold first deploy Postgres may still be starting when the migrator runs; On Failure restarts a failed run, up to Railway's limit of ten restarts (deployments/restart-policy), and the migrator exits 0 once it has migrated, which On Failure does not restart. If the limit is reached, the migrator stops and the instance stays not ready with the reason `schema_behind`: redeploy the `migrate` service once Postgres is up. Every failed run can be repeated: the migrator takes its lock and applies the chain in order.

### The instance

| Setting | Value |
| --- | --- |
| Name | `instance` |
| Source | this repository, `bird66-coach/bird66-template` on `main`, root directory `/`, built from `Dockerfile` |
| Start command | none: the image's own, `/instance` |
| Health check path | `/readyz` |
| Public networking | HTTP, on Railway's generated domain |
| Volume | one, mounted at `/data` |

Its variables:

| Variable | Value | Description shown to the deployer |
| --- | --- | --- |
| `INSTANCE_DATABASE_URL` | `postgresql://${{Postgres.RAILWAY_PRIVATE_DOMAIN}}:5432/${{Postgres.PGDATABASE}}?sslmode=require` | The database, with no user or password: the instance logs in as each database role itself. |
| `INSTANCE_SECRET` | `${{migrate.INSTANCE_SECRET}}` | The instance secret, the migrator's until the first rotation. |
| `PORT` | `8080` | The port Railway routes to and checks. The image listens on 8080; change both or neither. |
| `INSTANCE_CONSOLE_ORIGIN` | `https://${{RAILWAY_PUBLIC_DOMAIN}}` | The console's origin: this service's generated domain until your own domain is set. |
| `INSTANCE_VENDOR_API_KEY` | prompted | Your model vendor's API key. |
| `INSTANCE_OPERATOR_EMAIL` | prompted | The address the console sends your sign-in code to. |
| `INSTANCE_MAIL_HOST` | prompted | Your mail relay's host name. The relay is used over TLS only. |
| `INSTANCE_MAIL_USERNAME` | prompted | Your mail relay's user name. |
| `INSTANCE_MAIL_PASSWORD` | prompted | Your mail relay's password. |
| `INSTANCE_MAIL_FROM` | prompted | The address the console's mail is sent from. |

`INSTANCE_MAIL_PORT` and `INSTANCE_MAIL_TLS` are not set: they keep their defaults, `587` and `starttls`. Set them on the instance if your relay uses implicit TLS on another port. Every other variable the instance reads keeps its default; the README's "Configuration" lists them.

## What a deploy does

1. Railway creates the three services in your Railway project, building the migrator and the instance from this repository. On a template deploy, a service that references another waits for it (deployments/deployment-actions), so Postgres comes first.
2. The migrator applies the schema, sets up the database roles, logs `migrated` and exits 0.
3. The instance starts and answers its health check once it holds its lock, the schema is the version it expects, and the pack it carries has verified. Until the migrator has recorded the schema version, the instance stays not ready with the reason `schema_behind`; Railway's health check waits up to 300 seconds by default (deployments/healthchecks).
4. The generated domain serves the console's sign-in. Signing in sends a code to `INSTANCE_OPERATOR_EMAIL` through your relay.

On a later push the services deploy independently (deployments/deployment-actions). Readiness, not Railway, orders them: an instance whose schema is behind stays not ready until the migrator has run. Because the instance has a volume, Railway stops the old deployment before it starts the new one (volumes/reference), so every redeploy has a short gap, and a deploy that carries a migration is down for the migration's length. A migration that fails leaves the instance not ready until a fixed migrator runs.

**The listen address.** The image sets `INSTANCE_ADDR=:8080`, every address on port 8080, and the template sets `PORT=8080`, which Railway routes to and checks. The instance does not read `PORT`. If you change one, change the other.

**The volume.** The instance has one replica, which the volume enforces: Railway does not run replicas of a service with a volume, nor two deployments mounted to it at once (volumes/reference). Nothing writes to the volume yet.

**The console's origin.** On a fresh deploy the console is served on the instance's generated domain, `<name>.up.railway.app`, which is a site of its own for cookies and passkeys because `up.railway.app` is on the Public Suffix List. When you set your own domain, set `INSTANCE_CONSOLE_ORIGIN` to `https://console.<your domain>`. A passkey belongs to the exact host it was made on, so the one you registered on the generated domain does not work there: sign in on the new host with an emailed code and register a new passkey.

## Your first steps after the deploy

The services deploy from this template's repository, not from a copy of yours: Railway no longer copies a template's repository on deploy (templates/deploy). A service that is not ejected never deploys a new commit on its own, since autodeploy needs a project member with contributor access to the repository (deployments/github-autodeploys). These three steps give you your own repository and keep any commit CI has not passed from deploying.

1. **Eject both services to your own GitHub.** In each of `migrate` and `instance`, open the service's settings, find **Upstream Repo** under Source, click **Eject**, choose your GitHub organisation, and click **Eject service** (templates/deploy).
2. **Switch on Wait for CI on both.** In each service's settings, switch on **Wait for CI**. A deployment then waits until every GitHub Actions workflow on its commit has finished, and is skipped if one failed (deployments/github-autodeploys). This repository's one workflow, `.github/workflows/ci.yml`, runs on every push.
3. **Protect your default branch with a ruleset.** In your repository's settings, add a branch ruleset for the default branch that requires a pull request, requires the `build gate` status check, requires branches to be up to date before merging, and has no bypass actor. Do not switch on a merge queue.

With all three, every commit on the default branch has a tree CI passed on its pull request. A push whose commit message carries a skip directive, such as `[skip ci]`, makes no workflow run, and Wait for CI treats a skipped run as passing; the ruleset is what makes such a commit's tree one CI already ran. Wait for CI blocks a deployment whose only workflow was cancelled (deployments/github-autodeploys); the workflow never cancels a run on the default branch, so at worst a deploy waits.

Nothing in CI can read your repository's settings without a token, so these steps rest on you.

## Rotating the secret

The README's "Configuration" gives the rotation's order: the instance first, then the migrator. On Railway, the template sets the instance's `INSTANCE_SECRET` as a reference to the migrator's. Step 1 of the rotation replaces that reference with a value of the instance's own: set the instance's `INSTANCE_SECRET_PREVIOUS` to the migrator's current value and its `INSTANCE_SECRET` to a new one. From then on each service holds its own. Never change the migrator's secret first.

## What Railway tells the template's author

The template is published from the supplier's Railway workspace, `bird66`. The marketplace card names the publishing account by its display name, which is `bird66` too; the workspace's name shows in Railway's own pages. Railway shows a published template's author these, and nothing else (templates/metrics):

| Railway shows the author | Per deploy? | Within what the supplier may hold (PRD §7.1)? |
| --- | --- | --- |
| Deployments: the total number of times the template has been deployed | no, a total | yes: a count, no identity |
| Earnings: the template-author share of usage Railway pays (templates/kickbacks) | no, a total | yes: the supplier's own income |
| Support health: the share of questions in the template's queue the author answered | no | yes: the supplier's own support record |
| Questions a deployer chooses to post to the template's queue (templates/deploy) | yes, what the deployer writes | only what the deployer chooses to send; the supplier asks for no member's data |

Railway shows the author no project, no variable, no log, no member and no content of a deployed instance. The share Railway pays for a published template is the supplier's only income from it; Railway's page gives its rate.

The instance itself sends the supplier nothing: no licence token, no seat report and no conformance upload exists, and CI's deploy check runs the instance on a network with no route out and fails on any name it looks up.

## Template updates

No template update reaches your deployed project without your own action. Railway tells a deployer when a template's repository has changed, and the deployer chooses whether to apply it: updates are opt-in (templates/updates). A service that is not ejected does not autodeploy (deployments/github-autodeploys); after you eject, your services deploy your repository's commits, which only you push or merge.

## As seen on a test deploy

The template above was built in Railway's template composer and deployed once into a new project on 7 October 2026, with placeholder values for the six prompted variables. Railway showed:

- **The prompts.** The deploy asked for exactly the six prompted variables. The instance's other four, the migrator's two and Postgres's own arrived set.
- **The image digest.** The Postgres service's image field takes a digest: the image above, pinned by `@sha256:`, deployed as given.
- **The console's origin on the first deploy.** `RAILWAY_PUBLIC_DOMAIN` is set on the first deploy. The instance's generated domain served the console's sign-in page with `frame-ancestors 'none'`, `/readyz` answered `{"status":"ready"}`, and the console's state read no operator enrolled. No step beyond the prompts was needed.
- **The start command.** It replaces the image's command whole: the migrator ran `/migrate`, logged `migrated version=0004_log_lock_bound_and_verifier.sql` on its first attempt, and ended `Completed`.
- **The order.** The instance stayed `Queued` while the migrator deployed, and came online after the migrator's `Completed`. The template deploy orders them; a later push does not, and readiness covers that.
- **Postgres stays private.** Postgres showed as an unexposed service: no domain and no TCP proxy.
- **A redeploy keeps the data.** Postgres was redeployed. The instance stayed ready throughout and after, so the recorded schema version survived on Postgres's volume.

**Building the template.**
- **Railway needs access to a private repository.** It needs its GitHub app installed with access to the repository; without it, the composer refuses to save the template.
- **A repository URL names its branch after `/tree/`.** The composer reads the branch only up to its first `/`. A service's settings also hold a branch field.
- **The composer's service settings** include the restart policy and a pre-deploy command, which the template does not use.
- **A trial workspace may refuse the deploy** ("resource provision limit exceeded") when it already holds other projects.
