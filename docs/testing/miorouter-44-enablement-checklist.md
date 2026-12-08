# MioRouter 44 模型 — 可开 / 慎开 / 先别开

> 依据：`miorouter-mtree-api-summary.md` + `miorouter-mtree-pricing-import.json` + 当前 fork 适配状态  
> 日期：2026-12-02（剩余能力已落地后更新）  
> 前提：渠道类型选 **MioRouter(62)**，Base `https://api.miorouter.com`，Key 有效

图例：

| 标记 | 含义 |
|------|------|
| ✅ 可开 | 协议模板有，建议配价后开放；优先联调 |
| ⚠️ 慎开 | 模板已有，但官方 curl 未逐页核对 / 体验中心入参可能不齐 |
| ⛔ 先别开 | 上游无/非本渠道协议，开了易失败或错扣 |

计费写法（配价时）：

- **Chat**：`model_ratio` + `completion_ratio`；deepseek 要峰谷则用表达式预设改系数  
- **按次**：填 `model_price`（JSON 里的数）  
- **按秒**：`model_price` = **每秒 USD**（JSON 中值），靠适配器乘 `seconds`；或写任务表达式  
- **视频秒×分辨率**：用官网档位表达式（已写入 import 的 `billing_expr`）；`model_price=0` 防双计  
  例 Berry0.2：`tier("Berry0.2_i2v_lora", seconds * (resolution == "720p" ? 0.03 : 0.015))`  
  含 2k/4k / `audio` 的式子见同文件或 `miorouter-mtree-video-billing-expr.json`
- **导入**：模型定价页 → **Import MioRouter pricing**，粘贴 `docs/testing/miorouter-mtree-pricing-import.json`（含 BillingMode/BillingExpr），再 Save

---

## ⛔ 先别开（3）

| Model | 原因 | 建议 |
|-------|------|------|
| `mtree/Papaya1.0_Max` | 上游下线，docs 404 | 渠道去掉勾选 |
| `bench/MockChat` | 本地 bench，非 MioRouter | 留测试组，别绑 MioRouter |
| `bench/MockVideo` | 同上 | 同上 |

---

## ✅ 可开（协议已齐，约 38）

### Chat（6）— token 计费

| Model | 建议配价（来自 import） | 备注 |
|-------|------------------------|------|
| `mtree/deepseek_v4.1_flash` | ratio `0.1125` / completion `4.0` | 峰谷：用 DeepSeek peak 预设再改系数；支持 thinking 透传 |
| `mtree/deepseek_v4_flash_0731` | `0.165` / `3.0` | 同上 |
| `mtree/Papaya1.0` | `0.075` / `3.0` | |
| `mtree/Quenepa_plus_character` | `0.1125` / `4.666…` | 仅 chat+messages |
| `mtree/Quenepa3.8_flash` | `0.0405` / `4.35…` | |
| `mtree/Quenepa3.8_max` | `0.6675` / `4.49…` | |

### Prompt 任务（2）— 按次

| Model | model_price | 备注 |
|-------|-------------|------|
| `mtree/Berry0.2_pro_prompt` | `0.001` | payload=`text`(+image) |
| `mtree/Zimage1.0_pro_prompt` | `0.001` | payload=`text` |

### 图 / 换脸 / 编辑（15）— 按次

| Model | model_price | 模板 |
|-------|-------------|------|
| `mtree/Zimage1.0_pro` | `0.00975` | 文生图 |
| `mtree/Zimage2.0_pro` | `0.015` | 文生图 |
| `mtree/Berry0.7_image` | `0.0225` | 文生图 |
| `mtree/Berry0.7_image_pro` | `0.05625` | 文生图 |
| `mtree/Faces_swap` | `0.00975` | `images[]` |
| `mtree/Head_swap` | `0.00975` | `images[]` |
| `mtree/Quenepa_image_2.0` | `0.02625` | 文生图 |
| `mtree/Quenepa_image_2.0_pro` | `0.05625` | 文生图 |
| `mtree/Quenepa_image_3.0` | `0.02475` | 文生图 |
| `mtree/Quenepa_image_3.0_pro` | `0.045375` | 文生图 |
| `mtree/Quenepa-Image-2.1-pro` | `0.03` | 文生图 |
| `mtree/Quenepa-Image-2.1-turbo` | `0.012` | 文生图 |
| `mtree/Quenepa_image_edit_pro` | `0.03225` | edit：`image`/`images`+prompt |
| `mtree/Quenepa_image_edit2.1_pro` | `0.03975` | 同上 |

### 视频（已分模板）

| Model | model_price（$/s 中值） | 配置要点 |
|-------|-------------------------|----------|
| `mtree/Berry0.2_i2v_lora` | `0.0225` 或表达式 0.015/0.03 | **首推联调**；图生必传图 |
| `mtree/Berry0.2_i2v_pro` | 同上 | 同构 i2v |
| `mtree/Berry0.5_i2v_preview` | `0.075` | 同构 `image` |
| `mtree/Berry0.6_i2v_flash` | `0.0375` | 同构 `image` |
| `mtree/Berry0.7_i2v` | `0.09375` | **`media[]` + `720P`/`1080P`** |
| `mtree/Berry0.7_i2v_pro` | `0.12375` | 同上 |
| `mtree/Berry0.7_r2v` | `0.09375` | `reference_images`/`reference_videos` |
| `mtree/Berry0.7_videoedit` | `0.09375` | metadata `video` + prompt |
| `mtree/Berry1.0` 及 SD/HD/FHD/Turbo 全档 | 见 import JSON | keyframe 或 reference；档位单价不同 |
| `mtree/Blueberry1.1` | `0.09375` | `media[]` + `1080P` |
| `mtree/Flashvsr` | `0.025875` | 需传 `video` URL（metadata） |
| `mtree/W_animate` | `0.061125` | 需 `image` + `video` |

> **第一批仍建议**：Chat 6 + Berry0.2_* 先联调；其余按批次放量。

---

## ⚠️ 慎开（体验 / 入参）

| 场景 | 原因 | 若要开 |
|------|------|--------|
| Flashvsr / W_animate / videoedit / r2v（体验中心） | 广场 UI 未必能传齐 video/reference | API/脚本可开 |
| Berry1.0 全档 | 同族契约已建模，官方 mtree curl 未逐页核对 | 先测 1 单对账 |
| Quenepa edit | edit 细字段可能不止 image+prompt | 小流量试 |

---

## 推荐上线批次

### 批次 A（最小可用，先收钱验证）
1. Chat 6 个（deepseek×2、Papaya、Quenepa×3）  
2. `Berry0.2_i2v_lora` + `Berry0.2_i2v_pro`  
3. 配价：Chat 用 ratio；Berry 用任务表达式（秒×480/720）

### 批次 B（按次图/文）
- `*_pro_prompt`、Zimage、Berry0.7_image*、Faces/Head_swap、Quenepa 文生图 + edit

### 批次 C（同构 / 专用模板视频）
- Berry0.5/0.6/0.7 i2v、Blueberry、Flashvsr、W_animate、r2v、videoedit、Berry1.0（确认入参能传齐）

---

## 开渠检查（每模型）

- [ ] 渠道类型 = MioRouter，不是 OpenAI  
- [ ] 模型 ID 大小写与文档一致（`mtree/...`）  
- [ ] 视频/图任务：端点含 `openai-video`（或你们体验中心实际过滤用的 meta）  
- [ ] 定价：按次 / 按秒 / 表达式三选一，**不要**「按次打包价」又叠表达式秒数（保存时有提示）  
- [ ] 可用 Import MioRouter pricing 批量灌价后再微调  
- [ ] 打 1 单：上游成功 + 日志额度与手工估算一致  
- [ ] 需要取消时：`DELETE /v1/videos/{task_id}`（MioRouter 会删上游 generation 并退预扣）

---

## 相关文件

- API：`docs/testing/miorouter-mtree-api-summary.md`  
- 定价草稿：`docs/testing/miorouter-mtree-pricing-import.json`  
- 计费改造：`docs/testing/miorouter-expr-billing-change-plan.md`  
- Task payload：`relay/channel/task/miorouter/payload.go`  
- Chat：`relay/channel/miorouter/adaptor.go`  
