# mtree/Flashvsr

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Flashvsr  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Upscale an existing video to a selected output resolution. Does **not** generate a scene from a text prompt.

## Endpoints

- `POST /vendors/mtree/Flashvsr/v1/generation`
- `GET /vendors/mtree/Flashvsr/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Flashvsr/v1/generation/{task_id}`

Catalog ID: `mtree/Flashvsr`

## Official curl (Create)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Flashvsr/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Flashvsr",
  "input": {
    "payload": {
      "video": "https://example.com/source.mp4",
      "target_resolution": "1080p"
    }
  }
}'
```

## Request fields (`input.payload`)

| Field | Required | Notes |
|-------|----------|-------|
| `video` | yes | Source video URL |
| `target_resolution` | yes | e.g. `1080p` (lowercase in docs) |

Do **not** forward `prompt` — gateway may still require a dummy prompt for `/v1/videos`, but upstream payload must omit it.
