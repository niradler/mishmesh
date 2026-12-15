# Changelog

## v0.1.16

- Recover missing Compose services on wake even when replicas of another service are still running. List required dependencies explicitly for partial recovery.
- Preview named tunnels with `mishmesh-agent validate web db --config agent.yml`. Unknown names now fail offline validation.
- Reuse cleared HTTP response buffers to reduce allocations in the ingress proxy.
- Update Go to 1.27.5, refresh Go dependencies and React Router, and fix native Vite configuration loading.

## v0.1.15

- Generate OpenAPI 3.1 from the registered API routes, serve it at `/api/v1/openapi.json`, and check the committed specification for drift.
- Report a running service as unhealthy when its readiness probe fails, expose the probe error in the UI, and map unhealthy services to down routes. Ingress continues proxying requests to these services without attempting a wake.

## v0.1.9

- The gateway now refuses agent decision queries larger than 8 KiB with `invalid_request` before any policy decision runs. Before, the cap was only enforced when decoding over the API.
- Cloudflare connection sync looks up DNS records for up to 8 hostnames at a time instead of one after another. On a 13-hostname connection a sync took about 7s; adding and removing hostnames wait for that sync, so they get faster too.
- Zero-trust coverage: new tests for M0 hard-check reasons in the access log, M4 live streams dropped on control disconnect, M8 user and service-account attribution on a shared gateway, and M10 intermediate name constraints issued end to end. Exit-agent e2e tests wait for registration, which fixes an `exit_offline` flake.
- Dependency updates: Go `modernc.org/sqlite` 1.61.0, `prometheus/client_golang`, `coder/websocket` 1.8.15 and `miniredis` 2.40.0; web `@tanstack/react-query`, `tailwind-merge`, `@types/node` and `lucide-react` 1.x; CI and release actions `setup-go`, `setup-node`, `build-push-action`, `goreleaser-action`, `setup-qemu-action` and `login-action`. `@vitejs/plugin-react` 6 is held back until the vite 8 migration.

## v0.1.0-beta.8

- Agent HTTP origination: `egress.originate` listeners (name → listen, upstream, token) and absolute-form `http://` / `https://` requests on the egress proxy are proxied per request, with TLS originated by the agent and strict upstream certificate verification (502 with a clear body on failure).
- `egress:request` Cedar action evaluated per request with `context.method`, `context.path`, `context.tls`, `context.decrypted` and `context.exit`. Dot-segment and non-absolute paths are refused before policy.
- Scoped credential injection: `@credential("name")` on an `egress:request` permit releases a secret only to agents listed on the credential (`/api/v1/egress/credentials`), sealed with HPKE to a per-session agent key bound to org, agent and credential name. The client's own copy of the header is stripped; injection onto plaintext `http` is refused with `credential_requires_tls`. Secret updates and deletions flush agent caches and pooled upstream connections.
- **Behavior change:** absolute-form `http://` requests through the egress proxy now need an `egress:request` permit in addition to `egress:connect`.
- Egress decryption foundation (server side): a per-org root CA created lazily with its key sealed at rest (`GET /api/v1/egress/ca` returns the PEM and SHA-256), a decrypt scope (`GET/PUT /api/v1/egress/decrypt`, `allow` = `host` or `*.domain`, `bypass` wins, IPs rejected, an empty allowlist means off), and agent intermediate issuance over the control channel (`cert_request`/`cert_response`). The server builds every name constraint from the org scope: the CSR supplies only a P-256 key, intermediates have path length 0 and exclude all IP addresses.
- Agent-side TLS decryption: for `CONNECT` targets inside the org's decrypt scope the agent terminates TLS with per-host leaves minted from its name-constrained intermediate, evaluates `egress:request` on every HTTP/1.1, HTTP/2 and WebSocket request (`context.decrypted == true`), injects scoped credentials and re-originates TLS with strict upstream verification. The chain is verified to the org root before use; intermediates rotate before expiry; SNI that disagrees with the `CONNECT` target is refused; bypassed and unlisted hosts pass through. Policy, credential and decrypt-scope changes flush agents. `mishmesh-agent ca` prints the org root to trust. See [Egress](docs/egress.md).
- **Breaking:** egress credentials require `destinations` (1–32 hosts, `*.domain` or exact IPs). The server releases a secret only to a matching request host and never for `TRACE`. Existing credentials load with no destinations and release nothing until updated.
- Egress hardening from the M9/M10 security review: decryption fails closed (`503` when the scope is unknown or a leaf cannot be minted; non-TLS traffic on decrypt-scoped `CONNECT` is closed; SOCKS refuses decrypt-scoped hosts); requests with lowercase methods, empty or `;` path segments are refused before policy; certificate requests get their own control-channel slots; intermediates live 4h and forbid email and URI names; `mishmesh-agent ca` tells you to compare the fingerprint with the admin API.
- Endpoint OIDC login verifies ID tokens with go-jose (RS256/ES256 only, `kid` selection, issuer, audience and expiry with 2m leeway), binds a per-login nonce, checks the discovery document's `issuer`, caps IdP response sizes and refetches JWKS on an unknown `kid` (at most once a minute).

## v0.1.0-beta.7

- Named Cloudflare public access and Tailscale private HTTPS connections over existing networks, with provider-owned hostname/protocol capabilities and per-endpoint Access refs. Preserve Connect, UDP and canonical ingress behavior. NetBird/WireGuard remain extension targets; VPN peer/key/route management and Kubernetes providers/drivers are outside this release.
- Typed Docker/Compose/Command config, readiness and Requires APIs plus descriptor-driven service/Connections/Access UI and topology. Explicit Save and restart reserves lifecycle admission across stop/save/apply/start, blocks stale wakes, and reports failed phase/saved state. Requirements share holds and manual stop/delete guards.
- **Clean slate, breaking:** initialize a fresh typed database. No old-schema converters, ciphertext/AAD migration, Cedar action rewrites, singleton Cloudflare routes/redirects or old-format imports. Service `spec`/`exec` and endpoint `public_access` inputs are rejected. Unsupported databases remain unchanged; existing typed databases reopen with their matching key. Previous installations/data stay separate.
- Generation-fenced durable aliases, ingress invalidation, always-redacted sensitive API config and presence-only connection secrets. Atomic no-overwrite key publication fixes concurrent first-start reads of incomplete keys.
- Regression scripts, retained isolated PostgreSQL fixtures and real browser/server/database/key save/reopen coverage. Windows/Linux races,12release crossbuilds and dual-OS govulncheck pass; zero reachable/imported-package findings, with an unsuppressed module-only advisory for unused OpenPGP.
- Replace the vulnerable Tailwind3 build dependency chain with Tailwind4; npm audit reports zero vulnerabilities. UI browser floor: Safari16.4+, Chrome111+, Firefox128+. See [Connections](docs/connections.md) and the [reviewable rollout runbook](.claude/scripts/pluggable-types/lab-rollout.md).

Live tailnet HTTPS requires a joined/tagged host, approvals/grants and a second-client check.

## v0.1.0-beta.2

- Bound runtime Postgres operations and connection-pool waits with a configurable five-second deadline (`MISHMESH_DATA_QUERY_TIMEOUT`, Helm `dataPool.queryTimeout`), so a stalled database produces a retryable API error instead of leaving requests waiting indefinitely.
- Preserve shorter caller deadlines; reject invalid/nonpositive timeout settings.
- Avoid including database passwords in startup configuration errors.
- Add repeatable published-image sustained traffic, backup/restore and database-stall validation. Fix the historical profiling harness for the current Redis pool configuration.

## v0.1.0-beta.1

First beta. One server binary, one agent binary, one Helm chart, three deployment shapes:
homelab, company / on-prem, SaaS.

### Tunnels and ingress
- HTTP(S) tunnels on subdomains and verified custom domains, with optional `/tunnel/{id}` path routing
- Raw TCP ports, TLS passthrough, WebSocket and SSE streaming, 100-continue uploads
- Automatic HTTPS via ACME (single pod) or a wildcard certificate secret (cluster)
- Endpoint policy: basic auth, OIDC login, IP allow/deny, mTLS, per-endpoint rate limits
- Forwarded headers with a trusted-proxy allowlist; clear 502/503/504 pages
- gRPC unary and bidirectional streams through HTTP/2 ingress and h2c/HTTPS upstreams
- Configurable upstream response-header timeout (5m default), including long-poll requests
- Path routing disabled consistently in ingress, agent announcements, control API URLs and SSH forwards

### Agent
- `agent.yml` with many tunnels per session, `start`, `validate`, `tls` commands
- `service install` for systemd, launchd and Windows services
- Reach-in-only gateways (no tunnels) for private network access
- Clear errors and exit on rejected tokens; reconnect with jittered backoff

### Private network access (reach-in)
- HTTP reach-in and raw TCP stream reach-in (`Upgrade: mishmesh-stream`) through an agent, org scoped

### Identity and tenancy
- Password and Google login, organisations, roles, invites, org switching
- Signup modes `org` (SaaS) and `invite` (company / homelab)
- Agent tokens hashed at rest, rotation revokes the previous token and drops the live session
- Custom domain ownership verification via DNS TXT
- Quotas (operator managed) with in-flight bandwidth metering

### Operations
- Postgres for durable state, Redis for cluster mode
- Cluster mode: stateless pods behind a load balancer, pod-to-pod relay, cluster-wide TCP port claims, drain on shutdown
- Prometheus metrics (token protected), readiness and liveness endpoints
- Docker Compose and Helm (homelab, company and SaaS profiles)
- Helm values for allowed origins, private proxy target rules and organization creation limits
- Concurrent bootstrap seeding across pods, with shared agent/token conflict validation
- Reserved TCP endpoints rebind to their existing port claims across agent/server restarts
- Go 1.26.9 and x/net v0.60.0 security patches

### Measured (4 vCPU / 8 GB pod)
- ~20k req/s at 1 KB, ~2.3 GB/s at 1 MB on one pod; cross-pod relay ~11k req/s at +2.5 ms p50
- ~70 KB RSS per idle agent; agents reconnect to a healthy pod within ~3 s of a pod failure

See README "Beta limitations" for known gaps.
