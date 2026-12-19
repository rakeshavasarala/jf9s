# ADR-0003: Own HTTP client, SDK only behind an interface

## Status

Accepted

## Context

jf9s needs full control over pagination, cancellation, retries and request logging. `jfrog-client-go` covers Artifactory well, but versions move fast and it pulls many dependencies.

## Decision

Use a thin client on `net/http` for all normal traffic. Keep `jfrog-client-go` behind the client interface and use it only where it saves real work (AQL helpers, build info types). v1 implements AQL and builds with the thin client; the SDK is not a direct dependency until a later ADR says otherwise.

## Consequences

- Request logging, redaction, retries and cancellation stay in one place.
- Adding a new endpoint does not require tracking SDK version churn.
