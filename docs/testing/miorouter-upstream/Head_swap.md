# mtree/Head_swap

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Head_swap  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Replace a head in a target image using a reference head image.

## Endpoints

- `POST /vendors/mtree/Head_swap/v1/generation`
- `GET /vendors/mtree/Head_swap/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Head_swap/v1/generation/{task_id}`

Catalog ID: `mtree/Head_swap`

## Official curl (Create)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Head_swap/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Head_swap",
  "input": {
    "payload": {
      "image": "https://example.com/target.png",
      "head_image": "https://example.com/reference-head.png",
      "seed": 42
    }
  }
}'
```

## Request fields (`input.payload`)

| Field | Required | Notes |
|-------|----------|-------|
| `image` | yes | Target image URL |
| `head_image` | yes | Reference head image URL |
| `seed` | no | Integer seed |

Same shape as Faces_swap but reference field is **`head_image`** (not `face_image`).
