# AI 云端开发测试

仅使用 Go 标准库，单个二进制运行。测试目标为独立开发分支、源代码提交和 PR，不自动合并。

## 本地运行

需要 Go 1.23 或更新版本，CI 使用 Go 1.25。

```bash
go test -race -cover ./...
go vet ./...
go run .
curl http://127.0.0.1:8080/
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/readyz
```

可通过 LISTEN_ADDR 调整监听地址；默认 :8080。

## 容器

```bash
docker build -t ai-test-data:local .
docker run --rm -p 127.0.0.1:8080:8080 ai-test-data:local
```

容器使用非 root 用户，最终镜像只包含静态编译的 Go 服务。无外部服务、生产配置或数据库凭证。

## CI

GitHub Actions 在 pull_request 上执行格式校验、vet、竞态检测与覆盖率测试、编译、容器构建、HTTP 冒烟测试。CI 只读权限，不发布镜像或部署服务。请在合并前检查 CI 状态。
