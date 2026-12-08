# mtree/Quenepa_image_2.0

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Quenepa_image_2.0  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Generate images from text, or edit and combine up to **three** reference images.

## Endpoints

- `POST /vendors/mtree/Quenepa_image_2.0/v1/generation`
- `GET /vendors/mtree/Quenepa_image_2.0/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Quenepa_image_2.0/v1/generation/{task_id}`

Catalog ID: `mtree/Quenepa_image_2.0`

## Official curl (Create)

```bash
curl -X POST "https://api.miorouter.com/vendors/mtree/Quenepa_image_2.0/v1/generation" \
  -H "Authorization: Bearer $MIOROUTER_API_KEY" \
  -H "Content-Type: application/json" \
  --data '{
    "model": "mtree/Quenepa_image_2.0",
    "input": {
      "payload": {
        "prompt": "A ceramic cup on a wooden table in soft daylight.",
        "size": "1024*1024",
        "n": 1,
        "prompt_extend": true,
        "watermark": false,
        "disable_content_moderation": false
      }
    }
  }'
```

## Request fields (`input.payload`) — from page intro + curl

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `prompt` | string | **yes** | Non-empty |
| `size` | string | | Format **`W*H`** e.g. `"1024*1024"`. **Not** separate `width`/`height`. |
| `n` | integer | | Output count **1–6** |
| `prompt_extend` | boolean | | |
| `watermark` | boolean | | |
| `disable_content_moderation` | boolean | | |
| (reference images) | | | Up to 3 refs for edit/combine — field names TBD on further scroll / sibling docs |

## Adapter note (vs Zimage)

Zimage uses `width`/`height` integers. Quenepa uses **`size: "1024*1024"`**. Sending `width`/`height` causes upstream `invalid_parameter`.

## Sibling models (same Image nav group)

Likely similar payload shape (confirm when capturing each page):

- `Quenepa_image_2.0_pro`
- `Quenepa_image_3.0` / `_pro`
- `Quenepa-Image-2.1-pro` / `-turbo` (hyphenated id)
