# Canada Compliance API

Canada Compliance exposes its platform over GraphQL, an MCP (Model Context Protocol) server, a small public cookie-banner API and webhooks. Everything below works against any instance; examples use `https://compliance.aiomp.tech`.

| API | Base path | Auth | Used for |
|---|---|---|---|
| Console GraphQL | `/api/console/v1/graphql` | OAuth2 access token (`Authorization: Bearer …`) or console session cookie | Everything the console does: organizations, frameworks, controls, evidence, connectors, access reviews, audits, trust centre, users |
| Connect GraphQL | `/api/connect/v1/graphql` | OAuth2 access token (`Authorization: Bearer …`) | The end-user identity surface: profile, memberships, invitations, OAuth2 clients and access tokens |
| MCP server | `/api/mcp/v1` | OAuth 2.1 Bearer token (protected-resource metadata at `/.well-known/oauth-protected-resource/api/mcp/v1`) | Tool-calling access for AI agents (Claude, Codex, Hermes, …) |
| Cookie-banner API | `/api/cookie-banner/v1/{bannerID}/…` | None (public, restricted by banner CORS) | Consent banner config, consents and tracker reports from the embedded SDK |
| Compliance portal | portal domains (`portals.<instance>` / custom domain) | Visitor session or management token | Public trust centre: documents, subprocessors, audits, commitments |

## Authentication

### Create an access token

1. Sign in to the console.
2. Avatar menu → **OAuth tokens** → **New OAuth token** (`/me/oauth-tokens/new`).
3. Choose the organization and scopes, copy the token — it is shown once.

Send it as a bearer token on every request:

```
Authorization: Bearer <token>
```

The `prb` CLI (`cmd/prb`) uses the same OAuth2 flow: `prb auth login --hostname compliance.aiomp.tech`.

### MCP discovery

AI agents discover OAuth metadata automatically:

```
GET /.well-known/oauth-protected-resource
GET /.well-known/oauth-protected-resource/api/mcp/v1
```

The MCP endpoint speaks JSON-RPC 2.0 over streamable HTTP (`POST /api/mcp/v1` with `Accept: application/json, text/event-stream`). Example `tools/list`:

```bash
curl -s https://compliance.aiomp.tech/api/mcp/v1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

## Console GraphQL

Endpoint: `POST https://<instance>/api/console/v1/graphql`
Body: `{ "query": "...", "variables": { ... }, "operationName": "..." }`

```bash
curl -s https://compliance.aiomp.tech/api/console/v1/graphql \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"{ connectorProviders { provider displayName apiKeyExtraSettings { key required } } }"}'
```

Every response is `{ "data": … }` or `{ "errors": [ { "message": …, "extensions": { "code": … }, "path": […] } ] }`. Common codes: `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `INVALID`, `INTERNAL`.

### Pagination

List fields use cursor pagination (`first`, `after`, `last`, `before`), returning a connection:

```graphql
query Frameworks($orgId: ID!, $after: CursorKey) {
  organization: node(id: $orgId) {
    ... on Organization {
      frameworks(first: 25, after: $after) {
        edges { node { id name } }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}
```

### Creating an API-key connector

Provider-specific settings are declared on `ConnectorProviderInfo.apiKeyExtraSettings` and submitted as flat fields on `CreateAPIKeyConnectorInput`:

```graphql
mutation ConnectGitLab($input: CreateAPIKeyConnectorInput!) {
  createAPIKeyConnector(input: $input) {
    connector { id provider connectionStatus }
  }
}
```

```json
{
  "input": {
    "organizationId": "<org-id>",
    "name": "GitLab (production)",
    "provider": "GITLAB",
    "apiKey": "<personal-access-token>",
    "gitlabGroupId": "<group-id>"
  }
}
```

| Provider | Settings field | Key presentation |
|---|---|---|
| `GITLAB` | `gitlabGroupId` | Bearer |
| `ZENDESK` | `zendeskSubdomain` | Basic `email/token:api_token` |
| `ASANA` | `asanaWorkspaceGid` | Bearer |
| `CLICKUP` | `clickupTeamId` | `Authorization` header (raw token) |
| `MONDAY` | — | `Authorization` header (raw token) |
| `LINEAR` | — | `Authorization` header (raw token) |
| `VERCEL` | `vercelTeamId` | Bearer |
| `NETLIFY` | `netlifyAccountSlug` | Bearer |
| `AZURE_DEVOPS` | `azureDevOpsOrganization` | Basic `user:pat` |
| `CONFLUENCE` | `confluenceSiteUrl` | Basic `email:api_token` |
| `SPLUNK` | `splunkBaseUrl` | Bearer |
| `QUALYS` | `qualysBaseUrl` | Basic `user:password` |

User/role settings for OAuth2-only providers (Google Workspace, Microsoft 365, Slack, …) are handled by the OAuth2 connect flow instead (`initiateConnectorOAuth2` / callback).

### Schema

The GraphQL schema is split by domain under:

```
pkg/server/api/console/v1/graphql/*.graphql     # Console API
pkg/server/api/connect/v1/graphql/*.graphql     # Connect API
pkg/server/api/complianceportal/v1/graphql/*.graphql  # Compliance portal API
```

Introspection is available to authenticated callers, so GraphiQL/Postman/Insomnia can load the full schema from `/api/console/v1/graphql`.

## Connect GraphQL

Endpoint: `POST /api/connect/v1/graphql`. Same envelope and bearer-token auth as Console. Covers `viewer`, `profile`, `memberships`, `invitations`, `oauth2Clients` and `oauth2AccessTokens` (create, revoke, list your own tokens).

## Cookie-banner public API

| Method & path (under `/api/cookie-banner/v1/{bannerID}`) | Purpose |
|---|---|
| `GET /config` | Banner configuration (categories, translations; `?lang=` selects the locale) |
| `GET /consents/{visitorID}` | Stored consent record for a visitor |
| `POST /consents` | Record consent choices |
| `POST /detected-cookies` | SDK reports cookies found on the page |
| `POST /report` | SDK reports detected trackers/cookies |

No auth header: the handler applies per-banner CORS and an SDK version check (`X-SDK-Version`).

## Webhooks

Configure webhooks per organization in **Settings → Webhooks**. Payloads are JSON signed with the webhook secret; event names follow `<entity>:<action>`:

```
third-party:created|updated|deleted
user:created|updated|deleted
obligation:created|updated|deleted
right-request:created|updated|deleted
document:created|updated|archived|unarchived|deleted
document-version:created|updated|published|rejected|deleted
document-version-signature:requested|signed|cancelled
document-version-approval-quorum:requested|updated|approved|rejected|voided
task:created|updated|deleted
task-comment:created|updated|deleted
```

## Operational endpoints

| Path | Purpose |
|---|---|
| `GET /.well-known/openid-configuration` | OIDC discovery |
| `GET /.well-known/oauth-authorization-server` | OAuth 2.0 authorization-server metadata |
| `GET /.well-known/oauth-protected-resource` | Protected-resource metadata |

## Limits

- GraphQL queries are limited by a query-depth/complexity budget; large lists must use cursor pagination.
- Bulk operations and connector syncs run asynchronously; poll the connector's `connectionStatus` / access-review source sync state.
