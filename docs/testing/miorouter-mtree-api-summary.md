# MioRouter mtree 模型 API 摘要（44 模型补全）

> 来源：渠道勾选截图 + 本机已登录 Chrome 文档  
> `https://miorouter.com/guides/providers/mtree/en/docs/models/mtree/*`  
> 抓取日期：2026-12-02  
> 配套定价：`docs/testing/miorouter-mtree-pricing-import.json`

---

## 0. 44 模型总清单（与渠道「已选 44」对齐）

| # | Model ID | 渠道状态 | 文档类别 | 协议 |
|---|----------|----------|----------|------|
| 1 | `bench/MockChat` | 现有 | （非 mtree 文档） | 本地 bench chat |
| 2 | `bench/MockVideo` | 现有 | （非 mtree 文档） | 本地 bench video |
| 3 | `mtree/deepseek_v4.1_flash` | 现有 | Text | 同步 chat |
| 4 | `mtree/deepseek_v4_flash_0731` | 现有 | Text | 同步 chat |
| 5 | `mtree/Papaya1.0` | 现有 | Text | 同步 chat |
| 6 | `mtree/Papaya1.0_Max` | **已移除**（上游无此名，docs **404**） | Text* | 同步 chat（历史） |
| 7 | `mtree/Quenepa_plus_character` | 现有 | Text | 同步 chat |
| 8 | `mtree/Quenepa3.8_flash` | 现有 | Text | 同步 chat |
| 9 | `mtree/Quenepa3.8_max` | 现有 | Text | 同步 chat |
| 10 | `mtree/Berry0.2_pro_prompt` | 现有 | Text | 异步 generation |
| 11 | `mtree/Zimage1.0_pro_prompt` | 现有 | Text | 异步 generation |
| 12 | `mtree/Berry0.7_image` | 现有 | Image | 异步 generation |
| 13 | `mtree/Berry0.7_image_pro` | 现有 | Image | 异步 generation |
| 14 | `mtree/Faces_swap` | 现有 | Image | 异步 generation |
| 15 | `mtree/Head_swap` | 现有 | Image | 异步 generation |
| 16 | `mtree/Quenepa_image_2.0` | 现有 | Image | 异步 generation |
| 17 | `mtree/Quenepa_image_2.0_pro` | 现有 | Image | 异步 generation |
| 18 | `mtree/Quenepa_image_3.0` | 现有 | Image | 异步 generation |
| 19 | `mtree/Quenepa_image_3.0_pro` | 现有 | Image | 异步 generation |
| 20 | `mtree/Quenepa_image_edit_pro` | 现有 | Image | 异步 generation |
| 21 | `mtree/Quenepa_image_edit2.1_pro` | 现有 | Image | 异步 generation |
| 22 | `mtree/Quenepa-Image-2.1-pro` | 现有 | Image | 异步 generation |
| 23 | `mtree/Quenepa-Image-2.1-turbo` | 现有 | Image | 异步 generation |
| 24 | `mtree/Zimage1.0_pro` | 现有 | Image | 异步 generation |
| 25 | `mtree/Zimage2.0_pro` | 现有 | Image | 异步 generation |
| 26 | `mtree/Berry0.2_i2v_lora` | 现有 | Video | 异步 generation |
| 27 | `mtree/Berry0.2_i2v_pro` | 现有 | Video | 异步 generation |
| 28 | `mtree/Berry0.5_i2v_preview` | 现有 | Video | 异步 generation |
| 29 | `mtree/Berry0.6_i2v_flash` | 现有 | Video | 异步 generation |
| 30 | `mtree/Berry0.7_i2v` | 现有 | Video | 异步 generation |
| 31 | `mtree/Berry0.7_i2v_pro` | 现有 | Video | 异步 generation |
| 32 | `mtree/Berry0.7_r2v` | 现有 | Video | 异步 generation |
| 33 | `mtree/Berry0.7_videoedit` | 现有 | Video | 异步 generation |
| 34 | `mtree/Berry1.0` | 现有 | Video | 异步 generation |
| 35 | `mtree/Berry1.0_FHD` | 现有 | Video | 异步 generation |
| 36 | `mtree/Berry1.0_FHD_Turbo` | 现有 | Video | 异步 generation |
| 37 | `mtree/Berry1.0_HD` | 现有 | Video | 异步 generation |
| 38 | `mtree/Berry1.0_HD_Turbo` | 现有 | Video | 异步 generation |
| 39 | `mtree/Berry1.0_SD` | 现有 | Video | 异步 generation |
| 40 | `mtree/Berry1.0_SD_Turbo` | 现有 | Video | 异步 generation |
| 41 | `mtree/Berry1.0_Turbo` | 现有 | Video | 异步 generation |
| 42 | `mtree/Blueberry1.1` | 现有 | Video | 异步 generation |
| 43 | `mtree/Flashvsr` | 现有 | Video | 异步 generation |
| 44 | `mtree/W_animate` | 现有 | Video | 异步 generation |

说明：现有 43 + 已移除 1 = 44。`bench/*` 无 mtree 官方 docs；`Papaya1.0_Max` 上游已下线，文档页 404。

---

## 1. 通用约定

| 项 | 值 |
|----|-----|
| API Base | `https://api.miorouter.com` |
| Auth | `Authorization: Bearer $MIOROUTER_API_KEY` |
| Catalog ID | `mtree/<ModelName>`（大小写敏感） |
| Content-Type | `application/json` |

### 1.1 同步 Chat（OpenAI 兼容）

路径（按模型文档列出子集）：

- `POST /vendors/mtree/{id}/v1/chat/completions`
- `POST /vendors/mtree/{id}/v1/responses`（部分模型）
- `POST /vendors/mtree/{id}/v1/messages`（部分模型）

正文顶层字段；支持 JSON / SSE（`[DONE]` 结束）。

### 1.2 异步 Generation

```
POST   /vendors/mtree/{id}/v1/generation
GET    /vendors/mtree/{id}/v1/generation/{task_id}
DELETE /vendors/mtree/{id}/v1/generation/{task_id}
```

Envelope：

```json
{
  "model": "mtree/<ModelName>",
  "input": { "payload": { } }
}
```

通用响应：`code` / `message` / `request_id` / `output.task_id` / `output.task_status`  
（`PENDING` | `RUNNING` | `SUCCEEDED` | `FAILED` | `CANCELED`）；结果字段因模型而异。

标记说明：✅ 文档页已核对 · 🧩 同族推断（路径/payload 与样例同构，仅换 model id）

---

## 2. Text — 同步 Chat

### 2.1 `deepseek_v4_flash_0731` ✅

Endpoints：`chat/completions` + `responses` + `messages`

```json
{
  "model": "mtree/deepseek_v4_flash_0731",
  "messages": [{"role": "user", "content": "..."}],
  "max_tokens": 256,
  "stream": false
}
```

- Thinking：`medium` / `none`；冲突 → `HTTP 400 invalid_parameter`
- 有 cache read；无显式 cache 创建；峰谷价见定价草稿

### 2.2 `deepseek_v4.1_flash` ✅

同 2.1 三端点。示例含 `system` + `user`。支持 thinking / JSON / SSE / input-cache pricing。

### 2.3 `Papaya1.0` ✅

三端点。示例字段：`messages`, `top_p`, `max_tokens`, `reasoning_effort`（`"none"`）。Thinking 控制互斥。

### 2.4 `Papaya1.0_Max`（已移除）

上游不再返回；docs **404**。历史用法同 `Papaya1.0` chat。渠道勾选前应去掉或只当 mapping 旧键。

### 2.5 `Quenepa_plus_character` ✅

Endpoints：**仅** `chat/completions` + `messages`（文档未列 responses）

```json
{
  "model": "mtree/Quenepa_plus_character",
  "messages": [{"role": "user", "content": "Hello"}],
  "max_tokens": 256,
  "stream": false,
  "reasoning_effort": "none"
}
```

可选头：`x-miorouter-aca-version`（如 `261127`）。

### 2.6 `Quenepa3.8_flash` ✅ / `Quenepa3.8_max` ✅

三端点；示例同 deepseek 风格（`messages` + `max_tokens` + `stream`）。

---

## 3. Text — 异步 Prompt Generation

### 3.1 `Berry0.2_pro_prompt` ✅

图 + 文 → 生成 prompt 文本（`output.generated_prompt`，无媒体文件）。

```json
{
  "model": "mtree/Berry0.2_pro_prompt",
  "input": {
    "payload": {
      "text": "A person waves at the camera.",
      "image": "https://example.com/first-frame.png"
    }
  }
}
```

计费：按次（定价草稿 `0.001`）。

### 3.2 `Zimage1.0_pro_prompt` ✅

纯文 → prompt（非 Chat Completions）。

```json
{
  "model": "mtree/Zimage1.0_pro_prompt",
  "input": {
    "payload": { "text": "A cat playing in a sunny garden." }
  }
}
```

计费：按次（定价草稿 `0.001`）。

---

## 4. Image — 异步 Generation

共性：`POST/GET/DELETE .../v1/generation`；按次/按张计费见定价草稿。

### 4.1 `Zimage1.0_pro` ✅ / `Zimage2.0_pro` 🧩

文生图。`Zimage1.0_pro` 已核对：

```json
{
  "model": "mtree/Zimage1.0_pro",
  "input": {
    "payload": {
      "prompt": "A ceramic cup on a wooden table, soft daylight.",
      "width": 1024,
      "height": 1024,
      "seed": 42
    }
  }
}
```

`Zimage2.0_pro`：同构（换 model）；按次价不同。

### 4.2 `Faces_swap` / `Head_swap` ✅（2026-12-03 官网 curl）

完整摘录：`docs/testing/miorouter-upstream/Faces_swap.md`、`Head_swap.md`。

`Faces_swap`：

```json
{
  "model": "mtree/Faces_swap",
  "input": {
    "payload": {
      "image": "https://example.com/target.png",
      "face_image": "https://example.com/reference-face.png",
      "seed": 42
    }
  }
}
```

`Head_swap`：同构，参考图字段为 **`head_image`**（不是 `face_image`）。**不是** `prompt` + `images[]`（旧推断会导致 400）。

### 4.3 Quenepa 图像族 — `Quenepa_image_2.0` ✅（2026-12-03 官网 curl）

完整摘录：`docs/testing/miorouter-upstream/Quenepa_image_2.0.md`

```json
{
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
}
```

要点：用 **`size: "W*H"`**（不是 `width`/`height`）；`n`∈[1,6]；图生/合成最多 3 张参考图（URL 或 Base64，字段见上游页）。

| Model | 状态 |
|-------|------|
| `Quenepa_image_2.0` | ✅ curl 已存 |
| `Quenepa_image_2.0_pro` / `3.0` / `3.0_pro` / `Quenepa-Image-2.1-*` | 🧩 同族，待各页确认 |
| `Quenepa_image_edit_pro` / `edit2.1_pro` | 🧩 编辑字段待存 |

### 4.4 `Berry0.7_image` ✅ / `_pro` 🧩（2026-12-03 官网 curl）

完整摘录：`docs/testing/miorouter-upstream/Berry0.7_image.md`

```json
{
  "model": "mtree/Berry0.7_image",
  "input": {
    "payload": {
      "prompt": "A warm neighborhood coffee shop in autumn.",
      "size": "2K",
      "n": 1,
      "enable_sequential": false,
      "thinking_mode": true,
      "watermark": false,
      "disable_content_moderation": false
    }
  }
}
```

要点：`size` 为档位字符串（如 `"2K"`），**不要**发 Zimage 式 `width`/`height`。

---

## 5. Video — 异步 Generation

共性：`POST/GET/DELETE .../v1/generation`；多数按 **秒 × 分辨率**（定价草稿）。

### 5.1 Berry i2v 族

#### `Berry0.2_i2v_lora` ✅（一期主路径）

```json
{
  "model": "mtree/Berry0.2_i2v_lora",
  "input": {
    "payload": {
      "image": "https://example.com/first.png",
      "prompt": "A character walks through a forest.",
      "duration": 5,
      "resolution": "480p",
      "loras": []
    }
  }
}
```

#### `Berry0.2_i2v_pro` ✅

同 i2v；文档说明可选终帧图引导过渡。示例无 `loras`：

```json
{
  "model": "mtree/Berry0.2_i2v_pro",
  "input": {
    "payload": {
      "image": "https://example.com/first.png",
      "prompt": "The subject turns toward the camera.",
      "duration": 5,
      "resolution": "480p"
    }
  }
}
```

#### `Berry0.5_i2v_preview` ✅（2026-12-03 官网 curl）

完整摘录：`docs/testing/miorouter-upstream/Berry0.5_i2v_preview.md`  
**与 0.2 不同**：首帧字段为 **`img_url`**（不是 `image`）；分辨率 **`480P`/`720P`/`1080P`**（大写）；时长 **5 或 10**。

```json
{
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
}
```

#### `Berry0.6_i2v_flash` ✅（2026-12-03 官网 curl）

完整摘录：`docs/testing/miorouter-upstream/Berry0.6_i2v_flash.md`  
同样用 **`img_url`**；分辨率仅 **`720P`/`1080P`**；时长 **2–15**；另有 `audio` / `shot_type`。

```json
{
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
}
```

#### 其余 i2v

`Berry0.7_i2v` / `Berry0.7_i2v_pro`：走 **`media[]`**（`first_frame` / `last_frame` / `driving_audio` / `first_clip`）+ 大写分辨率 `720P`/`1080P`（默认 `1080P`）。

### 5.2 `Berry0.7_r2v` / `Berry0.7_videoedit` ✅ / 🧩

`Berry0.7_r2v` 官网 curl（2026-12-03）：`docs/testing/miorouter-upstream/Berry0.7_r2v.md`

| Model | 取向 | 适配器 payload |
|-------|------|----------------|
| `Berry0.7_r2v` | reference→video | **`media[]`**（`type: reference_image` / `reference_video`）+ prompt/duration/`1080P` |
| `Berry0.7_videoedit` | 视频编辑 | **`media[{type:video,url}]`** + prompt + `720P`（官网 2026-12-03；非顶层 `video`） |

旧推断的顶层 `reference_images[]` 会导致 `invalid_parameter`。

### 5.3 Berry1.0 分辨率档 🧩（适配器已分模板）

`Berry1.0` / `_SD` / `_HD` / `_FHD` 及对应 `_Turbo`：图/文生视频分档；generation；计费 USD/sec（档位单价不同，见定价草稿）。

payload 模式（二选一，不可混用）：

- **Keyframe**：`media[{type:"first_frame"|"last_frame", url}]` + prompt/duration/resolution  
  （**不要**把 `first_frame` 直接放在 `payload` 顶层；上游确认首帧最多 1 个）
- **Reference**：`reference_images` / `reference_videos` / `reference_audios` / `file` / `link`

```json
{
  "model": "mtree/Berry1.0",
  "input": {
    "payload": {
      "media": [{"type": "first_frame", "url": "https://example.com/first.png"}],
      "prompt": "...",
      "duration": 5,
      "resolution": "1080P"
    }
  }
}
```

### 5.4 `Blueberry1.1` ✅

首帧图 → 3–15s 视频。注意 **media 数组** + 分辨率写法 `1080P`：

```json
{
  "model": "mtree/Blueberry1.1",
  "input": {
    "payload": {
      "media": [
        {
          "type": "first_frame",
          "url": "https://example.com/first_frame.png"
        }
      ],
      "prompt": "Slow, gentle camera movement...",
      "resolution": "1080P"
    }
  }
}
```

限制摘要：仅 1 个 `first_frame`；JPEG/PNG/WEBP；≤20MB；边长 ≥300px；宽高比 1:2.5～2.5:1。

### 5.5 `Flashvsr` ✅（2026-12-03 官网 curl 复核）

完整摘录：`docs/testing/miorouter-upstream/Flashvsr.md`

视频超分（非文生视频）；payload **仅** `video` + `target_resolution`，**不要**转发 `prompt`：

```json
{
  "model": "mtree/Flashvsr",
  "input": {
    "payload": {
      "video": "https://example.com/source.mp4",
      "target_resolution": "1080p"
    }
  }
}
```

### 5.6 `W_animate` ✅

参考图 + 驱动视频（非纯文本）：

```json
{
  "model": "mtree/W_animate",
  "input": {
    "payload": {
      "image": "https://example.com/character.png",
      "video": "https://example.com/motion.mp4",
      "mode": "animate",
      "resolution": "480p"
    }
  }
}
```

---

## 6. bench（非 mtree docs）

| Model | 说明 |
|-------|------|
| `bench/MockChat` | 本地/联调用 mock chat，无 MioRouter vendor 文档 |
| `bench/MockVideo` | mock video；勿当上游正式 SKU |

---

## 7. 接入 new-api 对照

| 类别 | 路径 | 渠道 | 计费 |
|------|------|------|------|
| Chat（deepseek / Papaya / Quenepa 文本） | `/v1/chat/completions`（+ responses/messages） | MioRouter OpenAI 兼容 | token；deepseek 可峰谷 |
| Prompt 任务（Berry/Zimage `*_pro_prompt`） | `/v1/generation` | TaskAdaptor | 按次 |
| Image | `/v1/generation` | TaskAdaptor | 按次/按张 |
| Video i2v / Berry1.0 等 | `/v1/generation` | TaskAdaptor | `seconds` × 分辨率；`videoedit` 为 `(input_seconds+output_seconds)` × 分辨率 |
| Blueberry1.1 | `/v1/generation` + `media[]` | TaskAdaptor（payload 与 Berry i2v **不同**） | 秒/分辨率 |
| Flashvsr / W_animate | `/v1/generation`（video 输入） | TaskAdaptor | 秒档 |
| Papaya1.0_Max | — | **建议取消勾选** | — |
| bench/* | — | 仅测试 | — |

当前 fork 接入状态：

| 能力 | 状态 |
|------|------|
| Chat → `/vendors/{model}/v1/chat/completions`（+ responses / messages） | ✅ `relay/channel/miorouter` |
| Chat `x-miorouter-*` 头 + thinking/reasoning 字段透传 | ✅ |
| Generation 通用 envelope + 轮询（含 HTTP 202） | ✅ `relay/channel/task/miorouter` |
| DELETE `/v1/videos/:task_id` → 上游 `DELETE .../generation/{task_id}` + 退款 | ✅ |
| Berry0.2/0.5/0.6 i2v payload（`image`） | ✅ |
| Berry0.7 i2v `media[]` / r2v / videoedit / Berry1.0 keyframe·reference | ✅ 按 model id 分模板 |
| Blueberry1.1 `media[]` / Flashvsr / W_animate / Face·Head swap / 文生图·编辑 / `*_pro_prompt` | ✅ 按 model id 分模板 |
| 计费 seconds×分辨率 / 按次·按张 / 任务表达式 | ✅ 见 change-plan |
| 定价导入（粘贴 `miorouter-mtree-pricing-import.json`） | ✅ 模型定价页「Import MioRouter pricing」 |
| 表达式保存校验（task vs chat / 防双计提示） | ✅ |

---

## 8. 文档核对状态

| 状态 | 模型 |
|------|------|
| ✅ 已读 curl/端点 | deepseek×2, Papaya1.0, Quenepa_plus_character, Quenepa3.8_flash/max, Berry0.2_pro_prompt, Zimage1.0_pro_prompt, Zimage1.0_pro, Berry0.2_i2v_lora/pro, Blueberry1.1, Flashvsr, W_animate；Faces/Head_swap 预览确认 generation+images；**2026-12-03 补存** Berry0.5/0.6 i2v、Quenepa_image_2.0、Berry0.7_image → `docs/testing/miorouter-upstream/` |
| 🧩 同族推断 | Quenepa 图像其它档 / edit、Berry0.7_image_pro、Zimage2.0_pro；r2v/videoedit/Berry1.0 已按同族契约建模，待各页 curl 复核 |
| ⛔ 无文档/非上游 | Papaya1.0_Max(404)、bench/MockChat、bench/MockVideo |

若要对某 🧩 模型补「字段级」表，指定模型名即可继续读对应 docs 页。

---

## 9. 相关材料

- 计费改动清单：`docs/testing/miorouter-expr-billing-change-plan.md`
- 定价导入草稿：`docs/testing/miorouter-mtree-pricing-import.json`
- 任务适配器：`relay/channel/task/miorouter/adaptor.go`
