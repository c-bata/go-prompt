# go-prompt

本仓库基于 [c-bata/go-prompt](https://github.com/c-bata/go-prompt)。上游的补全、快捷键、历史和示例保持不变，见下方链接。这里只说明本仓库要增加的能力。

模块路径是 `github.com/chnsz/go-prompt`。调用方如果仍使用 `github.com/c-bata/go-prompt` 这个导入路径，需要在自己的 `go.mod` 里把该模块替换到本仓库。

## 新增能力

- `SetRaw` 会复制一份终端属性再改成原始模式。`Restore` 写回的是进入前提的模式，退出交互后终端仍然回显。
- `IsControlC`：用户按下 Ctrl+C、当前行被放弃时置为 `true`。补全回调处理完自己的状态后应把它置回 `false`。
- `IsNeedPrint`：Ctrl+C 换到新行，或 Ctrl+L 清屏后置为 `true`。调用方应重印自己的提示，然后把它置回 `false`。
- Windows 上 Ctrl+C 由系统报成 `SIGINT`。这里把它当成放弃当前行，而不是退出进程；退出交互仍使用 Ctrl+D。

## 上游文档

- [README](https://github.com/c-bata/go-prompt/blob/master/README.md)
- [自动补全](https://github.com/c-bata/go-prompt/blob/master/README.md#powerful-auto-completion)
- [选项](https://github.com/c-bata/go-prompt/blob/master/README.md#flexible-options)
- [键盘快捷键](https://github.com/c-bata/go-prompt/blob/master/README.md#keyboard-shortcuts)
- [历史](https://github.com/c-bata/go-prompt/blob/master/README.md#history)
- [多平台支持](https://github.com/c-bata/go-prompt/blob/master/README.md#multiple-platform-support)
- [GoDoc](https://pkg.go.dev/github.com/c-bata/go-prompt)
- [示例](https://github.com/c-bata/go-prompt/tree/master/_example)

本仓库的 [License](./LICENSE) 与上游相同，为 MIT。上游作者为 [c-bata](https://github.com/c-bata)。
