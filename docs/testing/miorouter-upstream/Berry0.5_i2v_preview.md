# mtree/Berry0.5_i2v_preview

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Berry0.5_i2v_preview  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Create a **5- or 10-second** video from a first-frame image, with optional driving audio.

## Endpoints

- `POST /vendors/mtree/Berry0.5_i2v_preview/v1/generation`
- `GET /vendors/mtree/Berry0.5_i2v_preview/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Berry0.5_i2v_preview/v1/generation/{task_id}`

Catalog ID: `mtree/Berry0.5_i2v_preview`

## Official curl (Create)

```bash
curl -X POST "https://api.miorouter.com/vendors/mtree/Berry0.5_i2v_preview/v1/generation" \
  -H "Authorization: Bearer $MIOROUTER_API_KEY" \
  -H "Content-Type: application/json" \
  --data '{
    "model": "mtree/Berry0.5_i2v_preview",
    "input": {
      "payload": {
        "img_url": "https://example.com/landscape.png",
        "prompt": "Clouds move slowly over a quiet mountain lake.",
        "resolution": "720P",
        "duration": 5,
        "prompt_extend": true,
        "watermark": false,
        "disable_content_moderation": false
      }
    }
  }'
```

## Request fields (`input.payload`)

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `img_url` | string | **yes** | First-frame image. HTTP(S) or Base64 (JPEG/JPG/PNG). Max 20 MB; dims 240–8000 px. **Not `image`.** |
| `prompt` | string | | Motion / scene description |
| `negative_prompt` | string | | Up to 500 chars |
| `audio_url` | string | | Optional WAV/MP3 public URL, 3–30s, ≤15 MB |
| `resolution` | string | | `480P` / `720P` / `1080P` (uppercase P). Default `1080P` |
| `duration` | integer | | **5 or 10** seconds (per page intro) |
| `prompt_extend` | boolean | | Default `true` |
| `watermark` | boolean | | Default `false` |
| `seed` | integer | | 0–2147483647 |
| `disable_content_moderation` | boolean | | |

## Adapter note (vs Berry0.2)

Berry0.2 uses `image` + lowercase `480p`. This model uses **`img_url`** + **uppercase `720P`/`480P`/`1080P`**.
