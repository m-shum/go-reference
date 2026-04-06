# Classifieds App

## Overview

This is a basic non-authenticated CRUD application that allows creation, updating, and soft-delete of listings. See Limitations for more information on what was included in the scope.

## Prerequisites

- Docker and Docker Compose (daemon running)
- Go 1.26+ (for `make test-backend` / `make test-integration` on the host)
- Node.js and pnpm (if you develop or test the frontend outside Docker)

## Environment variables

For the sake of this exercise, environment variables were committed along with the code.
Postgres credentials and database name live in `**backend/.env**` and include:

- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`

## Running the project

Run all commands from the **repository root**. The Makefile passes `--env-file backend/.env` to Compose.

```bash
# Start db, backend, frontend, and Adminer (builds images if needed)
make start

# Backend + database only (no frontend or Adminer)
make start-backend

# Rebuild images and start (after Go/Dockerfile changes)
make build

# Stop and remove containers
make stop

# Follow backend logs
make logs
```

**Tests**

```bash
# Go unit tests
make test-backend

# Repository integration tests (Docker must be running; uses Testcontainers)
make test-integration
```

**URLs** (after `make start`):

- Frontend: [http://localhost:3000](http://localhost:3000)
- API base: `http://localhost:8080/api`
- Adminer: [http://localhost:8081](http://localhost:8081)

---

## API endpoints



<!-- markdownlint-disable MD033 -->

<table>
<thead>
<tr>
<th>Endpoint</th>
<th>Payload</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>POST /api/listings</code></td>
<td>
<p><strong>JSON body</strong></p>
<pre lang="json"><code>{
  "title": "Vintage desk",
  "description": "Solid wood.",
  "price": 120.5,
  "category": "Furniture",
  "published": true
}</code></pre>
<table>
<thead><tr><th>Property</th><th>Value</th><th>Required</th></tr></thead>
<tbody>
<tr><td><code>title</code></td><td>string (max 255)</td><td>true</td></tr>
<tr><td><code>description</code></td><td>string</td><td>false</td></tr>
<tr><td><code>price</code></td><td>number (≥ 0) or omitted / <code>null</code></td><td>false</td></tr>
<tr><td><code>category</code></td><td>string (max 50)</td><td>true</td></tr>
<tr><td><code>published</code></td><td>boolean</td><td>false</td></tr>
</tbody>
</table>
</td>
<td>Create a listing. <code>published: true</code> → status <strong>Active</strong>, <code>false</code> → <strong>Inactive</strong>.</td>
</tr>
<tr>
<td><code>PUT /api/listings/:id</code></td>
<td>
<p><strong>JSON body</strong> (same shape as <code>POST /api/listings</code>)</p>
<pre lang="json"><code>{
  "title": "Vintage desk (updated)",
  "description": "Price drop.",
  "price": 99,
  "category": "Furniture",
  "published": false
}</code></pre>
<table>
<thead><tr><th>Property</th><th>Value</th><th>Required</th></tr></thead>
<tbody>
<tr><td><code>title</code></td><td>string (max 255)</td><td>true</td></tr>
<tr><td><code>description</code></td><td>string</td><td>false</td></tr>
<tr><td><code>price</code></td><td>number (≥ 0) or omitted / <code>null</code></td><td>false</td></tr>
<tr><td><code>category</code></td><td>string (max 50)</td><td>true</td></tr>
<tr><td><code>published</code></td><td>boolean</td><td>false</td></tr>
</tbody>
</table>
</td>
<td>Update a listing (<code>:id</code> = UUID).</td>
</tr>
<tr>
<td><code>DELETE /api/listings/:id</code></td>
<td></td>
<td>Soft-delete (<code>status</code> becomes <strong>Deleted</strong>).</td>
</tr>
<tr>
<td><code>GET /api/listings</code></td>
<td>
<p><strong>Route query</strong></p>
<pre><code>?category=Furniture&amp;search=desk&amp;page=1&amp;limit=10</code></pre>
<table>
<thead><tr><th>Property</th><th>Value</th><th>Required</th></tr></thead>
<tbody>
<tr><td><code>category</code></td><td>string</td><td>false</td></tr>
<tr><td><code>search</code></td><td>string</td><td>false</td></tr>
<tr><td><code>page</code></td><td>number (integer)</td><td>false (default <code>1</code>)</td></tr>
<tr><td><code>limit</code></td><td>number (integer)</td><td>false (default <code>100</code>)</td></tr>
</tbody>
</table>
</td>
<td>Paginated active listings. <code>search</code> matches title case-insensitively (substring).</td>
</tr>
<tr>
<td><code>GET /api/listings/:id</code></td>
<td></td>
<td>One listing by UUID.</td>
</tr>
</tbody>
</table>

<!-- markdownlint-enable MD033 -->

---

## Example requests and responses

### Create listing `POST /api/listings`

**Request payload:**

```json
{
  "title": "Vintage desk",
  "description": "Solid wood, good condition.",
  "price": 120.5,
  "category": "Furniture",
  "published": true
}
```

**OK response** (`201 Created`)

```json
{
  "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "title": "Vintage desk",
  "description": "Solid wood, good condition.",
  "price": 120.5,
  "category": "Furniture",
  "status": "Active",
  "created_at": "2026-04-05T12:00:00Z",
  "updated_at": "2026-04-05T12:00:00Z",
  "deleted_at": null
}
```

**Error responses**

`400 Bad Request` – `{"errors": [{"field": "title", "message": "This field is required"}]}`
`500 Internal Server Error` – `{"error": "Error creating listing"}`

### Update listing `PUT /api/listings/:id`

`PUT /api/listings/3fa85f64-5717-4562-b3fc-2c963f66afa6`

**Request payload:**

```json
{
  "title": "Vintage desk (updated)",
  "description": "Price drop.",
  "price": 99,
  "category": "Furniture",
  "published": false
}
```

**OK response** (`200 OK`)

```json
{
  "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "title": "Vintage desk (updated)",
  "description": "Price drop.",
  "price": 99,
  "category": "Furniture",
  "status": "Inactive",
  "created_at": "2026-04-05T12:00:00Z",
  "updated_at": "2026-04-05T12:05:00Z",
  "deleted_at": null
}
```

**Error responses**

`400 Bad Request` – `{"error": "Invalid ID format"}` (invalid `:id` UUID)
`400 Bad Request` – `{"errors": [{"field": "title", "message": "This field is required"}]}`
`404 Not Found` – `{"error": "Listing not found"}`
`500 Internal Server Error` – `{"error": "Error updating listing"}`

### Delete listing `DELETE /api/listings/:id`

`DELETE /api/listings/3fa85f64-5717-4562-b3fc-2c963f66afa6`

**OK response** (`200 OK`)

```json
{
  "message": "Listing deleted",
  "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "status": "Deleted",
  "updated_at": "2026-04-05T12:10:00Z",
  "deleted_at": "2026-04-05T12:10:00Z"
}
```

**Error responses**

`400 Bad Request` – `{"error": "Invalid ID format"}`
`404 Not Found` – `{"error": "Listing not found"}`
`500 Internal Server Error` – `{"error": "Error deleting listing"}`

### List listings `GET /api/listings`

`GET /api/listings?category=Furniture&search=desk&page=1&limit=10`

**OK response** (`200 OK`)

```json
{
  "data": [
    {
      "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
      "title": "Vintage desk",
      "description": "Solid wood.",
      "price": 120.5,
      "category": "Furniture",
      "status": "Active",
      "created_at": "2026-04-05T12:00:00Z",
      "updated_at": "2026-04-05T12:00:00Z"
    }
  ],
  "total": 1,
  "total_pages": 1,
  "page": 1,
  "limit": 10,
  "next_page": null,
  "prev_page": null
}
```

**Error responses**

`500 Internal Server Error` – `{"error": "Error fetching listings"}`

### Get listing by ID `GET /api/listings/:id`

`GET /api/listings/3fa85f64-5717-4562-b3fc-2c963f66afa6`

**OK response** (`200 OK`)

```json
{
  "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "title": "Vintage desk",
  "description": "Solid wood.",
  "price": 120.5,
  "category": "Furniture",
  "status": "Active",
  "created_at": "2026-04-05T12:00:00Z",
  "updated_at": "2026-04-05T12:00:00Z",
  "deleted_at": null
}
```

**Error responses**

`400 Bad Request` – `{"error": "Invalid ID format"}`
`404 Not Found` – `{"error": "Listing not found"}`
`500 Internal Server Error` – `{"error": "Error fetching listing"}`

---

## Assumptions

- UUIDs are used as primary keys in listings instead of auto-increment ids (see Performance note below)
- Gin is used to handle requests, validation, and errors
- Default paginated responses return 100 items since the listing objects are small
- Categories are the only available filter (aside from Search)
- Search is carried out on the title only
- @nuxt/a11y is added on the frontend for accessibility auditing during development

---

## Limitations

To keep within a reasonable execution timeframe for this exercise, the features below were omitted.

### Authentication & draft mode

This codebase does not include auth or user logic. Listing states include an 'Inactive' property that would be used to view drafts if user sessions were implemented.

### Soft-delete cleanup

This project handles deletions as updates by setting a `status` of `Deleted` and a `deleted_at` date. In production, these listings would be cleaned up after a set period (e.g. 30 days after `deleted_at`) with a cron job or equiv.

### Assets & media

Asset & Media logic was omitted.

### Filters

The current demo logic uses hardcoded arrays of categories. This is brittle & not scalable because any time a category is updated, the change does not propagate to all the other parts of the app where categories are referenced.

The current logic does not permit combined filters (e.g. `?category=garden,vehicle`) neither when filtering listings, nor when creating/updating listings.

### Microinteractions & UI polish

Loading states do not use a timeout & trigger immedaitely, which causes a flash when the response times are quick.

---

## What I would do differently in production

### Performance

Implement connection pooling.
Keep the auto-incremented ID as the primary key since integers are faster to sort through compared to UUIDs.

### Auth & user sessions

Implement a table of users along with user sessions & authentication to allow for creation & editing of draft listings, user dashboards, etc.

### Draft mode

Enable users to save draft listings and publish listings. E.g. when creating a listing, a user would be able to save it to edit and publish later, or publish immediately (some of this logic was scaffolded in using the `published` field and `Inactive` listing status).

### Automations

Automate permanent deletion of soft-deleted listings after a period of time.
E.g. listings with a status of `Deleted` and a `deleted_at` date older than 30 days would be permanently removed with a cron job scheduled to run every 24 hours.

### Assets & media

Add a featured asset & gallery fields to the listing object.

### Filtering & categories

Store categories in a table & add them to listings as relationships.
Add multi-select functionality to the filter menu on the frontend, enabling multiple categories in the filter query.

### Microinteractions & UI polish

Implement timeout logic to loading indicators to prevent flashing. For example: a loader animation would be triggered with a timeout; if the API request that triggered it returns a response before the timeout is done, the animation would be cancelled and the loader would never show.

Refine animations & interactions based on a design system.

### Design system

Add a library of base components such as buttons for consistent application of a design system.
Add an actual tailwindcss config to define color, spacing, typography, layout, interaction, etc.

### Testing

Extend tests to the service layer & implement E2E tests.
Add accessibility testing on the frontend.
Implement commit hooks to automate test runners & linting.
Implement commitlint to avoid top hits such as "some changes" and "wip" (23 files changed).

### Search functionality

Enable live-search.
Implement EsasticSearch for more advanced search functionality.
