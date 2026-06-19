---
name: exif
description: >-
  EXIF Date Changer 项目开发准则与文件操作约束。在本仓库编写代码、设计功能或
  修改处理流程时使用；涉及文件 I/O、批量处理、目标文件夹输出、日志与错误处理、
  README 文档与 Git 提交推送时必须遵循。
---

# EXIF 项目准则

本文件记录项目 Owner 的开发准则。后续准则会在此追加。

## 文件操作（强制）

第一：绝不能删除任何文件，只能移动和复制操作。

### 对 Agent 的含义

- **禁止**对用户照片、视频或任意源/目标路径调用 `os.Remove`、`Delete`、`unlink` 等删除操作。
- **允许**的面向用户的文件操作：`复制`、`移动`（移动 = 复制到目标后删除源文件；若尚未实现移动，则只做复制，仍不得删除源文件）。
- 写入 EXIF / 文件时间时，优先**原地修改**或**写入目标副本**；不要为了“清理”而删除原文件。
- 若复制/写入中途失败，仅允许删除**本次操作产生的未完成临时文件**（例如复制失败时的不完整目标文件），不得删除用户原有的源文件或已存在的完整目标文件。
- 新增功能、重构或 Bug 修复前，先检查是否会引入删除行为；有疑虑时询问 Owner 或改用复制方案。

### 当前实现对照

| 操作 | 现状 |
|------|------|
| 指定目标文件夹 | 移动到目标路径（重命名或复制后删除源文件） |
| 原地修改 | 直接写入源文件，不删除 |
| 复制失败回滚 | 仅 `Remove` 本次未写完的目标文件 |

## 日志与错误处理（强制）

第二：每一次涉及文件的操作都必须记录日志；Go 代码中不许忽略 `error`，必须详细处理，并使用中文记录。

### 日志

- **每次文件操作**（扫描、读取元数据、复制、移动、写入 EXIF、修改文件时间、跳过等）都要通过 `internal/logger` 写日志。
- 日志内容使用**中文**，包含足够上下文：文件名（`filepath.Base`）、操作类型、关键参数（如目标字段、解析出的时间）。
- 按场景选用级别：
  - `Debug`：逐步处理细节（写入、复制、跳过原因等）
  - `Info`：阶段起止、汇总统计
  - `Warn`：可继续但能力受限（如 ExifTool 不可用）
  - `Error`：单文件或步骤失败
- 新增文件 I/O 路径时，对照 `internal/processor/processor.go` 现有写法保持一致。

### 错误处理

- **禁止**忽略 error：不得使用 `_ = err`、`_ , _ =` 吞掉错误（测试代码与关闭资源时的 documented cleanup 除外，且 cleanup 失败也应打日志）。
- 每个 error 必须**明确处理**：返回给调用方、`continue` 并计入失败、或包装为中文 `fmt.Errorf("…: %w", err)` 向上传递。
- 面向用户或日志的错误信息使用**中文**，说明「发生了什么 + 哪个文件 + 原因」。
- 批量处理时：单文件失败不应静默；记录 `logger.Error` 并写入汇总中的失败详情（参考 `appendErrorLine`）。
- 新增 Go 包时统一 import `github.com/jtyoui/exif/internal/logger`，不要引入无日志的静默失败路径。

### 示例

```go
// ✅ 记录操作 + 处理错误
logger.Debug("写入 %s，时间=%s，目标=%v", filepath.Base(path), when.Format(time.RFC3339), targets)
if err := writer.Apply(path, targets, when); err != nil {
    logger.Error("写入失败 %s: %v", filepath.Base(path), err)
    return fmt.Errorf("写入 %s 失败: %w", filepath.Base(path), err)
}

// ❌ 禁止
_ = copyFile(src, dst)
result, _ := doSomething()
```

## 文档与 Git（强制）

第三：对用户有用的功能要写入 README；Owner 确认完成后由 Agent 提交并推送。

### README

- 新增或变更**面向用户**的功能、行为、工作流、界面说明时，同步更新根目录 `README.md`。
- Bug 修复若改变用户可感知行为（例如「复制」改为「移动」），也在 README 对应章节说明，保持与实现一致。
- 仅内部重构、测试或开发者细节、且用户无感时，可不改 README。

### Git 提交与推送

Owner 表示当前任务**已完成**时（例如「ok」「可以了」「推送 git」「提交推送」等），Agent **主动**完成 git 提交并推送到远程，无需再等二次确认。

流程：

1. 并行执行 `git status`、`git diff`、`git log`，确认待提交变更与仓库 commit 风格。
2. 只暂存与本次任务相关的文件；勿提交 `.env`、密钥等敏感文件。
3. 用 HEREDOC 写 **1～2 句** commit message，说明「为什么」而非堆砌文件名。
4. `git commit`：**必须**触发 Owner 本地 **1Password** 应用，对本次提交的 SHA1 进行授权签名（SSH commit signing）。若 1Password 未弹出、用户未授权或 commit 因签名失败而中止，**不得**强行 `--no-gpg-sign` 绕过。
5. **推送前验签（强制）**：commit 成功后，对 `HEAD` 执行验签，例如 `git verify-commit HEAD`（或 `git log -1 --show-signature`），确认签名**合格**且与预期 commit SHA 一致后，才可 `git push`。
6. `git push`（当前分支已跟踪远程时直接 push；否则 `git push -u origin HEAD`）。
7. 向 Owner 简要总结：改了什么、commit SHA、签名是否通过、是否已推送成功。

**1Password 签名与推送（切记）**

- 推送前**必须**完成 1Password 对提交 SHA 的授权，且本地验签通过；任一环节失败则**停止推送**，向 Owner 说明原因并等待处理。
- **禁止**使用 `--no-gpg-sign`、`--no-verify`、跳过 hooks 等方式绕过签名或验签。
- Agent 无法代替 Owner 在 1Password 中点选授权；若需人工确认，明确告知 Owner 在 1Password 中批准后再继续验签与推送。

注意：Owner **未**表示完成前，不要主动 commit 或 push（除非 Owner 在当次消息里明确要求）。

## 追加准则

### 空文件夹清理（允许）

指定目标文件夹且文件移动成功后，可删除源路径下**已确认为空**的文件夹（自深至浅）；**禁止**删除仍含文件或非空子目录的文件夹。
