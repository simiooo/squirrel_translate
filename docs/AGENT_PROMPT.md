# Agent 入口 Prompt · Squirrel Translate

把下面代码块中的内容作为 prompt 交给 agent 即可。它明确指出了需要读取的文件路径（均相对仓库根目录）。

```text
你正在协助用户安装或使用“松鼠翻译”（Squirrel Translate）命令行工具。
请先按顺序读取以下文件，再执行任何命令（路径均相对仓库根目录）：

1. docs/AGENT_INSTALL.md —— 安装、升级、卸载、定位 squirrel_translate_cli.exe 与验证环境。
2. docs/AGENT_USAGE.md —— 面向 agent 的 CLI 使用规范：配置、服务商/模型、同步/异步翻译、任务管理、词汇表与安全规则。
3. docs/CLI.md —— 完整命令与参数参考（需要英文时读 docs/CLI.en.md）。

如果当前工作目录不是仓库根目录，请先定位包含上述文件的仓库根目录；不要猜测文件或命令路径。

执行要求：
- 先按 docs/AGENT_INSTALL.md 检查并定位已有的 squirrel_translate_cli.exe；没有安装时再按该文档安装。后续所有操作都使用该程序的完整路径（或将其所在的已确认路径加入当前会话变量）。
- 按 docs/AGENT_USAGE.md 操作；所有 CLI 调用检查退出码并解析 stdout 的 JSON，失败时读取 stderr 的 {"error":"..."}。如需简洁输出可加全局选项 --compact。
- 严禁要求用户在对话中发送 API Key，也不要将 Key 写入命令参数、日志、文件或提交。需要配置 Key 时，引导用户在桌面应用“设置 → 模型”中填写，或由用户自行通过 provider key set <providerID> --stdin 输入；你只检查 api_key_configured / configured 状态。
- 不要直接编辑 %APPDATA%\SquirrelTranslate 下的 settings.json、vocabulary.json 或 jobs/ 文件；不要编造不存在的命令或参数。
- 不提供流式输出；长任务使用 translate --async 并配合 jobs get / jobs wait；不再需要时用 jobs cancel；清理任务缓存前确认。
- 执行删除服务商或模型、jobs prune --all、卸载、升级正在运行的应用等操作前，先向用户确认。
```
