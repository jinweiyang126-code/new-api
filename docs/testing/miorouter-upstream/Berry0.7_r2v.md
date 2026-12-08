# mtree/Berry0.7_r2v

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Berry0.7_r2v  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Generate a video from ordered image and video references, with optional first-frame and per-item voice guidance.

Supply **1–5** `reference_image` / `reference_video` items in total (via `media[]`).

## Endpoints

- `POST /vendors/mtree/Berry0.7_r2v/v1/generation`
- `GET /vendors/mtree/Berry0.7_r2v/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Berry0.7_r2v/v1/generation/{task_id}`

Catalog ID: `mtree/Berry0.7_r2v`

## Official curl (Create)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Berry0.7_r2v/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Berry0.7_r2v",
  "input": {
    "payload": {
      "media": [
        {
          "type": "reference_image",
          "url": "https://example.com/landscape.png"
        }
      ],
      "prompt": "Create a gentle cinematic pan across the landscape in Image 1.",
      "resolution": "1080P",
      "duration": 5
    }
  }
}'
```

## Request fields (`input.payload`)

| Field | Required | Notes |
|-------|----------|-------|
| `media[]` | yes | Items with `type` + `url`; types include `reference_image`, `reference_video` (1–5 total) |
| `prompt` | yes | Text guidance |
| `resolution` | yes | Uppercase `720P` / `1080P` (docs example: `1080P`) |
| `duration` | yes | Seconds (example: `5`) |

**Not** top-level `reference_images` / `reference_videos` arrays — that shape causes `invalid_parameter`.
