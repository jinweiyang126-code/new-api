# MioRouter 五类表达式计费 — 改动清单与确认稿

> 状态：**一期编码中**（渠道 + Berry 任务适配 + OtherRatios 秒/分辨率）。任务侧完整表达式引擎仍待后续。  
> 背景：支持截图中的五类定价配置——秒×分辨率、纯按秒、按次/张数、token、峰谷。  
> 对照基准：当前 UnionMeta fork（非整包合官方插件主线）。  
> 文档日期：2026-12-02

---

## 0. 确认进度（逐步勾选）

| 序号 | 你要决定的事（大白话） | 状态 |
|------|------------------------|------|
| Q1 | 这五类计价我们是不是都要做？ | ✅ 同意，五类都要支持 |
| Q2 | 目标五类都要；先 Berry 跑通；**同一套能力可配其它模型** | ✅ 已确认 |
| Q3 | 计费变量写法：简单版还是官方同款 `u()`？ | ✅ **简单版** |
| Q4 | 峰谷范围 | ✅ **仅 MioRouter 的 deepseek 文字模型**；视频/其它不做峰谷 |
| Q5 | 按次按钮 + 按张计费 | ✅ **日常继续「按次」按钮；也要支持按张计费（张数乘数/表达式）** |
| Q6 | 新建 MioRouter 渠道，还是 OpenAI 上分流？ | ✅ **新建 MioRouter 渠道** |
| — | 以上定完后，再说「开始改代码」 | ✅ 已开工 |

### 一期落地进度

| ID | 内容 | 状态 |
|----|------|------|
| B1–B4 | `ChannelTypeMioRouter=62` + `relay/channel/task/miorouter` vendor generation | ✅ |
| 计费 OtherRatios | `EstimateBilling` → `seconds` × `size`(480p=1 / 720p=2) + 可选 `image_count` | ✅ |
| D1 | 体验中心分辨率含 480p；Berry 时长 1/5/8 | ✅ |
| A1–A5 | 任务侧简单 env：`seconds`/`duration`/`resolution`/`image_count`；结果按 **USD**；与 OtherRatios 防双计 | ✅ |
| C1–C2 | 表达式编辑器变量说明 + Task/video 预设 + DeepSeek 峰谷预设 + 任务估费预览 | ✅ |
| C3–C4 / E2 | 保存强校验细化、真机联调对账 | ⏳ 运维联调 |

### Q2 大白话（你问的「什么意思」）

- **目标**：五种计价最终都要能配、能正确扣费（你已同意）。  
- **干活顺序**：  
  1. 先打通 **Berry**（能生成 + 按秒/分辨率计费）  
  2. 做成 **同一套可复用能力**（适配路径 + 简单版变量 + 按次/按张 + 对话 token/deepseek 峰谷），用来配置其它 MioRouter 模型——不是只服务 Berry 一个。

### Q5 补充：多张图怎么办？

- **一张图 / 一次任务固定价**：用「按次」填一个数即可（推荐）。  
- **一张请求里生成多张、要按张数加钱**：只填「按次」一个数不够，需要：  
  - 表达式或按次单价 × `image_count`（张数），或  
  - 渠道把张数写入计费乘数  

所以 Q5 推荐仍是：**默认用「按次」按钮**；遇到「按张数计价」的模型，再对该模型用表达式/`image_count`（属于类型 3 的增强，不是否定按次按钮）。

---

## 1. 目标：五类配置

| # | 类型 | 截图典型 | 表达式要能表达（示意） |
|---|------|----------|------------------------|
| 1 | 秒 × 分辨率 | Berry 480p `$0.015/s`、720p `$0.03/s` | `seconds * (resolution=="720p" ? 0.03 : 0.015)` |
| 2 | 纯按秒 | 仅 `$x/Seconds` 或先取单档 | `seconds * 单价` |
| 3 | 按次 / 张数 | Zimage、Faces_swap、Completed Tasks | `fixed(价)` 或 `image_count * 价` |
| 4 | Token | Papaya、Quenepa3.8、deepseek | `p * 输入$/M + c * 输出$/M` |
| 5 | 峰谷 | deepseek Peak/Off-Peak | 按 `hour(tz)` 选高峰价/低谷价 |

说明：`$a ~ $b` 区间本身不是语法；要靠分档变量或产品规则（取高/中/低）落成具体式子。

---

## 2. 现状（当前 fork）

| 类型 | 对话 / 同步 API | 异步任务（视频等） |
|------|-----------------|-------------------|
| 4 Token | ✅ 表达式已接（`p`/`c`/cache…） | 不适用 |
| 5 峰谷 | ✅ 已有 `hour`/`weekday` 等 | ❌ 任务不跑表达式 |
| 3 按次/张数 | ✅ 按次或对话侧表达式 | ✅ 主路径 `model_price`；多张看适配器 |
| 1 / 2 秒、秒×分辨率 | 基本不适用 | ❌ 无任务表达式；靠 OtherRatios，且 MioRouter 未适配 |

缺口集中：**异步任务执行「带用量变量」的表达式（或等价正确计费）+ MioRouter 协议适配。**

已知事实（联调结论，供对照）：

- Berry **不是** OpenAI `/v1/videos`；正确路径形如  
  `POST /vendors/mtree/Berry0.2_i2v_lora/v1/generation`，body 为 `input.payload`。
- 体验中心能选到 ≠ 能生成；OpenAI 渠道走 Sora 适配器会打到错误上游路径 → `resource_not_found`。
- 模型元信息加 `openai-video` 只影响列表/端点展示。

---

## 3. 改动清单

### A. 计费引擎 / 任务接入（核心）

| ID | 内容 | 预估影响 |
|----|------|----------|
| A1 | 任务预扣支持 `tiered_expr`（与纯按次互斥） | `relay/helper/price.go`、`relay/relay_task.go` |
| A2 | 注入用量：`seconds`/`duration`、`resolution`、`image_count` 等 | `pkg/billingexpr/*`、各任务 `EstimateBilling` |
| A3 | 结算 / 补差 / 退款与预扣同一套求值 | `service/task_billing.go`、BillingContext / Snapshot |
| A4 | 防双计：表达式已含秒时不再乘 `OtherRatios.seconds` | `relay/relay_task.go` |
| A5 | 单位分离：任务表达式=美元；对话仍 $/1M；保存校验防混用 | `pkg/billingexpr`、保存校验 |

覆盖：类型 **1、2、3（任务侧）、5（若任务也要峰谷）**。

### B. MioRouter / 渠道适配（1、2 的前提）

| ID | 内容 | 预估影响 |
|----|------|----------|
| B1 | vendor generation 任务适配（提交） | 新建如 `relay/channel/task/miorouter/` |
| B2 | `duration`→seconds、`resolution`→档位；体验中心字段映射 | 适配器 + 体验中心 |
| B3 | 注册渠道类型或按模型选择适配器（勿误伤 Sora） | `relay/relay_adaptor.go`、`constant/channel.go` 等 |
| B4 | 轮询 / 取结果 / 错误映射 | 适配器 + 体验错误展示 |

### C. 管理端配置 / 校验

| ID | 内容 | 预估影响 |
|----|------|----------|
| C1 | 任务变量说明（seconds / resolution / count） | 定价表达式编辑器相关前端 |
| C2 | 预设：按秒、秒×分辨率、按次、峰谷（对话峰谷可复用现有夜间模板思路） | 前端 presets |
| C3 | 保存校验：视频勿纯 `p/c`；对话勿无意义 `seconds` | 前端 ± 后端 |
| C4 | 预览：样例 5s、720p 估费 | 定价预览 |

类型 **4、5（对话）** 多数字段为 C2/C3 增强。

### D. 体验中心 / 展示

| ID | 内容 |
|----|------|
| D1 | 分辨率选项含 **480p**（与 Berry 文档一致） |
| D2 | 估费与表达式/按次一致 |
| D3 | 图生必填图；时长与模型约束（如 1/5/8）对齐 |

### E. 测试与文档

| ID | 内容 |
|----|------|
| E1 | 单测：五类求值；任务预扣/结算/退款；双计防护 |
| E2 | 联调：Berry 480p/720p × 1/5/8 对账 |
| E3 | 运维说明：哪类模型用哪类式子；与「仅按次」互斥 |

---

## 4. 五类 → 必须改动的映射

| 类型 | 对话侧 | 任务侧必须 |
|------|--------|------------|
| 4 Token | 已有；可选加强模板/文档 | — |
| 5 峰谷 | 已有 `hour`；补模板与时区说明 | 若视频也要峰谷 → A1–A5 |
| 3 按次/张数 | 已有按次；表达式可选 | 多张 → A2 `image_count`；否则可维持 `model_price` |
| 2 纯按秒 | — | **A + B** |
| 1 秒×分辨率 | — | **A + B**（含 resolution） |

---

## 5. 一期建议范围

**建议纳入一期**

- A1–A5（任务表达式最小集：`seconds`、`resolution`、按次 fixed）
- B1–B4（至少一个 MioRouter 视频模型跑通，优先 `Berry0.2_i2v_lora`）
- C 校验 / 模板 / 预览
- E 测试与简短说明

**建议二期或不做（本期）**

- 整包合官方 `pluginkit` / 官方全套 `u()`
- 一次配齐全部 mtree 模型
- 任务侧峰谷（截图峰谷主要在 deepseek **token**，对话侧优先即可）

---

## 6. 明确不动（降风险）

- 不改默认「OpenAI 渠道 → 全体 Sora 适配」的全局行为（仅新路径或新渠道类型）
- 不改变「未开表达式、纯 `model_price`」的现有任务计费语义
- 本期不做整仓 merge 官方 rc.52+ / main

---

## 7. 待你拍板的决策点

### 7.1 任务变量形态

- **方案 α**：简易环境变量 `seconds` / `resolution` / `image_count`（实现快，与官方 `u()` 不完全同构）
- **方案 β**：对齐官方 `u("key")` 形态（更利于以后合插件，一期工作量更大）

> 确认：☑ **α 简单版**　□ β

### 7.2 峰谷范围

- 视频任务：**不做**峰谷
- 对话：**仅 MioRouter 的 deepseek 文字模型**需要忙时/闲时；其它模型不做峰谷

> 确认：☑ 按上（deepseek 文字峰谷 only）

### 7.3 按次 / 张数策略（Q5）

- **日常**：继续用「按次」按钮填固定单价。  
- **按张计费**：同一套能力支持张数（如 `image_count`）：总额 ≈ 单价 × 张数（或表达式）；不是取消按次按钮。  
- **按秒 / 分辨率 / deepseek 峰谷**：用表达式或对应变量，不强迫所有模型都写表达式。

> 确认：☑ 按上

### 7.4 渠道形态

- **新建 MioRouter（或 Vendor）渠道类型** + 独立任务适配器（隔离好、推荐）
- **仍用 OpenAI 渠道**，按模型名/前缀分流到 MioRouter 适配器（改动面易误伤）

> 确认：☑ **新建 MioRouter 渠道**

---

## 8. 风险摘要

| 风险 | 级别 | 缓解 |
|------|------|------|
| 预扣 / 结算 / 退款不一致 | 高 | A3 同期交付 |
| 表达式 × OtherRatios 双计 | 高 | A4 + 单测 |
| $/1M 与任务美元混用 | 高 | A5 |
| MioRouter 协议细节 | 中 | B 真机联调 |
| 误伤现有按次 / Sora 视频 | 中 | 仅新分支；§6 不动边界 |

相对「整包合官方」或「无适配器先全站接表达式」：本期专项改造风险为 **中等偏低～中等**（视是否做满 A+B）。

---

## 9. 请你这样回复（复制填空即可）

不用看懂全部技术细节。直接回类似下面一段：

```text
Q1：同意五类都要做
Q2：同意第一期先做 Berry + 按秒/分辨率
Q3：选 简单版 / 官方u()
Q4：选 视频不做峰谷 / 视频也要峰谷
Q5：选 继续主推按次 / 新模型都改表达式
Q6：选 新建MioRouter渠道 / 仍用OpenAI渠道分流
```

推荐默认（省事、风险较低）：

```text
Q1：同意
Q2：同意
Q3：简单版
Q4：视频不做峰谷
Q5：继续主推按次
Q6：新建MioRouter渠道
```

你回完这 6 句后，我再改文档勾选状态；你再说「开始改代码」我才动代码。

---

## 10. 相关材料

- mtree API 摘要（Text/Image/Video）：`docs/testing/miorouter-mtree-api-summary.md`
- 定价导入草稿：`docs/testing/miorouter-mtree-pricing-import.json`
- 与官方差距：`docs/testing/upstream-gap-vs-official-rc52.md`
- Berry 文档要点：非 OpenAI；`/vendors/mtree/Berry0.2_i2v_lora/v1/generation`；`input.payload`（image/prompt/duration/resolution/loras）
