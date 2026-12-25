# Setup guide: deploying on Railway

This guide walks an operator the supplier has accepted from the template repository to a running instance, in this order: your own private repository, generated from the template; a Railway project you build from that repository by hand, with Postgres 18, the one-shot migrator and the instance; Wait for CI; the protection of your default branch; and the watch paths, which keep a commit that changes only `content/` from rebuilding anything. It then says what a deploy does, how the secret is rotated, what the supplier receives, and how updates reach you.

This repository carries no file that describes the project to Railway. Railway's `railway.json` and `railway.toml` are deprecated: its pages say that new services cannot opt into them, and that existing files stop being read on 1 January 2027 (config-as-code; infrastructure-as-code). Their replacement, a file under `.railway/`, is applied from Railway's command line, which this guide does not use. So this guide is the project's record. Tests in `server/cmd/deploysmoke` hold it: one holds the two variable tables below to the instance's and the migrator's own configuration tables, one holds the walk to its order, and one reads every Railway link.

Railway's documentation is cited by page under https://docs.railway.com/, and GitHub's by the page's title under https://docs.github.com/, each as read on 24 December 2026. Both change their screens. Each step therefore says what the setting is, and then where the documentation put it on that day.

## What you need

- **A GitHub account on a paid plan:** GitHub Pro for a personal account, or GitHub Team for an organisation. On a private repository, rulesets and protected branches exist only on a paid plan (GitHub: "About rulesets"; "About protected branches"). Without one you cannot do "Protect your default branch" below, and then nothing documented keeps a commit that CI never ran from deploying.
- **A Railway account on the Pro plan or above.** The console mails your sign-in code over SMTP, and Railway's page says: "SMTP is only available on the Pro plan and above", and that it is disabled on the Free, Trial and Hobby plans (networking/outbound-networking). As documented, then, a project on one of those plans builds and serves the sign-in page, but the code never leaves, and nobody can sign in. This has not been tried: the deploy of 7 October 2026 sent no mail. After a change of plan, Railway says to redeploy the service that sends mail.
  - The lower plans fall short in a second way. This project has two volumes, the database's and the instance's, and Railway's Free plan allows one volume in a project and puts idle services to sleep. The 30-day trial a new account starts with allows three and does not sleep, and then becomes the Free plan; Hobby allows ten (volumes/reference; pricing/free-plan).
- **Your model vendor's API key.**
- **A mail relay:** its host name, a user name and password, and an address to send from. The console mails your sign-in code through it, over TLS only.
- **`openssl`,** or any other source of 32 random bytes written in hex, to make the instance secret once.
- **Money for CI.** GitHub Actions on a private repository is charged against a monthly allowance: $0.006 a minute on a two-core Linux runner and $0.062 a minute on macOS, each job rounded up to a whole minute. GitHub Pro and GitHub Team include $18 a month, and with no payment method on file use is blocked once that is spent (GitHub: "GitHub Actions billing"; "Actions runner pricing"). One run of this repository's workflow, priced at those rates, came to between $0.29 and $0.43 on the five runs measured on 7 October and 24 December 2026. A push to a branch with an open pull request starts two runs.

## Your own private repository

You deploy from a repository of your own, generated from the template the supplier has invited your GitHub account to read. It starts with a single commit and shares no history with the template (GitHub: "Creating a repository from a template").

1. On the template repository's page, above the file list, choose **Use this template**, then **Create a new repository**.
2. Choose the **Owner**: the account or organisation that is on the paid plan above.
3. Name the repository.
4. Choose **Private**.
5. Leave **Include all branches** unselected: you need the default branch only.
6. Choose **Create repository from template**.

GitHub's command line does the same: `gh repo create <name> --template <the template> --private`, with the name written `<owner>/<name>` when the owner is an organisation. Give `--private` every time, and read the new repository's visibility back before anything else.

**Read the first CI run before you deploy anything.** Creating a repository from a template starts the workflow as a push does (GitHub: "Events that trigger workflows"). Open the repository's Actions tab, wait for the run of `.github/workflows/ci.yml`, and see that every job ends green, the build gate's last. The workflow needs no secret and no variable: add none. If no run appears, see that Actions is allowed for the repository (GitHub: "Managing GitHub Actions settings for a repository") and that your allowance is not spent, then push an empty commit to start one. Do not go on while that run is red or missing.

## The Railway project

The project has three services: Postgres, the migrator and the instance. The migrator and the instance are built from your repository's `Dockerfile`, one image holding both binaries. Nothing under `server/` depends on Railway: the same image runs with plain Docker against the official Postgres image, which CI's deploy check does on every push.

Railway had two dashboards on the day its pages were read: the classic one, which an account has unless it has opted into the other, and a new one in beta (platform/express-release). The steps below follow Railway's pages for the classic dashboard. Those pages name the button that adds a service `New`, `+ New`, `Create` and `Add`; whichever yours shows, it is on the project canvas.

### Railway's access to your repository

Railway reaches a private repository through its GitHub app, and a service deploys a push on its own only when a member of the Railway project has a connected GitHub account with contributor access to the repository (services; deployments/github-autodeploys).

1. Link your Railway account to the GitHub account that owns your repository, or that can write to it. Railway asks for this when you first choose a GitHub repository (quick-start), which in this walk is the last step of the order below. Its pages name a place to do it beforehand only where they speak of a private repository in a template: the `GitHub` panel under `Account Integrations` in your account's General Settings, with its `Edit Scope` option (templates/create).
2. Install Railway's GitHub app on the account that owns the repository, at https://github.com/apps/railway-app/installations/new, which Railway's "services" page links to. Give it access to that one repository and no other.

### The order

The order matters. A service created straight from a repository can build at once: Railway's quick start says of that route that "**Deploy Now** will immediately start to build and deploy your selected repo" (quick-start). An instance built with `INSTANCE_CONSOLE_ORIGIN` set as the table below gives it, and no domain, does not start: it refuses a console origin with no host, and `INSTANCE_CONSOLE_ORIGIN` below reads the generated domain, which exists only once you ask for it. Railway's own walk for a repository of several services says: "Start from empty services rather than deploying the repo directly, so you can set each service's root directory and variables before its first deploy" (deployments/monorepo).

1. **Create an empty project.** In the dashboard, **New Project**, then **Empty project** (quick-start; deployments/monorepo).
2. **Add Postgres and settle its version,** as "Postgres" below says, before anything else exists.
3. **Add two empty services** with the **Empty Service** option, and rename them `migrate` and `instance`, as Railway's walk renames its own two (deployments/monorepo). Creating and renaming a service is a staged change: Railway collects such changes, shows their number in a banner on the canvas, and applies them when you choose **Deploy** there; **Details** shows them first (deployments/staged-changes). Apply these now. Railway's walk applies at the same point, before any source is connected (deployments/monorepo).
4. **Set each service's settings and variables,** as its section below gives them, all but the source. They are staged changes too. Leave them staged.
5. **Add the instance's volume,** mounted at `/data` (volumes).
6. **Generate the instance's public domain** (networking/domains/working-with-domains). Networking changes are not staged: the domain exists at once (deployments/staged-changes). If Railway asks which port the domain serves, give `8080`. If Railway will not generate a domain for a service that has never deployed, take `INSTANCE_CONSOLE_ORIGIN` off the instance again for now: step 4 staged it, so remove the variable, which is a staged change like adding it (variables), or discard that one change under **Details** (deployments/staged-changes). Then go on to step 7: with that variable unset the instance starts with no console and still becomes ready. When it is active, generate the domain, add `INSTANCE_CONSOLE_ORIGIN` as the table gives it, and apply that staged change with **Deploy**. Railway's own walk does the same: it generates its domains after the services have deployed, then adds the variables that refer to them and applies (deployments/monorepo).
7. **Only then connect your repository to both services and apply,** as "Connect the repository and deploy" below says.

Where Railway's pages put each setting:

| Setting | Where, on 24 December 2026 | Page |
| --- | --- | --- |
| A service's settings | click the service's tile on the canvas, then the Settings tab | services |
| Name | by renaming the service once it is created; 32 characters at most. Railway's pages do not say where on the screen a service is renamed. | deployments/monorepo; services |
| Source and branch | Settings, under Source (also called Service Source): **Connect Repo**. The branch that triggers a deploy is chosen in the same settings. | services; deployments/github-autodeploys |
| Root directory | Settings. It defaults to `/`, which is what both services need. | builds/build-configuration |
| Builder | nothing to set: Railway builds with a file named `Dockerfile` at the root of the source when it finds one, and the build log then reads "Using detected Dockerfile!" | builds/dockerfiles |
| Start command | Settings, Deploy: **Custom Start Command** | platform/the-basics; platform/advanced-concepts |
| Health check | Settings, Deploy: a health check of the HTTP type, with its path | deployments/healthchecks; platform/advanced-concepts |
| Restart policy | Settings: a dropdown | deployments/restart-policy |
| Public domain | Settings, Networking, Public Networking: **Generate Domain** | networking/domains/working-with-domains |
| Volume | the command palette, or a right-click on the canvas; Railway then asks which service the volume belongs to and where it is mounted | volumes |
| Variables | the service's Variables tab: **New Variable**, or the **RAW Editor** | variables |
| Redeploy | the service's Deployments tab: the three dots at the end of a deployment. It repeats that deployment's code and configuration. | deployments/deployment-actions |

In the variable tables below, a value that opens "yours:" is one you enter yourself, and the words after it say what to enter. Every other value is typed exactly as shown. One written `${{...}}` is a reference to another variable, which Railway resolves on any service (variables); the dashboard offers to complete it as you type.

### Postgres

Railway's own PostgreSQL database service, added from the project canvas (databases/postgresql). It brings its own variables (`PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE`, `DATABASE_URL`), its generated password and its volume. Railway's pages do not say that a database waits for **Deploy**: expect it to start as soon as it is added.

| Setting | Value |
| --- | --- |
| Name | `Postgres`: the other two services refer to it by this name |
| Image | PostgreSQL 18: the image "Settle the version first" below leaves the database on |
| Public networking | none: no domain, no TCP proxy and no public access |
| Volume | Railway's own, as it comes |

**Settle the version first.** This project runs PostgreSQL 18, the only version CI tests the instance on. Railway's pages do not say which version a new database starts on, and the `latest` tag of Railway's image was PostgreSQL 16 on the day read (the image's package page and README on GitHub; databases/postgresql links to the image). So open the database's settings and read its image before you create anything else. Railway's pages put a service's source, a repository or an image, in its settings under Source (platform/the-basics; services).

What you want at the end is a database on PostgreSQL 18, on this image or on a newer 18:

`ghcr.io/railwayapp-templates/postgres-ssl:18.6@sha256:359787d899063c1e3bdae85e8999230d251ffbb937e8256195cd81f482cdfc95`

It is the image the deploy of 7 October 2026 ran ("As seen on a test deploy").

- **If the database is on a newer 18 than that image, leave its image as it is:** do not step a database back. A tag that names only the major version, `18`, is the newest 18 (the image's README), so it is this case. On the day read Railway's newest 18 tag was `18.7`, so a new database that starts on 18 is likely to be here, and the image above is then the record of what was last seen working and not something you set.
- **If it is on 18.6 or an older 18,** set the image to the one above. For a database on the tag `18.6` that is the same PostgreSQL version in an older build of the image (the third note below).
- **If it is on an earlier version,** do not edit the tag to reach 18. Railway's page says that changing the tag across a major version "does **not** run `pg_upgrade`", and that the database "will very likely refuse to start, or start against data it can't safely read" (databases/postgresql-major-upgrade). Use the route that page gives: in the database service, **Database**, then **Config**, then **Major Version Upgrade**, and choose PostgreSQL 18 as the target. It takes versions 14 to 17 to a newer one, and needs the image on a tag that names its major version: "The `:latest` tag isn't supported". The page does not say how a database on `latest` gets there. Set its tag to the major version it already runs, which crosses no major version: on the day read `latest` was PostgreSQL 16, so `16`. Apply, see the database running again and no warning in its image settings (Railway's page says they warn when a tag's major version does not match the data), and then upgrade. This is unseen, and it is a change to the database's image, so the first note below applies. When the upgrade has ended on 18, leave the image where the upgrade put it.

A change to the database's image is a staged change like any other (services): apply it with **Deploy**, and see the database running again, before you go on.

If you change the database's image, three things to know. The first holds for any change to it; the other two are about the image above:

- Changing a database's image, start command or variables "makes the database yours to manage" (databases/postgresql). Railway's support still helps with the platform (databases).
- Point-in-time recovery does not support a pin to a minor version: "Keep the image on a major tag" (volumes/point-in-time-recovery). It is off unless you switch it on. If you want it, use the tag `18` in place of the image above.
- The pin is an older build. On the day read the tag `18.6` had been rebuilt since the pin was taken and no longer pointed at this digest. The pinned digest itself still answered that day when the registry was asked for it by digest (`docker manifest inspect`). If Railway cannot pull it when you apply, use the tag `18` instead.

Leave the database's volume as Railway made it. Moving, detaching or swapping it is on Railway's list of changes that take a database out of its support (databases), and the image's start script refuses to run with the volume mounted anywhere else.

The database is reachable only on Railway's private network. Railway's page says a database is private by default, and that adding **Public Access** in its networking settings creates a TCP proxy and a `DATABASE_PUBLIC_URL` variable (databases/postgresql): do not add it, and if yours shows either, remove the public access before you go on. The database's certificate is signed by a root the image generates on its own volume, which no other service reads, so both clients use `sslmode=require`: the connection is encrypted, and the certificate is not verified. The trust boundary is therefore Railway's private network itself: a host on it that answered Postgres's private name would be given the password. CI's deploy check runs the same `sslmode=require` against a certificate it generates, and cannot test a verifying mode.

### The migrator

The one-shot migrator. It holds the only superuser URL, and runs as a service of its own so that URL never sits in the instance's environment: a pre-deploy command on the instance would see the instance's variables (deployments/pre-deploy-command).

| Setting | Value |
| --- | --- |
| Name | `migrate`: the instance refers to it by this name |
| Source | your repository, on its default branch, root directory `/`, built from `Dockerfile` |
| Start command | `/migrate` |
| Restart policy | On Failure (Railway's default) |
| Public networking | none |
| Volume | none |

Its variables:

| Variable | Value | What it is |
| --- | --- | --- |
| `DATABASE_URL` | `${{Postgres.DATABASE_URL}}?sslmode=require` | The database superuser's URL, by reference to the Postgres service. Only the migrator holds it. |
| `INSTANCE_SECRET` | yours: the output of `openssl rand -hex 32` | The instance secret: every database role's password and the key that seals stored keys derive from it. Make it once and enter it here. Never change this value first: see "Rotating the secret". |

Railway runs a start command without a shell (deployments/start-command), so it is the one word `/migrate`. On the deploy of 7 October 2026 it replaced the image's own command whole ("As seen on a test deploy").

The migrator does not retry its first connection. If Postgres is not yet answering when it runs, On Failure restarts the failed run, up to ten times, which is Railway's default for On Failure (deployments/restart-policy), and the migrator exits 0 once it has migrated, which On Failure does not restart. If the restarts run out, the migrator stops and the instance is not ready. The instance's log gives the reason: `database_unreachable` while Postgres does not answer, `login_refused` while the database roles cannot log in, which is so until the migrator has finished once (it makes the roles first and gives them their passwords last), and `schema_behind` when the roles can log in and the schema is older than the instance expects. On a first deploy `login_refused` does not mean the secret is wrong. Redeploy the `migrate` service once Postgres is up. An instance that has not become ready within its health check's timeout, 300 seconds by default, has its deployment marked failed (deployments/healthchecks): redeploy the instance too, once the migrator's log ends `migrated`. Every failed run can be repeated: the migrator takes its lock and applies the chain in order.

### The instance

| Setting | Value |
| --- | --- |
| Name | `instance` |
| Source | your repository, on its default branch, root directory `/`, built from `Dockerfile` |
| Start command | none: the image's own, `/instance` |
| Health check | HTTP, on the path `/readyz` |
| Restart policy | On Failure (Railway's default) |
| Public networking | HTTP, on Railway's generated domain, to port 8080 |
| Volume | one, mounted at `/data` |

Its variables:

| Variable | Value | What it is |
| --- | --- | --- |
| `INSTANCE_DATABASE_URL` | `postgresql://${{Postgres.RAILWAY_PRIVATE_DOMAIN}}:5432/${{Postgres.PGDATABASE}}?sslmode=require` | The database, with no user or password: the instance logs in as each database role itself. |
| `INSTANCE_SECRET` | `${{migrate.INSTANCE_SECRET}}` | The instance secret, by reference to the migrator's until the first rotation. |
| `PORT` | `8080` | The port Railway's health check asks on. The image listens on 8080 and the domain serves it; change all three or none. |
| `INSTANCE_CONSOLE_ORIGIN` | `https://${{RAILWAY_PUBLIC_DOMAIN}}` | The console's origin: this service's generated domain until your own domain is set. |
| `INSTANCE_VENDOR_API_KEY` | yours: your model vendor's API key | The key the instance calls your model vendor with. |
| `INSTANCE_OPERATOR_EMAIL` | yours: the address your sign-in code is sent to | The operator's address. The console mails the sign-in code there. |
| `INSTANCE_MAIL_HOST` | yours: your mail relay's host name | The relay the console's mail goes through. It is used over TLS only. |
| `INSTANCE_MAIL_USERNAME` | yours: your mail relay's user name | The name the instance gives the relay. |
| `INSTANCE_MAIL_PASSWORD` | yours: your mail relay's password | The password the instance gives the relay. |
| `INSTANCE_MAIL_FROM` | yours: the address the console's mail is sent from | The sender the relay accepts from you. |
| `INSTANCE_APP_ORIGIN` | yours, once the app has a domain: its origin, such as `https://app.<your domain>` | The member app's origin. Leave it off until then ("The app's origin", below): the instance starts without it and serves no member app. |
| `INSTANCE_CLIENT_IP_HEADER` | `X-Real-IP` | The header in which Railway gives a visitor's address. The limits on sign-in count by it. |

The instance does not start while a variable whose name begins `INSTANCE_` is set and is not one it reads: its log names the variable, and you remove it or correct its spelling. This also happens when you go back to an older version after setting a variable that only the newer one reads.

`INSTANCE_MAIL_PORT` and `INSTANCE_MAIL_TLS` are not set: they keep their defaults, `587` and `starttls`. Set them on the instance if your relay uses implicit TLS on another port. The three `INSTANCE_GITHUB_` variables come later, in "Connect GitHub". `INSTANCE_FEDERATION_CLIENT_SECRET` comes later too, in "Sign-in with your own identity provider", and `INSTANCE_CONSENT_RETENTION_DAYS` in "What members agree to": until you set it, nobody new can sign up. Every other variable the instance reads keeps its default; the README's "Configuration" lists them.

### Connect the repository and deploy

When both services hold every setting and variable above, the instance has its volume, and its domain exists, or step 6 of the order has sent you on without it and without `INSTANCE_CONSOLE_ORIGIN`:

1. In each of `migrate` and `instance`, open the settings, find the source, choose **Connect Repo** and choose your repository (services). See that the branch is your default branch.
2. Read the staged changes under **Details**, then choose **Deploy** (deployments/staged-changes).
3. Watch the two builds. Each build log should say that Railway is using the detected `Dockerfile`.
4. See that the migrator's log ends `migrated` and its deployment ends as completed, and that the instance becomes active.
5. Open the domain's settings and see that it serves port 8080. Railway's walk generates a domain after the service has deployed, when it detects the port by itself (deployments/monorepo); if your domain came first, look, and set the port if it differs. If step 6 of the order sent you on without a domain, begin this step by generating it; then add `INSTANCE_CONSOLE_ORIGIN`, apply, and wait until the instance is active again before you go on.
6. Open the instance's domain. It serves the console's sign-in, and `/readyz` on it answers `{"status":"ready"}`.
7. See that Postgres still has no domain and no TCP proxy.

From then on a push to your default branch deploys both services, until "Watch paths" below leaves out a push that changes only `content/`. Do the next two sections before you push to your default branch or merge anything into it.

## Wait for CI

In each of `migrate` and `instance`, open the service's settings and switch on **Wait for CI** (deployments/github-autodeploys). Railway shows the switch when the connected repository has a workflow that runs on `push`, which `.github/workflows/ci.yml` does, and its page asks first that you have accepted the updated permissions of Railway's GitHub app, which it links to at https://github.com/settings/installations. Railway collects changes to a service as staged changes (services), and its pages do not say whether this switch is one: if the banner on the canvas shows a change waiting, apply it with **Deploy**, or the switch is not in force. Applying redeploys the services a change touches: the migrator runs again and exits, and the instance has its short gap. Railway's page also lets you hold the Alt key while choosing **Deploy**, to commit changes without a redeploy (deployments/staged-changes); its pages do not say whether a switch committed that way is in force before the next deployment, so do not use it for this.

With it on, a new deployment waits, in a state Railway calls `WAITING`, until every GitHub Actions check suite on its commit has finished. Railway reads each workflow run's conclusion and ignores checks from other GitHub apps:

- a workflow that fails skips the deployment;
- a workflow that is skipped, or reports neutral, never blocks it;
- a workflow that is cancelled blocks it only if no other workflow on the same commit succeeded;
- if the workflows have not all finished after two hours, the deployment is skipped.

This repository has one workflow, and it never cancels a run on the default branch, so the cancelled case does not arise there.

Wait for CI does not settle one case: a commit whose message carries one of GitHub's skip directives. GitHub starts no run for such a commit and leaves its checks pending (GitHub: "Skipping workflow runs"), and Railway's page does not say whether its deployment then goes ahead at once or waits and is dropped after two hours. The ruleset in the next section is what closes that case.

## Protect your default branch

This is a requirement, and it needs the paid plan "What you need" names. In your repository's settings, under "Code, planning, and automation" in the sidebar, open **Rulesets**, choose **New ruleset**, then **New branch ruleset** (GitHub: "Creating rulesets for a repository"). Give it:

| Setting | Value |
| --- | --- |
| Ruleset name | any name of your own |
| Enforcement status | Active |
| Bypass list | empty until you connect GitHub; then the App you made, and nothing else |
| Target branches | the default branch |
| Require a pull request before merging | on |
| Require status checks to pass before merging | on, with the check `build gate` added |
| Require branches to be up to date before merging | on |

Add the check by typing its name, `build gate`, exactly, and then choosing the plus sign beside it: GitHub's page says the check is not a requirement until you do (GitHub: "Creating rulesets for a repository"). See `build gate` in the list of required checks before you go on. It is the name the workflow gives the verdict of a pull request's run; a push's run reports as `build gate (push)`, so GitHub may not offer the name in a list before your repository has had its first pull request. GitHub also says that a required status check "must have completed successfully in the chosen repository during the past seven days" (GitHub: "Troubleshooting required status checks"), and on a new repository `build gate` has never reported. If GitHub will not take the name, leave the form, push a branch with any small change, open a pull request from it and let its run end green; do not merge it yet. Then make the ruleset with the check added, and merge the pull request under it.

The pull-request rule has settings of its own. Set its number of required approvals to zero, or see that it already is, unless a second person reviews your pull requests: above zero, every pull request needs that many approving reviews from reviewers with write access (GitHub: "Available rules for rulesets"). GitHub's pages as read do not say that your own approval of your own pull request counts, so do not count on it; and the bypass list holds no person. Leave the rules GitHub selects by default as they are, and do not switch on a merge queue. Then choose **Create**: an active ruleset takes effect at once.

After **Create**, see the ruleset in the list with the status Active: GitHub's form starts on Disabled. On your first merge afterwards, see that the pull request named `build gate` as required, and that each service's new deployment waits in `WAITING` until the run ends: one that deploys at once means Wait for CI is not in force.

With your own repository, Wait for CI and this ruleset, every commit that becomes the tip of the default branch from now on, which is what Railway deploys from, has a tree CI passed on its pull request. A commit that carries a skip directive gets no run of its own, and the ruleset is what makes its tree one CI already ran: it arrived by a pull request whose `build gate` check passed on a branch that was up to date.

Once the App is on the bypass list ("Connect GitHub", below), that has one exception, and it is worth knowing what it costs. A publish is a commit the App pushes straight to the default branch, so the App may push past the pull-request rule, and GitHub's bypass does not stop at `content/`: it covers every path. Two things stand behind it. CI's content-only guard fails any push by an app that changes a file outside `content/`, and Wait for CI keeps a commit whose run failed from deploying. The checks then run on the commit after it is on the branch, not before.

No job in CI reads your repository's rulesets or your Railway services' settings, so these two sections rest on you.

## Watch paths

The instance is built knowing which code it is. Its build identity is a SHA-256 over every tracked file outside `content/`, and CI ends the description of the `conformance` status with the same value, on the commit each push leaves at the tip of your default branch. `content/` is the directory for what your instance will publish. It is outside the identity, so a commit that changes nothing else needs no new build. The console publishes to it once you have connected GitHub, below. Set this now, so that it is in place by then.

Railway's page says: "Watch paths are gitignore-style patterns that can be used to trigger a new deployment based on what file paths have changed" (builds/build-configuration). In each of `migrate` and `instance`, open the service's settings, find the watch paths, and give these three patterns, one per line:

```text
**
!/content/
!/content/**
```

The page shows the field alone and does not say which part of the settings holds it. If the banner on the canvas then shows a change waiting, apply it with **Deploy**.

- **Give both services the same three lines.** They are built from one image and must stay on one commit's code.
- **Keep all three.** The first takes in every file, and Railway's page says a negation works only after a rule that includes files (builds/build-configuration). The second leaves out the directory and the third what is in it. Railway names gitignore as the form, and git itself, given the first and the third alone, still matches a file under `content/`.
- **Never narrow the first line to the code.** The identity covers every tracked file outside `content/`, a document included. A commit to one changes the identity, and an instance that was not rebuilt from that commit is no longer the code CI named.

A commit whose every file the last two lines leave out makes no deployment: Railway lists it under **Show Skipped**. The same page says: "If watch paths are configured, empty commits do not trigger a redeploy" (deployments/github-autodeploys). To deploy again without a change, redeploy the service.

**The branch `conformance-reports`.** After its checks on each push to your default branch, passed or failed, CI commits a small report to this branch, at `<commit>/report.json`: the commit, its build identity, and every required check with its result. A push the content-only guard refused reaches no verdict and gets no report. The first run makes the branch. It holds reports and nothing else.

- Connect no service to it. Each service deploys from your default branch alone.
- Do not delete it. It is the record of what CI checked.
- Put no ruleset on it, and no ruleset that restricts creating branches on the repository. CI writes the branch with the run's own token, and where that push is refused every `conformance` status reads `failure`. This is why the ruleset above targets the default branch alone.
- CI does not run on it: a push made with a run's own token starts no new run (GitHub: "GITHUB_TOKEN").

None of this has been seen on Railway yet. Look for these in particular:

- that a commit which changes only `content/` deploys neither service, which is to say that Railway reads the three lines as git does;
- whether a push of several commits is judged by its last commit or by all of them, and whether the watch paths are read before or after Wait for CI;
- where the field sits, and whether a change to it is a staged change;
- that the identity Railway builds is CI's: the instance's deploy log has one line whose message is `starting`, and the 64 characters after `build_identity=` on it should be the ones that end the commit's `conformance` status.

No job in CI reads these settings either, so this section rests on you too.

## What a deploy does

1. When you apply the staged changes that connect your repository, Railway builds the migrator and the instance from it. Applying staged changes is one of the batch deploys in which a service that references another waits for it (deployments/deployment-actions): the migrator references Postgres, and the instance references both.
2. The migrator applies the schema, sets up the database roles, logs `migrated` and exits 0.
3. The instance starts and answers its health check once it holds its lock, the schema is the version it expects, and the pack it carries has verified. Until the migrator has finished, the instance stays not ready: with the reason `login_refused` on a first deploy, where the database roles cannot log in yet, and `schema_behind` on a later one that carries a migration. Railway's health check waits up to 300 seconds by default (deployments/healthchecks).
4. The generated domain serves the console's sign-in. Signing in sends a code to `INSTANCE_OPERATOR_EMAIL` through your relay.

On a later push the services deploy independently (deployments/deployment-actions). Readiness, not Railway, orders them: an instance whose schema is behind stays not ready until the migrator has run. Because the instance has a volume, Railway stops the old deployment before it starts the new one (volumes/reference), so every redeploy has a short gap, and a deploy that carries a migration is down for the migration's length. A migration that fails, or one that takes longer than the health check's timeout, leaves the new deployment of the instance not ready, and Railway marks a deployment failed when it has not answered within that timeout: once the migrator's log ends `migrated`, after a fix if the migration failed, redeploy the instance. The timeout is 300 seconds by default, and is a number on the service's settings page or the service variable `RAILWAY_HEALTHCHECK_TIMEOUT_SEC` (deployments/healthchecks). If you expect a migration to run longer than the timeout, raise the timeout before that deploy. Railway goes on asking the health check after a deployment is live, and restarts an instance that stops answering, as the restart policy says (deployments/healthchecks).

A push made by a member of your repository who has no linked Railway account is not deployed by default. Railway holds it as a deployment approval on the service, and you choose **Approve** or reject it (services).

**The listen address.** The image sets `INSTANCE_ADDR=:8080`, every address on port 8080. You set `PORT=8080`, which Railway's health check asks on (deployments/healthchecks), and the domain serves port 8080. The instance does not read `PORT`. If you change one, change all three.

**The volume.** The instance has one replica, which the volume enforces: Railway does not run replicas of a service with a volume, nor two deployments mounted to it at once (volumes/reference). Nothing writes to the volume yet.

**The console's origin.** On a fresh deploy the console is served on the instance's generated domain, `<name>.up.railway.app`, which is a site of its own for cookies and passkeys because `up.railway.app` is on the Public Suffix List (https://publicsuffix.org/list/public_suffix_list.dat, read on 24 December 2026). When you set your own domain, set `INSTANCE_CONSOLE_ORIGIN` to `https://console.<your domain>`. A passkey belongs to the exact host it was made on, so the one you registered on the generated domain does not work there: sign in on the new host with an emailed code and register a new passkey.

**The app's origin.** The member app has an origin of its own, for the app alone, and never the console's host: the instance does not start when the two host names are the same. Add a second domain to the instance's service, serving port 8080 like the first (networking/domains/working-with-domains), then set `INSTANCE_APP_ORIGIN` to it, `https://app.<your domain>`, and apply. Members' codes go out through the mail relay you gave for the console. The app says that sign-in by email is not open until you have recorded the relay's terms under **Vendors and processors** in the console and a published revision that holds them is served. Choose the app's address before members use it: a sign-in belongs to one origin, so moving the app to another signs everybody out.

**Members' passkeys.** After signing in with a code a member can add a passkey, and sign in with it from then on. A member's passkey belongs to the app's exact address, as yours belongs to the console's. If you move the app to another address, no passkey your members have works there: they sign in with a code and add a new one. The old ones still count towards the ten a member can have, and nobody can take one off in the app, so a member who has ten goes on with codes.

## What members agree to

A new member passes four sheets before anything else: that they are talking with an AI whose voice is synthetic, your terms, that the service is for adults only, and that nothing in your suitability statement applies to them. Until everything below is there, nobody new can sign up. The app's origin must be set first.

1. In the console, open **Business**. Choose a profile and write the intended-purpose statement, if you have not yet: members read that statement above your terms.
2. Write the **Member terms**, the **Privacy notice** and the **Suitability statement**. Each field starts with a draft. Replace every part in square brackets and take out the line that begins `DRAFT`: the console refuses a text that still has either. The drafts are not legal advice. Have a lawyer read the terms and the notice, and write the suitability statement from your own risk assessment.
3. With your counsel, decide how long the record of who accepted your terms is kept, and set it on the instance and apply:

   | Variable | Value | What it is |
   |---|---|---|
   | `INSTANCE_CONSENT_RETENTION_DAYS` | yours: a whole number of days, from 1 to 36500 | The consent retention period. Counsel sets this period (G-7), so there is no default and no suggestion here. |

4. Publish, and wait until the revision passes and is served.
5. On the **Overview**, look at **New members**. It says that they can sign up, or names what is still missing of the parts above. They also need a way in: sign-in by email, which waits for your relay's record, or your own identity provider.
6. Sign up in the app once yourself, and read each sheet as a member would.

The period counts from the day of each acceptance. A change to it holds for the acceptances after it and for none before, so a period set too short cannot be repaired for the people who have already accepted.

When you publish new terms, or a new intended-purpose statement, every member is asked to accept them before their next session. A new suitability statement is asked again in the same way. A new privacy notice is not asked about: members can read it on the sign-in screen and beside the terms.

## Sign-in for another platform

A course platform or a community that can sign its people in through an OpenID Connect provider can use this instance as that provider. Its members come to your app, sign in there, say yes, and go back signed in to the platform. The app's origin must be set first.

1. In the platform's sign-in settings, find the return address it gives. It may call it a redirect or callback address. It starts with `https`.
2. In the console, open **Sign-in and hosts**. Under **Platforms that sign members in through this instance**, give the name members will see and the return address, one on each line if there are several, exactly as the platform gives them. Press **save draft and make a secret**.
3. Copy the client secret now. It is shown once, and the instance keeps only its hash. If you lose it, make a new one on the same tab: the old one works until the draft is published and passes.
4. Open **Vendors and processors** and record the terms of each host the platform's return addresses name, in every market you serve. Until complete terms are published, the platform can sign nobody in, and the tab says which host is missing them.
5. Publish, and wait until the revision passes and is served.
6. Give the platform the client identifier, the client secret and the four addresses the tab lists: discovery, authorization, token and user information. Many platforms need only the discovery address and read the others from it.
7. Sign in through the platform once yourself, as a member would.

The platform must send PKCE with the method S256. One that cannot is refused. It receives an identifier for the member that is its own, so that two platforms cannot match their members by it, and the member's email address only when the platform asks for it and the member chooses to share it. The member is asked each time they sign in to a platform.

**The signing keys.** The same tab has the key that signs what platforms receive, and the key that keeps members signed in. **Make a new key** takes effect at once, with no draft. The old key is still accepted for a day for platforms and for thirty days for members, so nobody has to do anything. **Stop accepting the old key now** is for a key that somebody may have seen. For the members' key it signs out everybody who signed in before the new key was made.

## Sign-in with your own identity provider

If you already run an identity provider that speaks OpenID Connect, your members can sign in to the app with it, beside the emailed code.

1. In the console, open **Sign-in and hosts** and copy the return address under **Your own identity provider**.
2. At the provider, register an application of the web kind with that return address. It gives you a client identifier and, usually, a client secret.
3. If it gave you a secret, set `INSTANCE_FEDERATION_CLIENT_SECRET` to it on the instance and apply:

   | Variable | Value | What it is |
   |---|---|---|
   | `INSTANCE_FEDERATION_CLIENT_SECRET` | yours: the client secret your identity provider gives you | What proves the instance to your provider. The console says whether it is set and never shows it. Without it the provider is asked with PKCE alone. |

4. On the same tab, give the issuer, which is the provider's address exactly as its discovery document gives it, and the client identifier, and save the draft.
5. Open **Vendors and processors** and record the terms of the provider's host, in every market you serve.
6. Publish, and wait until the revision passes and is served. The tab then says whether the provider answered, and which other hosts its discovery document has the instance call.
7. Sign in to the app with it once yourself.

An account is matched by the provider's own identifier for the person and never by email address. Somebody who already signs in here with a code cannot move to the provider: when it gives the same address as verified, the app refuses and says to sign in with a code. When it gives no verified address, the instance cannot tell, and that person gets a second account. A new issuer is a new provider: members who came through the old one get a new account. If you remove the provider, a member who has no passkey and only ever came through it cannot come back to that account.

## Connect GitHub

Your content is published by a commit to your own repository, and the console serves it once CI has passed that commit. The instance makes the commit through a GitHub App that you make and own. Until it is connected, the console saves drafts and publishes nothing. Do this after your first deploy, from the console's **Revisions** tab.

| Variable, on the instance | Value | What it is |
| --- | --- | --- |
| `INSTANCE_GITHUB_REPOSITORY` | yours: your repository, as `<owner>/<name>` | Where the instance publishes to. Set it first, alone. |
| `INSTANCE_GITHUB_APP_ID` | yours: the App ID the console shows you | Which App the instance is. |
| `INSTANCE_GITHUB_APP_PRIVATE_KEY` | yours: the whole private key the console shows you once | What proves it. Its first and last lines are part of it. |

1. Set `INSTANCE_GITHUB_REPOSITORY` on the instance and deploy the change.
2. In the console, open **Revisions**. Under "Connect GitHub", say whether the repository belongs to a personal account or an organisation, choose **Prepare the App**, and then **Make the App on GitHub**. GitHub shows its own page with the App's name filled in; change the name if GitHub says it is taken, and confirm (GitHub: "Registering a GitHub App from a manifest"). In an organisation you must be allowed to make Apps for it. The App asks for two repository permissions and no more: to write contents, and to read commit statuses. Finish within the hour: the console waits no longer than that.
3. GitHub sends you back to the console, which shows the App ID and the private key. **The key is shown once.** The instance does not store it, and reloading or leaving the page loses it. Copy it into `INSTANCE_GITHUB_APP_PRIVATE_KEY`, and the App ID into `INSTANCE_GITHUB_APP_ID`. Railway takes a value of many lines, and you may seal the variable, after which Railway no longer shows its value (Railway: "Variables"). Set both before you deploy the change: an instance with one and not the other does not start, and its log names the missing one.
4. Install the App with the link the console shows, on the one repository and no other (GitHub: "Installing your own GitHub App").
5. Open the ruleset you made in "Protect your default branch" and add the App to its bypass list with **Always allow**. If you have another ruleset that covers tags, add the App there too: the instance tags each commit it serves.
6. Deploy the change. In **Revisions**, the line under "Publish" now says why publishing is off, or nothing when it is on. Choose **publish**. The revision reads `checking` until CI has reported on its commit, then `passed`, and what your members see changes at that moment. A publish deploys neither service.

If you lose the key before it is in the variable, open the App's settings on GitHub, generate a new private key there and use that one (GitHub: "Managing private keys for GitHub Apps").

**To replace the key,** generate a second one on the App's settings page, set `INSTANCE_GITHUB_APP_PRIVATE_KEY` to it, deploy, see in **Revisions** that GitHub answers, and then delete the old key on GitHub.

**When a revision waits.** The Revisions tab says what it is waiting for and links to the commit. If nothing has reported after an hour, open the commit's checks on GitHub and run them again. You can publish a newer draft meanwhile. What was served before is still served.

**When a revision fails.** It is never served, and the tab gives the reason. Correct the content, which saves a new draft, and publish that. If the failure was the runner's and not the content's, run the failed checks again on GitHub: the instance looks again by itself.

**When a code change is blocked by failed content.** If a content commit failed and you then merge a code change on top of it, the code change carries the same content and fails too. The console then says that the newest code commit failed. Bring `content/` back to the last revision that passed, in a pull request that also changes a file outside `content/`, and merge that. One line of a file of your own is enough, and it is needed: a commit that changes only `content/` deploys nothing ("Watch paths"), so the code that failed the first time would stay undeployed.

```
git fetch --tags
git rm -r -q content
git checkout revision-<id> -- content
```

`revision-<id>` is the tag of the last revision that was served; the repository's Tags page lists it. If no revision has passed yet, leave the last line out.

GitHub also has push rulesets, which can hold a push to certain paths before it lands, on the plans that have them (GitHub: "About rulesets"). One that held the App to `content/` would stop a wrong push itself, where the guard only fails it afterwards. Nobody has yet tried the two together.

None of this section has been followed on GitHub's or Railway's screens yet. Look for these in particular: whether GitHub's page takes the console's form, whether the name it offers is free, and whether the bypass list offers the App before it is installed.

## Rotating the secret

The README's "Configuration" gives the rotation's order: the instance first, then the migrator. On Railway, the instance's `INSTANCE_SECRET` is a reference to the migrator's, as the table above gives it. Step 1 of the rotation replaces that reference with a value of the instance's own: set the instance's `INSTANCE_SECRET_PREVIOUS` to the migrator's current value and its `INSTANCE_SECRET` to a new one. From then on each service holds its own. Never change the migrator's secret first.

## What the supplier receives

The supplier receives nothing from Railway about you, your project or your deploys. This is Railway's documented behaviour as read on 24 December 2026, and not something the supplier arranges: your project is built in your own Railway account from your own repository, and no page of Railway's documentation gives the owner of a repository, or of the repository yours was generated from, any report of deploys that other accounts make. The supplier is no member of your Railway project and has no access to your repository unless you give it.

The instance itself sends the supplier nothing: no licence token, no seat report and no conformance upload exists, and CI's deploy check runs the instance on a network with no route out and fails on any name it looks up.

## Updates

Nothing that changes in the template reaches your repository or your project unless you bring it in yourself. Your repository shares no history with the template, so GitHub can open no pull request from one to the other (GitHub: "Creating a repository from a template"), and your services deploy only your own repository's commits, which only you push or merge. How the supplier will offer updates is not built yet: it is planned for the scaffold's second milestone, and this guide will say how when it exists.

## As seen on a test deploy

The walk above has not yet been made on a repository generated from the template. Each GitHub and Railway step is placed where their documentation of 24 December 2026 places it, and nobody has yet followed these steps on the screens. This section will be rewritten from the first such walk. Until then these in particular are unseen:

- whether an invited account that can only read the template can generate a repository from it;
- whether the first CI run of a repository generated from the template starts by itself and ends green;
- which version a new Railway database starts on, and whether its image can be set before it first starts;
- whether Railway generates the instance's domain before the instance has deployed, and with which port; and, if it does not, whether the instance comes up without `INSTANCE_CONSOLE_ORIGIN` on Railway and takes it on the next applied change;
- how a database that starts on `latest`, or on a version before 18, is brought to 18 by Railway's upgrade route;
- whether Railway can still pull the pinned image by its digest;
- whether Railway shows the Wait for CI switch for this workflow, whose `push` trigger names every branch where Railway's example names one, and whether the switch is a staged change;
- the ruleset, whole: which settings its pull-request rule shows and where its number of approvals starts, and whether GitHub takes the name of a check that has never reported;
- whether a sign-in code leaves Railway, on any plan;
- whether applying the staged changes holds the instance back until the migrator has finished;
- where a service is renamed, and whether an empty service takes its start command and health check before a source is connected;
- where each setting sits on the screens;
- whether Railway replaces an `X-Real-IP` that a visitor sends, or passes it on. Its page says only that the header identifies "client's remote IP" (networking/public-networking/specs-and-limits, read on 25 December 2026). Were it passed on, a visitor could write a new address for each request, and the limits by address of the network would not hold them; the limits by email address and by code would;
- whether a service takes a second domain, the app's, on your plan.

What has been seen is an earlier deploy of the same three services, with the same image, settings and variables, made once from a Railway template into a new project on 7 October 2026. The six values on the instance that are yours held placeholders, and the migrator's secret, which you now make yourself, was generated by Railway. Of what Railway showed then, this still bears on a project built by hand:

- **The image digest.** The Postgres service's image field takes a digest: the image above, pinned by `@sha256:`, deployed as given.
- **The console's origin on the first deploy.** `RAILWAY_PUBLIC_DOMAIN` was set on the first deploy. The instance's generated domain served the console's sign-in page with `frame-ancestors 'none'`, `/readyz` answered `{"status":"ready"}`, and the console's state read no operator enrolled.
- **The start command.** It replaces the image's command whole: the migrator ran `/migrate`, logged `migrated version=0004_log_lock_bound_and_verifier.sql`, the newest migration of that day, on its first attempt, and ended `Completed`.
- **The order.** The instance stayed `Queued` while the migrator deployed, and came online after the migrator's `Completed`. That was a template's deploy; a later push is not ordered, and readiness covers that.
- **Postgres stays private.** Postgres showed as an unexposed service: no domain and no TCP proxy.
- **A redeploy keeps the data.** Postgres was redeployed. The instance stayed ready throughout and after, so the recorded schema version survived on Postgres's volume.
- **A trial workspace may refuse the deploy** ("resource provision limit exceeded") when it already holds other projects.
