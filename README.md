# CPA Fast 0.4.0

为 [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) 的 Codex OAuth 路由提供 `-fast` 模型别名和只读诊断，不改客户端、不改上游回执。以 v8.1.30（原生 ABI 1、schema 16）为验证基线。

| 选择模型 | 上游模型 | 插件行为 |
| --- | --- | --- |
| `gpt-6.3-astra` | `gpt-6.3-astra` | 不改请求 |
| `gpt-6.3-astra-fast` | `gpt-6.3-astra` | 未显式提供 `service_tier` 时注入 `priority` |

仅允许 `gpt-6.1-terra`、`gpt-5.6-sol`、`gpt-6.2-astra`、`gpt-6.2-sol`、`gpt-6.3-astra`。按鉴权后选定的 Codex 目标模型精确匹配；白名单内仅对同名 `-fast` 别名自动注入，保留已有档位。其他 Codex 模型不注入，且移除客户端显式指定的 `priority`、`fast`、`ultrafast`。升级需同时删除旧的四个别名；不要再用后续 payload 规则强制提速。非 Codex 路由不变。优先档可能增加额度消耗，不保证加速。

## 安装与回滚

1. 在 [Actions](https://github.com/jiemo9527/cpa-fast/actions) 中只选择本仓库可信 `main` 分支的成功 `push` 构建，核对提交后下载目标平台产物。不要安装 PR 或陌生分支产物。解压后核对 `SHA256SUMS`，同包校验仅用于检查完整性，不证明来源。也可以自行编译。Linux 使用 glibc，建议在目标系统构建以匹配系统库。
2. 将 `cpa-fast.so` 放到插件目录的 `linux/amd64/` 或 `linux/arm64/`，Windows 则为 `windows/amd64/cpa-fast.dll`。确保诊断目录可写。
3. 备份 CPA 配置，将 [示例](config.example.yaml) 中需要的条目合并到现有 `oauth.model-alias.codex` 和 `plugins.configs`，保留原目录、插件和别名，勿重复声明 YAML 主键。示例包含五组，按账号能力选择，单独核对别名权限。`fork: true` 保留原模型。
4. 确认日志已注册 `cpa-fast` v0.4.0，刷新客户端模型列表。更新时先停用插件，更换动态库再启用，核对版本。别名由 CPA 发布，能看到别名不等于注入成功。
5. 卸载时切回原模型，撤下新增别名并停用插件，确认卸载后移除动态库。

## Fast 诊断

在同源 CPA 管理面板通过 HTTPS 登录并勾选记住密码，进入「Fast 诊断」。页面复用面板保存的登录态，不另设密钥输入框，不另存凭据。会话过期或未保存时回主面板登录。页面本身不含数据；`GET /v0/management/plugins/cpa-fast/events` 仍需管理鉴权。

- **实际出站**来自 `EffectiveServiceTier`，**上游返回**来自 `ResponseServiceTier`。不把 `default` 改写为 `priority`，不以速度推断结算档位。
- **速度对比**按过滤后的模型、账号、套餐分组，展示普通候选与 Priority 的中位 TPS 和样本量，双方至少各两条时显示相对差异。仅统计可识别的成功文本流，正文至少 64 tokens、生成窗口至少 1 秒，超过 200 TPS 的估值不计（保守阈值，不代表速度上限）。旧记录保留但不追认分类。流式钩子只暂存有限个请求 ID 和类型标记，不修改响应；无法分类的请求不参与统计。TPS =（输出 − 推理）÷（总耗时 − 首字耗时）。工具调用、缓冲和上下文均会影响结果，不是受控跑分。
- 记录时间、模型、账号短散列、套餐、档位、失败标记、用量和延迟。套餐优先取响应头，星号表示文件名推断。散列可关联请求，不等于匿名。不记录提示词、正文、密钥或邮箱。
- 日志 `/CLIProxyAPI/data/cpa-fast.jsonl`（Windows 当前盘根目录下同路径），请限制目录访问。约 1 MiB 轮转并保留一份旧文件，面板展示当前文件最近 200 条。写入失败会缺失诊断，不阻断请求。建议每个实例使用独立持久卷。

## 构建

Go 1.22+ 和目标平台 C 编译器，无第三方 Go 模块依赖。

```sh
export CGO_ENABLED=1
go test ./...
go vet ./...
mkdir -p dist
go build -trimpath -buildmode=c-shared -ldflags='-s -w' -o dist/cpa-fast.so .
```

Windows 需支持 cgo 的 MinGW 工具链，扩展名换为 `.dll`。只做逻辑测试可用 `CGO_ENABLED=0 go test ./...`。