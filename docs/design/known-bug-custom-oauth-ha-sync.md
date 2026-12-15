# 已知问题：自定义 OAuth 在 HA 多节点下内存不同步

状态：**open**（现象已确认；代码未改）  
日期：2026-12-14  
环境：Alphast 双 ECS + ALB（`alphast.ai`）  
相关能力：系统设置 → 自定义 OAuth（如 Google）

---

## 1. 问题

在双节点（或多副本）部署下，后台**新增 / 更新 / 启用**自定义 OAuth 后：

| 表现 | 说明 |
|------|------|
| 偶发无法发起登录 | 前端 `Failed to start … login`；后端 `Invalid parameters` |
| 登录按钮不稳定 | `/api/status` 的 custom provider 列表来自**本机内存**，不同节点可能不一致 |
| 双节点全量重启后恢复 | 各进程启动时从 DB `LoadCustomProviders()`，内存再次对齐 |

根因：custom OAuth 注册在**进程内** `oauth` registry。管理写接口落库后，只在**当前节点**调用 `RegisterOrUpdateCustomProvider`；对端节点内存不更新。ALB 将 authorize 请求打到未同步节点时，`GetProvider(slug) == nil`，直接参数错误。

内置 GitHub / Discord 等走系统配置，**不经过** custom registry，不受影响。

---

## 2. 临时规避

- 每次增改自定义 OAuth 后，**重启全部应用节点**（或等价地让每台都重新加载 DB 中的 providers）。
- 变更窗口内避免只热更新 / 只重启一侧。

---

## 3. 建议修复（待排期）

1. **写后全员 Reload**：Create / Update / Delete 成功后，通过 Redis pub/sub、内部广播 API 或现有配置热更新通道，让所有节点执行 `ReloadCustomProviders()`。
2. **读路径兜底**：`GetProvider` 内存 miss 时回查 DB 并注册，降低纯内存依赖。
3. **status 与 authorize 同源**：保证前端按钮列表与实际可发起登录的 provider 集合一致（优先共享源，而非仅本机 map）。

---

## 4. 相关代码

- `oauth/registry.go` — `GetProvider` / `RegisterOrUpdateCustomProvider` / `ReloadCustomProviders`
- `controller/custom_oauth.go` — 写库后仅本机注册
- `controller/oauth.go` — provider 缺失 → `MsgInvalidParams`
- `controller/misc.go` — status 使用 `GetEnabledCustomProviders()`
