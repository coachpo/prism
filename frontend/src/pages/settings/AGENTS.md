# Settings orchestration

- Normalize sections through `settingsNavigation.ts`, discard legacy tabs and preserve deep-link focus.
- Follow public groups rather than component names: `global` holds display, costing and audit; `instance` holds authentication, retention and jobs.
- Keep family audit, header blocking and User-Agent rules in independent read and mutation lifecycles.
- Require fresh server [preflight and confirmation](../../../../docs/observability-api/retention-settings.md) for destructive retention changes.
- Treat durable jobs as authoritative; separate list and detail cursors, refresh manually and recalibrate after writes or cancellation.
- Route dirty, saving and saved feedback through the section save action, not independent saves or toasts alone.
- Keep bootstrap file editing out of Settings.
