# AiHub

面向 Windows 的统一 AI 模型入口，将 Magpie 的客户端接入与智能路由、Cursor BYOK 的 Cursor 协议适配能力组合在同一个桌面软件中。

当前为 **0.1.0 开发预览版**。Windows 桌面优先，保留跨平台源码。

## 使用

1. 完整解压 Windows x64 压缩包，运行 `Install-AiHub.cmd`，或直接启动 `AiHub.exe`。
2. 点击顶部 **接入助手**。填写 Cursor BYOK 对外 API 地址/密钥，或兼容模型服务的地址/密钥。
3. 读取模型列表，选择高能力模型、经济模型；保存后会创建 **AiHub Auto**（`group/aihub-auto`）。
4. 在 **Agents** 中接入 Codex、Antigravity 等受支持客户端，选择 AiHub Auto。
5. Cursor 桌面版：在 **Agents → Cursor 桌面版 → 配置 Cursor** 打开接入助手，启动随包适配器，再准备证书、连接 Cursor。**Cursor CLI 是独立入口**，不会配置桌面版。连接或断开可能重启 IDE，先保存工作。

打开接入助手只读取状态，不会自动启动适配器或修改证书。状态读取失败时，先点击“刷新状态”；准备证书和连接、断开操作均需确认后才会执行。

网关默认 `http://127.0.0.1:3435`，Cursor 引擎端口为 `3436`。
Cursor BYOK 既有模型池的默认地址为 `http://127.0.0.1:61702/byok`，需开启对外 API。
也可以直接在工作台添加模型供应商和路由组，不要求先安装 Cursor BYOK。
接入助手创建的是一组明确选择的路由规则；客户端版本和协议支持决定实际兼容性。

- 复杂任务：高能力模型。
- 简单任务、上下文压缩：经济模型。
- 任务分类：默认经济模型，也可单独选择。
- 使用工作台的 Usage 查看用量和路由结果。减少高价模型调用不等于保证减少 token 数，分类本身也有开销。

## 数据和系统要求

Windows 10/11 x64，需要 Microsoft Edge WebView2 Runtime。
默认配置在 `%USERPROFILE%\.config\aihub`，缓存在 `%USERPROFILE%\.cache\aihub`。
Cursor 引擎数据在配置目录的 `cursor` 子目录。与 Magpie、Cursor BYOK 的数据独立。
密钥保存在本机配置中，请勿分享数据目录。发行包仅包含程序和许可证。

## 构建

安装 Go 1.26.8+、Rust MSVC 工具链及 Visual Studio C++ Build Tools，运行：

```powershell
.\scripts\build-aihub-windows.ps1
```

输出 `dist/AiHub-windows-x64` 和版本化 zip。Go 模块路径保留原名以兼容内部导入。
命令行工具 `AiHub-cli.exe setup --discover` 可只读取模型列表；密钥使用环境变量 `AIHUB_BYOK_KEY`。
源码说明见 [AiHub 子系统](docs/subsystems/aihub.md)。

## 来源与许可

- [Magpie](https://github.com/Fengkejun/magpie)，基线 `39bd9de11d54fbe12ed2de97752339d3b2b0e6a0`，MIT。
- [Cursor BYOK](https://github.com/Fengkejun/cursor-byok)，基线 `52b81d5`，MIT。

保留原作者版权与第三方声明，见 `LICENSE`、`THIRD_PARTY_NOTICES`、`engines/cursor/LICENSE`。
