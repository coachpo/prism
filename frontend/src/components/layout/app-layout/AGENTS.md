# Protected Shell

- Sidebar, breadcrumbs and global search share one navigation source. Publish route entity labels through the breadcrumb provider rather than resolving them again in the header.
- Version text uses the injected app version and build metadata; do not hard-code another visible version. Keep the shell independent of page queries.
