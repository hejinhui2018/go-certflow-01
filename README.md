# CertFlow

CertFlow 是一个设备校准证书服务，用于制造现场和质量团队记录校准结果、审批证书、签发编号并在恢复后重建状态。它把每次状态变化写入可回放的事件日志，并把证书快照保存到磁盘，便于重启后继续处理未完成的工作。服务同时提供 HTTP 接口和 smoke 程序，方便自动化检查整条链路。

## 运行

```bash
go run ./cmd/certflow --data-dir ./var/certflow
```

## Smoke

```bash
go run ./cmd/certflow-smoke
```

## 主要能力

- 录入校准结果并进入复核队列
- 审批、签发、吊销和归档证书
- 从快照和事件日志恢复状态
- 输出历史和摘要视图

