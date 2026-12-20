# 任务完成时回算：按次价 `model_price` 要不要改账

记录日期：2026-12-19

任务先按提交参数预扣，完成后再按上游实际用量差额结算，这一步叫回算。按次价要不要回算，取决于 `model_price` 实际表示什么。

## 结论

1. **真正的一次一口价，完成时保持预扣，不回算。**  
   `model_price` 的原意是每次调用收固定金额。图生一次、固定套餐这类，提交时就能定死价格。

2. **`model_price` 实际是单价，再乘秒数、分辨率、张数时，完成时按实际用量回算。**  
   预扣用的是请求里的预估用量。上游实际时长、分辨率、输入视频秒数如果变了，不改账就会多扣或少扣。

3. **视频按秒、按秒乘分辨率，配成任务表达式后按表达式回算。**  
   Excel 对客刊例价里的这类视频模型，应走 `billing_mode=tiered_expr`。完成时用实际上游用量重算表达式，不必再靠按次价回算。

## 怎么判断

| `model_price` 的用法 | 完成时 | 原因 |
|----------------------|--------|------|
| 每次任务固定价 | 不回算，保持预扣 | 用量变化不影响一口价 |
| 每秒单价，提交时再乘 `seconds` / 分辨率 | 应按实际秒数回算 | 预估秒数和实际上游秒数可能不同 |
| 每张单价，再乘张数 | 张数会变时按实际张数回算 | 预估张数和实际张数可能不同 |
| 已配任务表达式 | 按表达式 + 实际用量回算 | 表达式是这类计价的正式路径 |

## 当前平台行为

结算入口：`service/task_polling.go` 的 `settleTaskBillingOnComplete`。

- 任务表达式模式：允许适配器按实际用量回算。
- 普通按次价：默认跳过差额结算，保持预扣。
- HappyWan 例外：按实际视频秒数计费，即使走 `model_price` 也允许回算。公式是 `ModelPrice × 实际秒数 × 分辨率倍率 × 分组倍率`。HappyWan 官方按实际视频秒数收费，这条按次价兜底把 `model_price` 当成 480P 每秒单价，所以回算合理。正式配置仍优先用任务表达式。

适配器完成时是否回算：

| 渠道 | 任务表达式 | 按次价 `model_price` |
|------|------------|----------------------|
| HappyWan | 回算 | 回算（按秒单价 × 实际秒数 × 分辨率） |
| Ali | 回算（含 wan3 实际上游秒数/分辨率） | 不回算，保持预扣 |
| MioRouter | 回算 | 不回算，保持预扣 |
| BasicRouter 及其余默认任务适配器 | 保持预扣 | 保持预扣 |

因此：

- 固定一口价模型：按次价不回算，符合原意。
- HappyWan 若仍用按次价当每秒单价：会回算，避免预估秒数和实际秒数不一致。
- Ali / MioRouter 视频模型：应按任务表达式配置。停在 `model_price × 秒数` 时，完成时不回算，预估用量和实际用量不一致就会错账。

相关代码：

- `controller/relay.go`：写入任务计费上下文；HappyWan 非表达式路径把 `PerCallBilling` 设为 false，允许按次价回算。
- `relay/channel/task/happywan/adaptor.go`：表达式回算，以及按次价按实际秒数回算。
- `relay/channel/task/ali/adaptor.go`、`relay/channel/task/miorouter/adaptor.go`：只在任务表达式模式下回算。
- `relay/channel/task/taskcommon/helpers.go`：`BaseBilling.AdjustBillingOnComplete` 返回 0，保持预扣。

## 配价建议

- 一次一口价：只填 `model_price`。
- 视频按秒或按秒乘分辨率：配 `billing_mode=tiered_expr` 和 `billing_expr`，价格以 Excel 对客刊例价为准。
- HappyWan 的 `model_price` 仅作每秒单价兜底；正式价仍优先表达式。
