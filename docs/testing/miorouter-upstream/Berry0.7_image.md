# mtree/Berry0.7_image

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Berry0.7_image  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Generate, edit or combine images, with optional selected regions, color palettes and sequential images.

## Endpoints

- `POST /vendors/mtree/Berry0.7_image/v1/generation`
- `GET /vendors/mtree/Berry0.7_image/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Berry0.7_image/v1/generation/{task_id}`

Catalog ID: `mtree/Berry0.7_image`

## Official curl (Create)

```bash
curl -X POST "https://api.miorouter.com/vendors/mtree/Berry0.7_image/v1/generation" \
  -H "Authorization: Bearer $MIOROUTER_API_KEY" \
  -H "Content-Type: application/json" \
  --data '{
    "model": "mtree/Berry0.7_image",
    "input": {
      "payload": {
        "prompt": "A warm neighborhood coffee shop in autumn.",
        "size": "2K",
        "n": 1,
        "enable_sequential": false,
        "thinking_mode": true,
        "watermark": false,
        "disable_content_moderation": false
      }
    }
  }'
```

## Request fields (`input.payload`) — from page intro + curl

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `prompt` | string | **yes** | Non-empty; content after 5000 chars truncated |
| `size` | string | | Example **`"2K"`** (tier label, not `width`/`height`) |
| `n` | integer | | Example `1` |
| `enable_sequential` | boolean | | Example `false` |
| `thinking_mode` | boolean | | Example `true` |
| `watermark` | boolean | | |
| `disable_content_moderation` | boolean | | |

## Adapter note (vs Zimage)

Do **not** send `width`/`height`. Use Berry-specific `size` (e.g. `2K`) plus optional edit/region fields (see further docs scroll if needed).

## Sibling

- `Berry0.7_image_pro` — capture separately if payload differs
