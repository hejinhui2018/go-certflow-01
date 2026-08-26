# CertFlow

CertFlow 是一个设备校准证书服务，面向制造现场、质检和设备管理团队。它记录校准结果、组织审批、签发证书，并在恢复时把磁盘上的历史重新拼回当前状态。服务还会保留事件日志和快照，方便审计人员回看每一次状态变化。

## 运行

```bash
go run ./cmd/certflow --data-dir ./var/certflow
```

## Smoke

```bash
go run ./cmd/certflow-smoke
```

