# Changelog

Notable changes to `probez`. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.2.1 — 2026-12-12

### Changed

- The two error log lines (`probez: failed to encode status`, `probez: server error`) carry the failure under the `error` attribute instead of `err`, the key log pipelines conventionally index for a failure. A dashboard, alert or query that matches the `err` attribute of these two lines must read `error` instead. No API change.

## 0.2.0 — 2026-08-16

### Added

- `WithLivenessCheck(name, fn)`, progress-based liveness: `/livez` also consults the predicates it is given, `/status` reports each by name and `/readyz` fails along with them.

## 0.1.0 — 2026-04-23

Initial release: `/livez`, `/readyz` and `/status` probes with heartbeat and automatic liveness modes.
