# mtree/Berry0.7_videoedit

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Berry0.7_videoedit  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Edit one video using a text instruction and up to four reference images.

## Endpoints

- `POST /vendors/mtree/Berry0.7_videoedit/v1/generation`
- `GET /vendors/mtree/Berry0.7_videoedit/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Berry0.7_videoedit/v1/generation/{task_id}`

Catalog ID: `mtree/Berry0.7_videoedit`

## Official curl (Create)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Berry0.7_videoedit/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Berry0.7_videoedit",
  "input": {
    "payload": {
      "media": [
        {
          "type": "video",
          "url": "https://example.com/clip.mp4"
        }
      ],
      "prompt": "Make the scene warmer in color, keeping the motion unchanged.",
      "resolution": "720P"
    }
  }
}'
```

## Inputs and Limits (from docs)

- Exactly **one** video in `media[]` with `type: "video"`
- MP4/MOV, **2–10 seconds**, ≤100 MB, side length 240–4096 px
- Up to **four** reference images in `media[]`

## Notes

Do **not** send top-level `video` — that shape returns `invalid_parameter`.
