# 风脉

风脉是面向煤矿通风调度与安全监测团队的通风联控平台。它维护进风井、联络点、工作面、回风井组成的拓扑，接收风速、风压和瓦斯读数，识别连续超限异常，计算受影响节点，并为风机、局扇和风门联动保留可审批、可审计的控制边界。

开发版内置模拟设备网关，不连接真实 PLC 或井下设备。运行：`go run ./cmd/ventpulse`；打开 `http://localhost:8082`。测试使用 `go test ./... -count=1`、`go vet ./...` 和 `go build ./...`。完整流程见 `docs/project-design.md`。

## 容器构建

Dockerfile 默认使用 DaoCloud 国内基础镜像和 `https://goproxy.cn,direct` Go 模块代理，同时支持 amd64 与 arm64。构建 ARM64 镜像：

```bash
docker buildx build --platform linux/arm64 --load -t ventpulse:arm64 .
```

镜像地址和模块代理均可覆盖，例如：

```bash
docker buildx build --platform linux/arm64 --load -t ventpulse:arm64 \
  --build-arg GO_IMAGE=golang:1.24-alpine \
  --build-arg ALPINE_IMAGE=alpine:3.22 \
  --build-arg GOPROXY=https://proxy.golang.org,direct .
```
