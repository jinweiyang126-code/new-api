# mtree/Quenepa_image_3.0

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Quenepa_image_3.0  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Generate images from text, or edit and combine up to **three** reference images.

## Endpoints

- `POST /vendors/mtree/Quenepa_image_3.0/v1/generation`
- `GET /vendors/mtree/Quenepa_image_3.0/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Quenepa_image_3.0/v1/generation/{task_id}`

Catalog ID: `mtree/Quenepa_image_3.0`

## Official curl (Create, text-to-image)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Quenepa_image_3.0/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Quenepa_image_3.0",
  "input": {
    "payload": {
      "prompt": "A ceramic cup on a wooden table in soft daylight.",
      "size": "1024*1024",
      "n": 1,
      "prompt_extend": true,
      "prompt_extend_mode": "direct",
      "enable_thinking": true,
      "watermark": false,
      "disable_content_moderation": false
    }
  }
}'
```

## Request fields (`input.payload`)

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `prompt` | string | **yes** | Non-empty |
| `image` | string \| array | | Ordered reference images, **1–3**. HTTP(S) URL or Base64. **Not** `images`. Omit for T2I. |
| `size` | string | | **`W*H`** e.g. `"1024*1024"` (asterisk). Not `WxH`. |
| `n` | integer | | Output count **1–6**, default 1 |
| `prompt_extend` | boolean | | |
| `prompt_extend_mode` | string | | e.g. `"direct"`; **agent rewriting cannot be combined with image inputs** |
| `enable_thinking` | boolean | | Only when `prompt_extend=true` |
| `watermark` | boolean | | |
| `disable_content_moderation` | boolean | | |
| `negative_prompt` | string | | |

## Image limits

- Formats: JPEG/JPG/PNG/BMP/TIFF/WEBP/GIF
- Recommended 384–2048 px per side; aspect ≤ 8:1; ≤ 10 MB

## Adapter note (UnionMeta)

Earlier adaptor sent `payload.images[]`, which upstream rejects with `invalid_parameter`. Correct field is **`payload.image`** (string or array).
