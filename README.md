# Collie

Collie 是本地优先的目标交付控制面。桌面端负责交互，独立 Go Kernel 保存权威状态。

## 开发

要求：Windows、Node.js 24、npm 11。仓库内 `.tools/go` 提供项目使用的 Go 工具链。

```powershell
npm install
npm run dev
```

生产构建：

```powershell
npm run build
```

验证：

```powershell
npm test
npm run typecheck
.\.tools\go\bin\go.exe test ./...
.\.tools\go\bin\go.exe vet ./...
```

桌面端默认在 `127.0.0.1:17400` 启动 Kernel，数据保存到 Electron 用户数据目录。可用以下环境变量覆盖：

- `COLLIE_KERNEL_URL`：桌面端连接地址。
- `COLLIE_KERNEL_PATH`：Kernel 可执行文件路径。
- `COLLIE_DATA_PATH`：SQLite 数据库路径。

关闭桌面窗口后，Kernel 默认继续运行。后续可在设置中选择退出桌面端时同时停止 Kernel。
