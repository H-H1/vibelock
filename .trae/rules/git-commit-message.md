---
alwaysApply: true
scene: git_message
---

在此处编写规则，自定义 AI 生成提交信息的风格。
# 提交信息规则配置
commitType:
  - feat: 新功能
  - fix: 修复 bug
  - docs: 文档更新
  - style: 代码格式调整
  - refactor: 代码重构
  - perf: 性能优化
  - test: 测试相关
  - build: 构建相关
  - ci: CI/CD 配置
  - chore: 其他杂项

# 格式要求
format: |
  <type>(<scope>): <subject>
  
  <body>
  
  <footer>

# 语言设置
language: zh-CN

# 规则
rules:
  - subject: 标题应简洁明了，不超过 50 个字符
  - body: 正文应详细描述变更内容，使用中文
  - 需要在最后直接输出让我复制的提交信息文本，如feat(xxx): 新增登录功能

