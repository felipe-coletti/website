# Admin

Panel to create and edit the site's content. It runs **only on your machine**, as a separate server (`server/cmd/admin`) with its own API. The production binary (`server/main.go`) has no write routes at all, so a bug or a leaked password can't change the site from the internet.

For now it covers projects: creating, editing, publishing or scheduling, deleting and uploading covers. The routes are in `server/admin/app.go`.

```bash
cd server && go run ./cmd/admin
```

The variables it reads are in `server/.env.example`. The password hash comes from `go run ./cmd/admin hash-password`.

## Security

- It listens only on `127.0.0.1`, so other machines can't reach it, not even on the local network. To edit the production database, use an SSH tunnel instead of exposing the database.
- There is a single password, kept only as a PBKDF2-SHA256 hash from the standard library, so the server keeps no dependency for it. Sessions live in memory: restarting the admin asks for the password again.
- The session cookie is `HttpOnly` and `SameSite=Strict`, without `Secure`, because the admin runs over plain HTTP on the loopback.
- Requests with another `Host` are rejected, against DNS rebinding (a site pointing its own domain at `127.0.0.1`). On write routes, an `Origin` from another site is rejected too.

## Images

Covers go to Cloudflare R2, served through its CDN from the bucket's public domain (`IMAGES_URL`). Without the R2 variables, the admin still works; only uploads are disabled.

- Each upload is resized to a few widths, never wider than the original, so the browser picks the smallest one that fits through `srcset`. JPEG for photos, PNG when the image has transparency.
- File names come from a hash of the content, so a URL never points to different bytes. That allows a one-year `immutable` cache.
- The database keeps only a reference (`works.cover`), not URLs, so the image domain can change without touching the data.
- Uploads to R2 are signed by a small AWS Signature V4 implementation (`server/storage`) instead of an S3 SDK. Its test compares the signatures with botocore's, the signer of the official AWS SDKs.
- WebP isn't accepted, because the standard library can't decode it.
- Removing a cover only unlinks it: the files stay in the bucket, since their URLs may still be cached.

A database created before covers existed needs the column once:

```sql
ALTER TABLE works ADD COLUMN IF NOT EXISTS cover JSONB;
```
