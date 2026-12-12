# Endpoint Guidance

Share `endpointdomain` helpers with inline creation in `../connections/`.

- Use direct references for reads and locked deletion checks, including disabled and orphan blockers; return typed stale-cursor and in-use conflicts.
- Keep stored keys encrypted and reads metadata-only; derive display HMACs from plaintext, not ciphertext.
- Advance configuration revision only for normalized URL or key-identity changes; distinguish rename timestamps from key rotation and preserve no-op writes.
- Sort by folded name, exact name and ID, not target positions.
- Limit [verification](../../../../../docs/management-api/endpoints.md#changes-and-verification) to bounded, same-origin metadata probes using shared provider auth, with no persisted result, generation, feedback or history.
