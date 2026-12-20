# 模型定价 CSV 使用说明（运营配置）

入口：**系统设置 → 计费与支付 → 模型定价 → 模型价格**

先点 **导出 CSV**，改完后用 **导入定价 CSV → 合并到编辑器 → 保存**。

---

## 一、导出 CSV 表头（共 14 列）

导出文件第一行固定为：

```text
model,model_price,model_ratio,completion_ratio,cache_ratio,create_cache_ratio,explicit_cache,explicit_cache_ratio,image_ratio,audio_ratio,audio_completion_ratio,billing_mode,billing_expr,notes
```

| 列名 | 含义 |
|------|------|
| `model` | 模型名称（主键） |
| `model_price` | 固定单价 / 按次价格 |
| `model_ratio` | 模型倍率 |
| `completion_ratio` | 补全倍率 |
| `cache_ratio` | 缓存命中倍率 |
| `create_cache_ratio` | 创建缓存倍率 |
| `explicit_cache` | 是否启用显式缓存。`1` 加入名单，`0` 移出名单 |
| `explicit_cache_ratio` | 显式缓存命中倍率 |
| `image_ratio` | 图像倍率 |
| `audio_ratio` | 音频输入倍率 |
| `audio_completion_ratio` | 音频补全倍率 |
| `billing_mode` | 计费模式 |
| `billing_expr` | 计费表达式 |
| `notes` | 备注 |

---

## 二、改价流程（按列说明）

通用规则：

- **空单元格 = 不改该字段**（保持线上/编辑器原值）。
- **填了内容 = 用新值覆盖**（需勾选「覆盖已有键」，导入后还要点 **保存**）。
- 不要把「不改」写成 `0`，除非你确实要把该字段改成 0。

| 列名 | 能否修改 | 怎么改 |
|------|----------|--------|
| `model` | **不要改已有行的名称** | 它是主键，用来匹配要改哪条模型。改名等于当成另一个模型；新增模型可新开一行并填新名称 |
| `model_price` | 可以 | 填数字，例如 `0.25`。按次/固定价模型改这一列；不改留空 |
| `model_ratio` | 可以 | 填数字倍率，例如 `15`。按 token 计费常用；不改留空 |
| `completion_ratio` | 可以 | 填数字，例如 `1` 或 `1.5`；不改留空 |
| `cache_ratio` | 可以 | 填数字；无缓存计费的模型一般留空 |
| `create_cache_ratio` | 可以 | 填数字；无创建缓存场景一般留空 |
| `explicit_cache` | 可以 | 填 `1` 打开该模型显式缓存，填 `0` 关闭；不改留空 |
| `explicit_cache_ratio` | 可以 | 填数字；打开显式缓存的模型需要同时有该倍率和写入倍率 |
| `image_ratio` | 可以 | 填数字；非图像相关模型一般留空 |
| `audio_ratio` | 可以 | 填数字；非音频相关模型一般留空 |
| `audio_completion_ratio` | 可以 | 填数字；非音频补全场景一般留空 |
| `billing_mode` | 可以 | 填模式文本。视频阶梯表达式计费填 `tiered_expr`；改回普通价可按业务要求清空或改回对应模式（留空则不改） |
| `billing_expr` | 可以 | 填完整表达式文本。**内容含逗号时，整格必须用英文双引号包起来**；引号内的 `"` 写成两个 `""`。不改留空 |
| `notes` | 可以 | 填备注说明，仅方便运营查看，**不参与计费**；不改留空 |

### 改价示例

**只改固定价（其它列留空）：**

```csv
model,model_price,model_ratio,completion_ratio,cache_ratio,create_cache_ratio,image_ratio,audio_ratio,audio_completion_ratio,billing_mode,billing_expr,notes
happywan,0.25,,,,,,,,,,
```

**只改倍率：**

```csv
model,model_price,model_ratio,completion_ratio,cache_ratio,create_cache_ratio,image_ratio,audio_ratio,audio_completion_ratio,billing_mode,billing_expr,notes
gpt-4o,,15,1,,,,,,,,
```

**改视频阶梯表达式（`billing_expr` 有逗号时加引号）：**

```csv
model,model_price,model_ratio,completion_ratio,cache_ratio,create_cache_ratio,image_ratio,audio_ratio,audio_completion_ratio,billing_mode,billing_expr,notes
happywan,,,,,,,,,tiered_expr,"你的表达式,可含逗号",官方价
```

### 操作顺序

1. **导出 CSV** → 找到目标 `model` 行  
2. 按上表改对应列（其它列留空）  
3. **导入定价 CSV** → **合并到编辑器** → 核对 → **保存**

任务完成后是否按实际用量改账，见 [任务完成时回算：按次价 `model_price` 要不要改账](task-billing-true-up-zh.md)。一次一口价保持预扣；视频按秒或按秒乘分辨率配任务表达式，完成时按表达式回算。
