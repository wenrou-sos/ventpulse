基于 Go 实现的煤矿通风联控 Web 项目，一款维护井下通风拓扑、判定安全异常并编排可审批设备动作的服务。

# VentPulse 评测环境

## 构建环境

```bash
./build_benzhi_docker.sh ventpulse-benzhi linux/amd64
./build_benzhi_docker.sh ventpulse-benzhi-arm64 linux/arm64
```

## 启动交互环境

```bash
docker run --rm -it ventpulse-benzhi
```

## 在容器中验证

```bash
go test ./... -count=1
go build ./...
```
