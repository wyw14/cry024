# Bug 复现

## Bug 是什么

相同 `Idempotency-Key` 的并发办件创建请求没有原子地占用幂等键和保存结果，因而创建出多个不同办件。

## 如何触发

在 Bug 环境执行：

```bash
go test -race ./internal/application -run '^TestRepeatedCreateReturnsSingleServiceApplication$' -count=20
```

## 错误信息

20 次验证均能复现，典型错误为 `idempotent requests returned different IDs`，并且持久层中的办件数量大于 1。
