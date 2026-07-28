# VibeLock Skill 使用说明

## 在不同 AI Agent 平台中加载

### Trae IDE
将 `skill/` 目录放在项目根目录下，Trae IDE 会自动识别并加载 Skill。
触发词：加密、上锁、打包、授权、vibelock 等（详见 `skill.json`）。

### Cursor
将 `VibeLock-Skill.md` 复制到 `.cursor/rules/` 目录下：
```
mkdir .cursor/rules
cp skill/VibeLock-Skill.md .cursor/rules/vibelock.md
```

### Claude Code
将 `VibeLock-Skill.md` 内容添加到 `CLAUDE.md` 中，或作为自定义指令：
```
cat skill/VibeLock-Skill.md >> CLAUDE.md
```

### GitHub Copilot
将 `VibeLock-Skill.md` 复制为 `.github/copilot-instructions.md`：
```
cp skill/VibeLock-Skill.md .github/copilot-instructions.md
```

### Windsurf
将 `VibeLock-Skill.md` 复制到 `.windsurfrules`：
```
cp skill/VibeLock-Skill.md .windsurfrules
```

### Coze / 扣子
1. 打开 Coze Bot 配置
2. 在"知识库"中上传 `VibeLock-Skill.md`
3. 在"人设与回复逻辑"中引用知识库内容

### 通义千问 / 文心一言 / Kimi / ChatGPT / Claude
直接将 `VibeLock-Skill.md` 的**全文内容**复制粘贴到对话开头，然后发送你的项目需求即可。

---

## 文件说明

| 文件 | 用途 |
|---|---|
| `VibeLock-Skill.md` | ★ 核心通用 Prompt，所有平台共用 |
| `prompt.md` | Trae IDE 专用入口 Prompt（精简版） |
| `skill.json` | Trae Skill 市场描述文件 |
| `README.md` | 本文件：使用说明 |

---

## 官网

**http://lock.pandlee.cn/**