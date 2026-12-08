# mtree/Berry1.0

> Source: https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/Berry1.0  
> Captured: 2026-12-03 from live MioRouter docs (Chrome).

## Summary

Generate video from a prompt, reference images/video/audio, documents, or first/last keyframes.

## Endpoints

- `POST /vendors/mtree/Berry1.0/v1/generation`
- `GET /vendors/mtree/Berry1.0/v1/generation/{task_id}`
- `DELETE /vendors/mtree/Berry1.0/v1/generation/{task_id}`

Catalog ID: `mtree/Berry1.0`

## Official curl (Create — text / prompt-only example)

```bash
curl -X POST \
"https://api.miorouter.com/vendors/mtree/Berry1.0/v1/generation" \
-H "Authorization: Bearer $MIOROUTER_API_KEY" \
-H "Content-Type: application/json" \
--data '{
  "model": "mtree/Berry1.0",
  "input": {
    "payload": {
      "prompt": "A quiet coastal landscape, slow camera movement.",
      "resolution": "1080P",
      "duration": 5,
      "disable_content_moderation": false
    }
  }
}'
```

## Notes

- Docs example uses **uppercase** `1080P` (not `1080p`).
- Keyframe mode: put frames in `media[]` as `{type:"first_frame"|"last_frame", url}` (max 1 first_frame); do **not** set top-level `payload.first_frame`.
- Reference mode: `reference_images` / `reference_videos` / `reference_audios` / `file` / `link`. Do not mix keyframe and reference.
