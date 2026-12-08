# mtree/Faces_swap

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Faces_swap  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Replace a face in a target image using a reference face image.

## Endpoints

- `POST /vendors/mtree/Faces_swap/v1/generation`
- `GET /vendors/mtree/Faces_swap/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Faces_swap/v1/generation/{task_id}`

Catalog ID: `mtree/Faces_swap`

## Official curl (Create)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Faces_swap/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Faces_swap",
  "input": {
    "payload": {
      "image": "https://example.com/target.png",
      "face_image": "https://example.com/reference-face.png",
      "seed": 42
    }
  }
}'
```

## Request fields (`input.payload`)

| Field | Required | Notes |
|-------|----------|-------|
| `image` | yes | Target image URL (face to replace) |
| `face_image` | yes | Reference face image URL |
| `seed` | no | Integer seed |

**Not** `prompt` + `images[]` — that shape causes `invalid_parameter` / 400.
