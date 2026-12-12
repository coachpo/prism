# Gateway Ownership

Keep gateway abstractions independent of Prism's concrete route registry in `../httpapi/runtime/operations.go`.

- Keep native branches in [provider adapters](provider/AGENTS.md), not core, routing or accounting.
- Runtime must release owned reservations when attempts finish.
- Clone caller-owned pointers during event normalization and pricing projection; keep kind, selection and role independent.
- Keep route reasons and usage sources valid under accounting normalization across routing, execution and reporting.
