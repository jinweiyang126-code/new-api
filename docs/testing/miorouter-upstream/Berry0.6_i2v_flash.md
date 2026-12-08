# mtree/Berry0.6_i2v_flash

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Berry0.6_i2v_flash  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Animate a first-frame image into a **2–15 second** video, with optional audio and multi-shot generation.

## Endpoints

- `POST /vendors/mtree/Berry0.6_i2v_flash/v1/generation`
- `GET /vendors/mtree/Berry0.6_i2v_flash/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Berry0.6_i2v_flash/v1/generation/{task_id}`

Catalog ID: `mtree/Berry0.6_i2v_flash`

## Official curl (Create)

```bash
curl -X POST "https://api.miorouter.com/vendors/mtree/Berry0.6_i2v_flash/v1/generation" \
  -H "Authorization: Bearer $MIOROUTER_API_KEY" \
  -H "Content-Type: application/json" \
  --data '{
    "model": "mtree/Berry0.6_i2v_flash",
    "input": {
      "payload": {
        "img_url": "https://example.com/landscape.png",
        "prompt": "Clouds move slowly over a quiet mountain lake.",
        "resolution": "1080P",
        "duration": 5,
        "audio": true,
        "prompt_extend": true,
        "shot_type": "single",
        "disable_content_moderation": false
      }
    }
  }'
```

## Request fields (`input.payload`) — from page intro + curl

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `img_url` | string | **yes** | First-frame image. **Not `image`.** |
| `prompt` | string | | |
| `resolution` | string | | **`720P` or `1080P` only** (uppercase). Default `1080P`. No `480P`. |
| `duration` | integer | | **2–15** seconds |
| `audio` | boolean | | Example uses `true` |
| `prompt_extend` | boolean | | Example `true` |
| `shot_type` | string | | Example `"single"` |
| `disable_content_moderation` | boolean | | |

## Adapter note (vs Berry0.2)

Uses **`img_url`**, uppercase resolution, and **no 480p**. Sending `image` + `480p` causes upstream `invalid_parameter`.
