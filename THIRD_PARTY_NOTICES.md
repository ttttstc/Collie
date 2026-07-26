# 第三方软件声明

## MultiCA

- 上游仓库：<https://github.com/multica-ai/multica>
- 固定提交：`b0bae3f95ebe131079ae3f34e9cf39a62f69712e`
- 版权所有：© 2025 Multica, Inc.
- 使用范围：`server/pkg/agent` 的公开单 Agent Backend、Session、Claude/Codex 协议适配与子进程治理能力；外部 MultiCA REST/WebSocket 契约。
- 许可证：MultiCA 仓库根目录 `LICENSE` 中的修改版 Apache License 2.0；固定副本见 `third_party/multica/LICENSE`。
- 商业授权：项目负责人已确认 Collie 获得所需授权；分发时仍须保留上游许可证、版权和本声明。

Collie 对 MultiCA 的引用不代表 MultiCA 对 Collie 的背书。

## Gorilla WebSocket

- 上游仓库：<https://github.com/gorilla/websocket>
- 版本：`v1.5.3`
- 用途：连接 MultiCA WebSocket 实时事件接口。
- 许可证：BSD 2-Clause License。
