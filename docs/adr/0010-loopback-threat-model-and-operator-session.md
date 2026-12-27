# ADR-0010: Network exposure, threat model and operator session

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

The daemon can approve a tool call, lift a freeze and show every diff. The product spec
([`signalbox-spec.md`](../../signalbox-spec.md)) asks for a credential only "If bound to a non-loopback interface"
(line 458) and lets a client name the actor of an action (line 269). The spec review found:

- V1-05: the supervised agent runs as the operator's own account. It can call the API, stop the daemon or remove the
  hooks, so "enforced" is true only for an agent that cooperates.
- V1-06: loopback is not access control. A web page, a page that rebinds its DNS name, another account on the machine
  and the far end of a tunnel all reach the port.
- V1-23: nothing authenticates the daemon. Any program can hold port 4310 and answer "allow" to a hook.
- V1-20: LAN access as specified does not work in a browser and has no token rules.

`http.CrossOriginProtection` does not close V1-06. Its documentation says that `GET`, `HEAD` and `OPTIONS` are always
allowed, and so are requests with neither header. A run on go1.27.5 also passed a request whose foreign `Origin`
equals a foreign `Host`.

## Decision

1. Signalbox assumes a cooperative agent (D-09). It guards against mistakes, over-reach and misleading text. It states
   what it does not do in a never-claim list, and names managed settings and a separate account as the route to a real
   boundary.
2. The daemon listens on `127.0.0.1` and on a Unix socket. `--lan` and `--bind` are refused in V1 (D-04).
3. Every request that reaches a handler passes one floor before routing, from the first endpoint on (`net/http`
   refuses malformed ones itself): a `Host` list with the bound port, fetch metadata and `Origin` on every method,
   JSON writes only, no CORS headers, three security headers. `serve --dev` admits one more origin and never another
   `Host`.
4. From M2 every operator route needs an operator session, on every bind. `serve` prints a one-time link with the
   token in the URL fragment. The page exchanges it for an `HttpOnly`, `SameSite=Strict` cookie. The daemon stores a
   hash only.
5. The CLI and the hook use the socket, inside a directory of mode 0700, and never fall back to TCP. Each side checks
   the user of the other where the platform allows it.
6. Two capability classes, operator and ingest, are enforced by the server. A runner has a credential for one task.
   The server sets the actor and the channel.

The numbers, names and failure cases are in
[`tasks/security-baseline/spec.md`](../../tasks/security-baseline/spec.md), sections 3 to 8 of that file.

## Consequences

Easier: web pages, DNS rebinding, other accounts, tunnels and a program that holds the port are kept away from
decisions, each by a check that has a test. Labels and documents have one list of what they may not say.

Harder: a person opens a link once per browser every 30 days. Every operator test needs a session or the socket. Two
listeners have to be kept in step.

- Until M2-03 every account on the machine can read what the daemon shows. M1 has no route that approves or stops
  anything.
- A process of the same account, the agent included, stays outside every check.
- Cookies do not separate ports. Another local program on `127.0.0.1` can receive the session cookie.
- On macOS the directory mode is the control on the socket; whether the peer's user can be read is unverified (M2-04,
  M2-65).

Out of scope: LAN mode, bearer tokens and scopes (M3-05), and an agent that tries to escape.

## Alternatives

- **An adversarial-agent model.** It needs separation by the operating system: managed settings, another account or a
  sandbox. Hooks that run with the agent's own permissions cannot give it. Out of reach for V1; named as the route
  instead.
- **The floor only, without a session on loopback.** It stops web pages and DNS rebinding. Other accounts and tunnels
  would still approve tool calls. Rejected.
- **A token file that clients send in a header.** `EventSource` cannot set a header, so the stream would need a second
  way. Rejected for the browser.
- **The token in the query of the link.** It would be in request lines, logs and history, and a program that previews
  links could use it up. Rejected in favour of the fragment.
- **TCP for the hook with a shared secret and a challenge**, the other option of V1-23. It needs a protocol of its own
  where the socket needs a directory mode. Rejected.
- **LAN mode in V1.** Plain HTTP on a network shows every diff and token to that network. Deferred to M3-05.
