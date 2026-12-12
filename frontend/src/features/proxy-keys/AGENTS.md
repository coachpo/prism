# Proxy-key lifecycles

- Reconcile each mutation through `proxyKeyMutationReconciliation.ts` independently of ledger reads; keep safe inline errors and recoverable drafts.
- Hand one-time create/rotate results to the [secret session](useProxyKeySecretSession.ts), then clear mutation data; never cache, persist, log or put the key in URLs or errors.
- Require saved acknowledgement or explicit abandon on every exit, including Escape, mask and refresh; copying or refetching is not acknowledgement.
- Keep navigation and unload guards in `ProxyKeysFeaturePage.tsx`; never couple a verification send to a key mutation.
- Offer only enabled direct entries for verification.
- Isolate visible-page usage errors from the secret session and never substitute zero.
