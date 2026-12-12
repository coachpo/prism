# Proxy-key presentation

- Leave ledger, mutation and independent secret sessions with [the feature](../../features/proxy-keys/AGENTS.md); query refresh must not close a secret.
- Confirm rotation and deletion; reconcile returned capacity without reloading or guessing it.
- Convert Settings wall time to RFC3339, blocking DST gaps and disclosing the earlier overlap choice; distinguish create-never and edit preserve/set/clear.
- Keep page-only usage unsortable and display read failures or staleness, not zero.
