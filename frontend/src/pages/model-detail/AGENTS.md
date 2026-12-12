# Terminal Targets and model-detail helpers

- Reuse `../models/accessTargetFormState.ts` for the shared mixed editor.
- Lock the owner’s text mode even on prefill; image-only owners keep null and prefill creates an independent binding.
- Empty-set text coverage cannot establish [image support](../../../../docs/runtime-api.md#openai-image-capability-independent-dimension-containment) or override backend compatibility.
- Prefill upstream identity only on create; preserve edits, omit unchanged PATCH values and validate explicit blanks through `upstreamModelIdField.ts`.
- Parse structured overlays and schedules before submitting and map server field errors to their inputs.
- Access-target mutations use row IDs, connection mutations use connection IDs, and target moves retain shared mixed ordering.
- Submit both [pricing guards](../../../../docs/management-api/targets.md#terminal-target-writes) only for changed references; display complete card meaning without editing templates here.
- Include enabled same-family non-entries as candidates; refresh diagnostics and model list after mutations and keep diagnostics abortable.
- Count distinct upstream identities case-sensitively on direct bindings only, keep unknowns separate and consume create/focus state once.

- Keep models.dev state independent of Pi bindings.

- Retain only same-model stale evidence with the shared timezone and disable writes until a successful read.
- Reuse the append pager and preserve confirmed coordinates, revisions, timestamps and sparse override semantics through each catalog dialog.
- Mount the shared catalog pricing dialog with the current target locked, separate from metadata binding.
