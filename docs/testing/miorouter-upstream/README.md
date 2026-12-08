# MioRouter upstream docs captures (mtree)

Captured from live Chrome session on 2026-12-03 for models that failed online smoke with `invalid_parameter`.

| File | Model | Root cause vs our adaptor guess |
|------|-------|----------------------------------|
| [Berry0.5_i2v_preview.md](./Berry0.5_i2v_preview.md) | `mtree/Berry0.5_i2v_preview` | Uses **`img_url`** + uppercase `480P/720P/1080P`; duration 5\|10 |
| [Berry0.6_i2v_flash.md](./Berry0.6_i2v_flash.md) | `mtree/Berry0.6_i2v_flash` | Uses **`img_url`**; resolution **720P\|1080P only**; duration 2–15; `audio`/`shot_type` |
| [Quenepa_image_2.0.md](./Quenepa_image_2.0.md) | `mtree/Quenepa_image_2.0` | Uses **`size: "1024*1024"`** + `n`, not width/height |
| [Quenepa_image_3.0.md](./Quenepa_image_3.0.md) | `mtree/Quenepa_image_3.0` | Refs in **`image`** (string\|array 1–3), not `images`; size `W*H`; agent rewrite 不可与图输入同用 |
| [Berry0.7_image.md](./Berry0.7_image.md) | `mtree/Berry0.7_image` | Uses **`size: "2K"`** + `thinking_mode` / `enable_sequential` |
| [Faces_swap.md](./Faces_swap.md) | `mtree/Faces_swap` | Uses **`image` + `face_image`** (+ optional `seed`); not `prompt`/`images[]` |
| [Head_swap.md](./Head_swap.md) | `mtree/Head_swap` | Uses **`image` + `head_image`** (+ optional `seed`) |
| [Berry0.7_r2v.md](./Berry0.7_r2v.md) | `mtree/Berry0.7_r2v` | Uses **`media[]`** (`reference_image`/`reference_video`) + prompt/duration/`1080P` |
| [Flashvsr.md](./Flashvsr.md) | `mtree/Flashvsr` | **`video` + `target_resolution` only** — no prompt |
| [Berry0.7_videoedit.md](./Berry0.7_videoedit.md) | `mtree/Berry0.7_videoedit` | Uses **`media[{type:video}]`** + prompt + `720P`；非顶层 `video` |
| [Berry1.0.md](./Berry1.0.md) | `mtree/Berry1.0` | Prompt + **`1080P`** + duration；勿用小写 `1080p` |

Base URL pattern:

`https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/{ModelId}`
