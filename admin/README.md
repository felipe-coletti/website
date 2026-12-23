# Admin

Panel to create and edit the site's content. It runs **only on your machine**: it's a separate
server from the public site (`server/cmd/admin`), listens only on `127.0.0.1` and is the only place
with write routes. The production binary (`server/main.go`) contains none of them.

For now it covers **projects**: create, edit, publish or schedule, delete and upload the cover.

## Security

- **Local only:** listens on `127.0.0.1`, unreachable from other machines (even on the local network).
- **Login:** a single password, stored as a PBKDF2-SHA256 hash (600,000 iterations) in
  `ADMIN_PASSWORD_HASH`. The session lives in an `HttpOnly`, `SameSite=Strict` cookie and lasts
  8 hours (restarting the admin asks for the password again).
- **Host and Origin checks:** requests with another `Host` (DNS rebinding) or, on write routes,
  with an `Origin` from another site are rejected.

## Images (Cloudflare R2)

Uploads accept JPEG, PNG and GIF (up to 20 MB and 40 megapixels). The admin generates 480, 960 and
1600 px wide versions (never wider than the original), as JPEG, or PNG when the image has
transparency, and sends them to R2. File names come from the content hash
(`works/3f9c1a2b-960.jpg`), so they never change and are served with a one-year `immutable` cache.
The database only keeps the reference (`works.cover`, JSONB); URLs are built from `IMAGES_URL`.

R2 setup (once):

1. In the Cloudflare dashboard, create an R2 bucket (e.g. `website-images`).
2. In **Settings → Custom Domains**, connect a subdomain (e.g. `img.felipecoletti.com`). It serves
   the public files through Cloudflare's CDN: that's `IMAGES_URL`.
3. In **R2 → Manage API tokens**, create a token with *Object Read & Write* on that bucket only.
   It gives you the Access Key ID and the Secret Access Key.

Without the `R2_*` variables the admin still works; only image uploads are disabled.

An existing database needs the new column once:

```sql
ALTER TABLE works ADD COLUMN IF NOT EXISTS cover JSONB;
```

## Configuration

In `server/.env` (the same file as the site; none of this goes to production except `IMAGES_URL`):

```bash
# Generate with: go run ./cmd/admin hash-password
ADMIN_PASSWORD_HASH=pbkdf2-sha256:600000:...

R2_ACCOUNT_ID=...            # Cloudflare account ID
R2_ACCESS_KEY_ID=...
R2_SECRET_ACCESS_KEY=...
R2_BUCKET=website-images
IMAGES_URL=https://img.felipecoletti.com

# Optional
ADMIN_PORT=8081              # default 8081
ADMIN_DIR=../admin           # default ../admin
R2_ENDPOINT=...              # another S3-compatible service (default: the account's R2 endpoint)
```

The `DB_*` variables point to the database the admin edits. To edit the production database
without exposing it to the internet, use an SSH tunnel (`ssh -L 5433:localhost:5432 your-server`)
and set `DB_HOST=127.0.0.1` and `DB_PORT=5433`.

## Running

```bash
cd server && go run ./cmd/admin   # http://127.0.0.1:8081
```

## API

Every route requires a session, except `POST /api/login`.

| Method and route              | Description                                             |
| ----------------------------- | ------------------------------------------------------- |
| `POST /api/login`             | `{ password }` → creates the session                    |
| `POST /api/logout`            | Ends the session                                        |
| `GET /api/session`            | 204 with a valid session, 401 without                   |
| `GET /api/works`              | All projects, including drafts and scheduled ones       |
| `POST /api/works`             | `{ title, content, isPublished, publishedAt }` → create |
| `GET /api/works/:id`          | One project                                             |
| `PUT /api/works/:id`          | Same body as POST → update                              |
| `DELETE /api/works/:id`       | Delete                                                  |
| `POST /api/works/:id/cover`   | `multipart/form-data` upload, field `file`              |
| `DELETE /api/works/:id/cover` | Unlinks the cover (the files stay in storage)           |

Published without `publishedAt` means "published now"; a future date schedules the publication.

The public API returns `cover` on projects as `null` or `{ src, srcset }`.
