# Command compatibility

Jokku keeps Dokku's command names, argument order and output, except where
noted. This table tracks what exists today. Milestones are described in
[architecture.md](architecture.md#milestones).

✅ works now · 🔜 planned (milestone) · ➕ Jokku-only · ✏️ replaces a Dokku command · ✖ not planned

How an app is built is the one area that departs from Dokku: Dokku has no
compose builder, and choosing a builder and its file there takes commands in
several namespaces. In Jokku it is one command, `builder:dockerfile`,
`builder:compose` or `builder:image`.

## Apps and config

| Command | Status |
| --- | --- |
| `apps:list`, `apps:create`, `apps:destroy [--force]`, `apps:rename`, `apps:clone`, `apps:lock`, `apps:unlock`, `apps:exists`, `apps:report` | ✅ |
| `config:show`, `config:get [--quoted]`, `config:set [--no-restart] [--encoded]`, `config:unset`, `config:keys`, `config:export [--format]`, `config:clear`, all with `--global` and `--merged` | ✅ |
| `config <app>` (alias of `config:show`) | ✅ |

## Deploys

| Command | Status |
| --- | --- |
| `git push jokku main` (auto-creates the app; builds and deploys with zero downtime) | ✅ |
| `git:set`, `git:report` (`deploy-branch`, `keep-git-dir`) | ✅ |
| `builder:dockerfile <app> [<path>]` (the default builder; replaces `builder:set selected` and `builder-dockerfile:set dockerfile-path`) | ✏️ ✅ |
| `builder:compose <app> [<path>]`: deploy a compose file, a process type per service | ➕ ✅ |
| `builder:image <app> <image>` (replaces `git:from-image`; pulls the image; creates the app if needed; `ps:rebuild` pulls again; refuses `git push` until `builder:dockerfile`) | ✏️ ✅ |
| `builder:set` (`build-dir`, `procfile`; `procfile` replaces `ps:set procfile-path`), `builder:report` | ✅ |
| `registry:login [--password-stdin] <server> <username> [<password>]`, `registry:logout`, `registry:report` | ✅ logins apply to every app |
| `git:sync [--build]`, `git:from-archive` | 🔜 M3 |
| `git:generate-deploy-key`, `git:public-key`, `git:allow-host`, `git:auth` | 🔜 M3 |
| `ps:rebuild` | ✅ |
| `docker-options:add ... build` (build args) | 🔜 later |
| `releases` | ➕ ✅ |
| `releases:rollback` | ➕ 🔜 M4 |
| herokuish / CNB / nixpacks / railpack builders | ✖ for now (Dockerfile and images only) |

## Processes and resources

| Command | Status |
| --- | --- |
| `ps:scale <app> [type=n ...] [--skip-deploy]`, `ps:report`, `ps:set` (`restart-policy`; the Procfile path is `builder:set procfile`) | ✅ |
| `ps:set <app> sleep-after <duration>` | ➕ ✅ the app's instances stop after that long without requests (30s at least); the next request starts them again and waits for them |
| `ps:start`, `ps:stop`, `ps:restart` | ✅ `ps:start` also wakes a sleeping app |
| `ps:inspect` | ✖ use `ps:report` |
| `resource:limit [--process-type] [--cpu] [--memory]`, `resource:limit-clear`, `resource:report` | ✅ applied with a rolling restart |
| `resource:reserve` | ✖ in a microVM the limit *is* the reservation |
| `checks:set` (`wait-to-retire`, `timeout`), `checks:report` | ✅ |
| `checks:enable`, `checks:disable`, `checks:skip` | 🔜 later |
| `logs [-t] [-n N] [-p type] [-q]`, with Heroku-style `app[router]` lines per request (`-p router` for only those) | ✅ |
| `enter <app> [<process>] [<command>...]` (a shell, or one command, in a running instance; `--root`) | ✅ |
| `run` (a one-off instance) | 🔜 M4 |

## Routing

| Command | Status |
| --- | --- |
| `domains:add`, `domains:remove`, `domains:set`, `domains:clear`, `domains:report`, and the `-global` variants | ✅ |
| `proxy:enable`, `proxy:disable`, `proxy:report` | ✅ |
| `letsencrypt:enable`, `letsencrypt:disable`, `letsencrypt:set` (`email`), `letsencrypt:report` | ✅ off for new apps, as in Dokku |
| `ports:list`, `ports:add`, `ports:set`, `ports:remove`, `ports:clear` | 🔜 later (apps listen on `$PORT`) |
| `certs:add`, `certs:remove`, `certs:report` | 🔜 M3 |
| `external:create <name> <url> [--via NODE] [--insecure]`, `external:list`, `external:info`, `external:set` (`url`, `via`, `insecure`), `external:destroy` (route domains to services Jokku doesn't run, on your network) | ➕ ✅ |
| `http-auth:enable <app> [<user>...] [--password]`, `http-auth:disable`, `http-auth:set-password`, `http-auth:report` | ✅ a login page instead of basic auth; users can have authenticator codes |
| `http-auth:add-allowed-ip`, `http-auth:remove-allowed-ip`, `http-auth:add-bypass-path`, `http-auth:remove-bypass-path` | ✅ |
| `http-auth:share <app> [--expires 24h] [--note]`, `http-auth:shares`, `http-auth:unshare` (links that let their holder in until they expire) | ➕ ✅ |
| `http-auth:token <app> <user> [--expires] [--note]`, `http-auth:tokens`, `http-auth:untoken` (API tokens, sent as `Authorization: Bearer`, for clients that can't log in with a form, like an MCP agent) | ➕ ✅ |
| `http-auth:users:add <name> [--totp]`, `http-auth:users:list`, `http-auth:users:passwd`, `http-auth:users:totp [--off]`, `http-auth:users:remove`, `http-auth:set --global` (`login-domain`, `session-days`) | ➕ ✅ |
| `firewall:report`, `firewall:unban <ip>`, `firewall:add-allowed-ip`, `firewall:remove-allowed-ip`, `firewall:enable`/`firewall:disable` (`<app>` or `--global`), `firewall:set` (`not-found`, `window`, `ban`, `rate`, `burst`): bans addresses that scan for weaknesses and slows floods, on by default | ➕ ✅ |
| `nginx:*` | ✖ Caddy replaces nginx |

## Server

| Command | Status |
| --- | --- |
| `jokku update [--yes] [--version vX]` (asks first; backs up and rolls back) | ➕ ✅ |
| `jokku setup` (repair or reapply server setup) | ➕ ✅ |
| `jokku splash`, `splash:enable`, `splash:disable` (the logo and live figures about the server and the cluster at login) | ➕ ✅ |

## Access

| Command | Status |
| --- | --- |
| `ssh-keys:add <name> [file]` (or stdin), `ssh-keys:remove [--fingerprint]`, `ssh-keys:list [--format json]` | ✅ |
| `ssh jokku@host <command>` with no local install | ✅ |
| `jokku` on the server, installed by `install.sh` | ✅ |
| Optional local client via the `jokku` git remote or `JOKKU_HOST` (not required) | ✅ |
| `tokens:create`, `tokens:list`, `tokens:remove` (HTTPS API) | ➕ 🔜 M3 |

## Cluster

| Command | Status |
| --- | --- |
| `cluster:join-command [--ttl 1h] [--reusable]` (prints an `install.sh --join` one-liner) | ➕ ✅ |
| `cluster:report` | ➕ ✅ |
| `nodes:list`, `nodes:report`, `nodes:set` (`schedulable`, `ingress`) | ➕ ✅ |
| `nodes:drain`, `nodes:undrain` (moves instances off with no downtime; instances with volumes stop briefly while their disks move) | ➕ ✅ |
| `nodes:rebalance [--dry-run] [--volumes]` (spreads instances over the nodes again, as after an undrain; with `--volumes`, instances with volumes move too, each stopping briefly) | ➕ ✅ |
| `nodes:remove [--force]` | ➕ ✅ |
| `network:test [--seconds N]`, `network:report` (tests every link between the nodes over the mesh, one at a time: throughput, round trips and lost pings, and how each node compares with the test before) | ➕ ✅ |
| `edge:add [<user>@]<address> [--name] [--print]` (a public server routing your domains to nodes behind NAT; installs it over ssh), `edge:list`, `edge:remove [--force]` | ➕ ✅ |
| `events [<app>] [-n N]` | ➕ ✅ |
| `top` (live terminal dashboard of nodes, apps, instances, events, and a real-time Traffic view of requests) | ➕ ✅ |
| Rolling update of every node from the control node | 🔜 (for now: `sudo jokku update` on each node) |
| Replicated control node | 🔜 later |

## Storage and services

| Command | Status |
| --- | --- |
| `storage:mount <app> <name>:<path> [--process-type] [--size] [--no-restart]` (creates the volume if needed), `storage:unmount`, `storage:list`, `storage:report` | ✅ named volumes instead of host directories; a local volume is attached to one instance |
| `storage:create [--size] [--type]`, `storage:resize`, `storage:move <app> <name> <node>`, `storage:destroy [--force]` | ➕ ✅ |
| `storage:export <app> <name> [--live] > file.tar.gz`, `storage:import <app> <name> [--clear] [--keep-owners] < file.tar.gz` | ➕ ✅ |
| `storage:ensure-directory` | ✖ volumes are disks, created by `storage:mount` |
| `backups:destination-add <name> --endpoint --bucket [--region] --access-key-id [--no-encrypt]`, `backups:destinations`, `backups:destination-remove`, `backups:key` | ➕ ✅ S3-compatible buckets; encrypted with a key you keep |
| `backups:set <app> <volume> <destination> [<path>] [--every] [--keep-recent] [--keep-daily] [--auto-restore on\|off]`, `backups:unset`, `backups:run`, `backups:list`, `backups:restore <app> <volume> [<backup>] [--node] [--skip-backup]`, `backups:report` | ➕ ✅ incremental, block by block; every 15 minutes by default; restored onto another node when its node is down 5 minutes |
| `storage:discard-old-copy <app> <name>` (the disk a node kept after its volume was restored elsewhere) | ➕ ✅ |
| `backups:cluster <destination> [<path>] [--every] [--keep-recent] [--keep-daily]`, `backups:cluster-unset`, `backups:cluster-run`, `backups:cluster-list` (the control node's database, identity and recent releases; hourly once a destination exists) | ➕ ✅ |
| `jokku restore-cluster --endpoint --bucket --access-key-id [--path] [--backup]` (as root, on a new control node) | ➕ ✅ |
| Object-storage volumes (`--type s3`), shared by many instances | 🔜 later |
| `db:postgres:*`, `db:mysql:*`, `db:redis:*`: `create [--image] [--image-version] [--size] [--memory]`, `link [--alias] [--no-restart]`, `unlink`, `connect`, `export`, `import` (Postgres, MySQL), `info [--dsn] [--public-dsn]`, `list`, `logs`, `restart`, `stop`, `start`, `destroy`; and `db:list` | ✏️ ✅ replaces Dokku's `postgres:*`, `mysql:*` and `redis:*` plugins |
| `db:<engine>:expose <name> <domain> [--port] [--allow <ips>] [--lan]`, `db:<engine>:unexpose` (clients outside reach a database through the proxies, edges included unless `--lan` keeps it on your network: Postgres and Redis over TLS, sharing 5432 and 6379 and told apart by domain; MySQL on a port of its own) | ➕ ✅ |
| `db:<engine>:users:list <name> [--dsn]`, `users:add <name> <user> [--read-only]`, `users:passwd`, `users:remove` (a Postgres or MySQL database's logins: Jokku makes the password, and a user reads and writes data but not the schema, or only reads) | ➕ ✅ |
| `db:sqlite:*` (a SQLite file on an app's volume) | ➕ 🔜 next |
| `plugin:*` | ✖ |
