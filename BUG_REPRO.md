# Bug 复现

## Bug 是什么

办件的私有可见性规则没有在检索、动态和统计三个读取入口统一执行，申请人可能看到或推断无权访问的办件。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestServiceDeskViewsRespectServiceApplicationVisibility$' -count=20
```

## 错误信息

20 次均失败，典型错误为 `search leaked or hid serviceApplications: got 3, want 2`；私有办件同时污染活动流和统计。
