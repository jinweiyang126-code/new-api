# 官方有、本仓库还没有（对照 QuantumNous/new-api）

对照基准：

| 项 | 值 |
|----|----|
| 官方 | [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 最新发布 **v1.0.0-rc.52**（约 2026-11-27） |
| 本仓库 | `main` @ `2e524831`（`pre-m1-customer-workspace` 线 + UnionMeta 定制） |
| 方法 | 对照官方 Release 说明 + 本地是否存在 `pluginkit`/相关能力；非精确逐 commit cherry-pick 列表 |

结论：**官方自 rc.50 起进入「插件化」主线；本 fork 尚未合入该主线，差距主要在插件、广场排序、部分转发/计费修复与新模型。**

---

## 一、官方有、本地基本没有（核心缺口）

### 1. 插件体系（优先级最高 / 合并成本最高）

| 能力 | 官方 | 本地 |
|------|------|------|
| 提供商插件（厂商→渠道类型） | rc.50+ | 无 `pluginkit/`、无插件市场 |
| 请求处理插件（过滤/脱敏/参数覆盖/审核等） | rc.50+ | 无（仍可能是旧敏感词等配置路径） |
| 社区/官方插件市场、插件码安装、一键更新 | rc.50–52 | 无 |
| 请求插件作用域声明 + 管理员确认后自动覆盖新渠道/模型 | rc.52 | 无 |
| 提供商插件路由按渠道开关 | rc.52 | 无 |
| 独立模块 `pluginkit` 可被外部引用 | rc.52 | 无 |

升级注意（官方说明）：敏感词会迁成「请求过滤」实例；命中码从 500 改为 400 `request_rejected`。

### 2. 模型广场

| 能力 | 官方 | 本地 |
|------|------|------|
| 排序：推荐 / 请求最多 / Token 最多（默认推荐） | rc.52 | 未见对等前端排序 |
| 模型管理：手动顺序或按 1/7/30 天用量排序 | rc.52 | 未见对等 |

### 3. 转发 / 协议 / 错误语义

| 能力 | 官方 | 本地大致状态 |
|------|------|----------------|
| `/v1/responses` → Anthropic Messages（高级自定义/插件） | rc.52 | 需确认；无插件路径 |
| Claude `input_schema` 顶层 oneOf/anyOf/allOf 展平 | rc.52 | 未见同名修复提交 |
| 全部分组无该模型 → **404** `model_not_found` | rc.52 | 分发仍多见 **503** + `ModelNotFound` |
| 请求内容引起的本地错误：不重试、不自动禁用渠道 | rc.52 | 需对照 distributor/retry 逻辑 |
| Gemini 4 思考等级按模型映射 | rc.51–52 | 未见 |
| gpt-6.2-astra / gpt-6.2-sol 参数规则 | rc.52 | 未见 |

### 4. 计费细化

| 能力 | 官方 | 本地 |
|------|------|------|
| Gemini 音频 inlineData 缺 usage 按时长计（不当图片） | rc.52 | 未见 |
| Claude `thinking_tokens` → 推理 token | rc.52 | 未见 |
| 缓存价展示统一（GPT 30m/12h、Claude 5m/1h 等） | rc.52 | 有部分 cache 字段，展示是否对齐待验 |
| 图片张数按最终上游请求（batch_size / sampleCount / num_outputs） | rc.51 | 未见明确对齐 |
| 易支付 RSA 签名 | rc.51 | 本地 epay 依赖更旧（go.mod `v0.0.4` vs 官方 `v0.0.6`） |

### 5. 新模型 / 任务

| 能力 | 官方 | 本地 |
|------|------|------|
| doubao-seedream-5.5 | rc.52 | 仅见 seedream-5.0 相关，无 5.5 |
| 海螺 MiniMax-H3-Max | rc.52 | 无 |
| 可灵 kling-4.0 的 4:3 / 3:4 | rc.52 | 体验中心有通用比例，渠道侧 4.0 映射待确认 |
| 私有渠道任务媒体下载 / 100% 非终态继续轮询 / 图片任务插件参数 | rc.52 | 任务轮询有自研逻辑；插件参数不适用 |

### 6. 多节点 / 运行时

| 能力 | 官方 | 本地 |
|------|------|------|
| 设置/权限/插件/渠道等秒级跨节点同步 | rc.50–51 | 未作为正式能力合入（若单机可暂缓） |
| 余额更新仅主节点；系统任务保留天数 | rc.51 | 待确认 |
| rc.51：无 AVX CPU 上 SIGILL 崩溃修复（moego） | **强烈建议关注** | 若生产 CPU 无 AVX，官方 rc.50 有坑；本地未跟 moego 插件运行时 |
| Go 版本 | 官方 go.mod **1.26.10** | 本地 **1.25.1** |
| `HOST` 环境变量 | rc.51 | 待确认 |

---

## 二、本地有、官方没有（你们的差异化，合入时要保住）

合并官方时务必避免冲掉：

- UnionMeta 品牌 / 法务 / 落地页
- 体验中心（对话 / 图 / 视频）及视频时长约束、失败文案清洗
- BasicRouter 渠道与任务适配、价格同步
- `/api/pricing` 未定价过滤 + 体验选模交集
- 客户/工作区（customer workspace）相关
- 双域名 `PublicApiAddress`（www / api）
- ACR 本地构建与部署文档、线上测试清单等

---

## 三、建议合入优先级（不表示现在就做）

| 优先级 | 项 | 原因 |
|--------|----|------|
| P0 | 评估生产 CPU 是否需官方 JSON/运行时修复思路 | 稳定性 |
| P1 | 404 `model_not_found`、本地错误不误禁用渠道 | 减少 SDK 傻重试与渠道被打挂 |
| P1 | Gemini/Claude 计费小修复（音频时长、thinking_tokens） | 少扣/多扣风险 |
| P2 | 广场推荐/用量排序 | 产品体验 |
| P2 | 新模型映射（seedream 5.5、H3-Max、kling-4.0） | 可按需 cherry-pick |
| P3 | **整包插件体系（rc.50–52）** | 架构级，冲突面大，需单独立项 |

**不建议**：在未备份、未解冲突策略前，直接 `merge upstream/v1.0.0-rc.52` 进生产分支。

---

## 四、参考链接

- 官方 Releases：https://github.com/QuantumNous/new-api/releases
- rc.52：https://github.com/QuantumNous/new-api/releases/tag/v1.0.0-rc.52
- rc.51：https://github.com/QuantumNous/new-api/releases/tag/v1.0.0-rc.51
- rc.50：https://github.com/QuantumNous/new-api/releases/tag/v1.0.0-rc.50

文档生成日：2026-12-02（以当时官方 rc.52 与本地 `main` 为准；官方继续发版后请重对）。
