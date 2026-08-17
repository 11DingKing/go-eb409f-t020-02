# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

巡护员点错顺序就把请求打崩了，请帮我修复。

现象：一张巡检工单已经在 in_progress，巡护员没有先做异常检测就直接 POST /api/workorders/{id}/report-anomaly 提交异常报告：

  - 这次请求直接被重置，curl 报 Empty reply from server，拿不到任何 HTTP 状态码；服务日志里是 panic: runtime error: invalid memory address or nil pointer dereference 的栈。
  - 工单状态还停在 in_progress，巡护员那边只看到“网络错误”，完全不知道是自己少了一步。
  - 先做异常检测再上报是正常的，能返回 200 并进入 anomaly_reported。

期望：没有检测到异常就上报，应该返回明确的业务错误（说明需要先做异常检测），工单状态保持不变，任何情况下都不能 panic。修复后请保证 go test -timeout=180s -count=1 ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t020-02
- 仓库地址：https://github.com/11DingKing/go-eb409f-t020-02.git
- parent SHA：8d680369d537f292d32ef872d6a1d063001c4e6b

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t020-02.git bug-repro
cd bug-repro
git checkout --detach 8d680369d537f292d32ef872d6a1d063001c4e6b
go test ./internal/dispatch -run "^TestReportAnomalyWithoutDetection$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/dispatch -run "^TestReportAnomalyWithoutDetection$" -count=1 -v
=== RUN   TestReportAnomalyWithoutDetection
    report_anomaly_test.go:27: reporting an anomaly before any detection crashed: runtime error: invalid memory address or nil pointer dereference
--- FAIL: TestReportAnomalyWithoutDetection (0.00s)
FAIL
FAIL	microgrid-ops/internal/dispatch	0.041s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/dispatch -run "^TestReportAnomalyWithoutDetection$" -count=1 -v
=== RUN   TestReportAnomalyWithoutDetection
    report_anomaly_test.go:27: reporting an anomaly before any detection crashed: runtime error: invalid memory address or nil pointer dereference
--- FAIL: TestReportAnomalyWithoutDetection (0.00s)
FAIL
FAIL	microgrid-ops/internal/dispatch	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/dispatch -run '^TestReportAnomalyWithoutDetection$' -count=1 -v
全量回归 go test -timeout=180s -count=1 ./... 通过，go build ./...、go vet ./... 与 gofmt -l . 干净
未检测异常直接上报时不发生 panic、返回非 nil error、工单保持 in_progress 且不产生异常信息；先检测再上报仍然成功并进入 anomaly_reported；既有巡检与队列测试保持通过
