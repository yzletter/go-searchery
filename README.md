# go-searchery

# 简介
个人手写的类 ES 分布式搜索引擎
- 正/倒排结合索引：正排基于 BoltDB 持久化，倒排使用跳表；支持从正排加载重建倒排，便于恢复
- 分布式索引服务：gRPC + Protobuf 接口，etcd 注册/发现 + 租约心跳；内置轮询负载均衡
- 哨兵聚合：搜索与统计 fan-out 到多 Worker 并汇总结果；gRPC 连接池复用连接
- 查询表达能力：TermQuery 支持 Must/Should 组合；BitsFeature 支持 on/off/or 三类条件过滤
- 并发与性能优化：自研分段并发 Map + 关键词哈希锁，跳表集合求交/并实现高效合并

# 系统架构

![架构.jpg](img/分布式搜索引擎.jpg)

# 目录结构
- `index_service/` 分布式服务端与哨兵、服务注册/发现、负载均衡
- `internal/forward_index/` 正排索引（BoltDB）
- `internal/reverse_index/` 倒排索引（跳表）
- `model/` 文档与查询协议（Proto + Go 代码）
- `util/` 并发 Map、网络与路径工具

# 快速验证
- 单机 gRPC 索引服务测试：`go test -v ./index_service/test -run=^TestIndexService$ -count=1`
- 分布式集群测试（需要本地 etcd）：`go test -v ./index_service/test -run=^TestIndexCluster$ -count=1`
- 服务注册/代理测试（需要本地 etcd）：`go test -v ./index_service/test -run=^TestGetServiceEndpoints$ -count=1`、`go test -v ./index_service/test -run=^TestGetServiceEndpointsByProxy$ -count=1`
