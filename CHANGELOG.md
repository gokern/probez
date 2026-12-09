# Changelog

Notable changes to `probez`. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

### Changed

- The two error log lines (`failed to encode status`, `server error`) carry the failure under the `error` key instead of `err`, the name `slog` and most log pipelines use for it.
