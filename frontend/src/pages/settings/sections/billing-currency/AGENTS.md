# Currency display and migration dialogs

- Use [costing protocol](../../costing/currencyMigrationProtocol.ts) and parent refresh; do not fabricate timestamps or send empty concurrency tokens.
- Page through inventory and templates, rendering complete role cards with explicit zero, pending and missing values distinct.
- Require repair input before same-currency preview; offer archive only on server eligibility and never present it as a cutover or FX editor.
