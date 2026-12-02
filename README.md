# NasVital（EmmcGuard）—— NAS 系统盘寿命、主机负载与硬盘健康实时监控面板

面向普通 NAS 用户的轻量级只读硬件监控仪表盘（单 Go 二进制 + 零构建原生前端，支持 `linux/amd64` 与 `linux/arm64`）。将晦涩的 Linux 内核 JEDEC eMMC 寿命寄存器（`life_time` / `pre_eol_info`）、写入统计、主机系统负载以及 NVMe / SATA 物理硬盘 SMART 信息，汇聚为一个开箱即用、支持秒级实时刷新的中文 Web 仪表盘。

![NasVital 监控面板预览](docs/forum-kit/images/01-cover.png)

## 核心能力

- **eMMC 系统盘健康与全平台系统盘适配**：原生解析 `/sys/block/mmcblk*/device/life_time`（高速缓存 `Type A` 与主存 `Type B`）与 `pre_eol_info`，同时原生兼容极空间 Z423 等经 BayHub PCIe-NVMe 桥接的双 32GB eMMC（自动区分主/备系统盘并以 SMART 实测 TBW 校准剩余年限），无板载 eMMC 的机型（如飞牛/群晖/通用 Linux）也可自动识别挂载 `/` 的 NVMe / SATA 系统盘接管顶部驾驶舱；按自然日持久化写入统计（`/data/daily_io.json`），支持 `30/90/180/365 天` 每日/按周写入走势。
- **写入元凶定位（分区挂载 + 实时/日/月/总进程排行 + 活跃文件）**：自动把底层分区翻译为可读挂载目录（如 `/var/log`、`/overlay`），支持按 **实时速率 / 今日 / 本月 / 历史总累计** 四个维度追踪写入 Top 10 进程或容器（持久化至 `/data/writers_daily.json`），并展示热点进程当前正在以写模式打开的文件路径。
- **独立主机实时负载监控**：只读采集 CPU 总占用 / 用户态 / 系统 / 磁盘等待占比、系统排队负荷（含核数压力翻译）、运行时长、内存文件缓存与交换区、宿主机物理网卡上下行吞吐，以及主板温感与风扇转速（RPM）。
- **独立物理磁盘 SMART 体检与分介质寿命评估**：NVMe / SATA 固态盘支持结合已用寿命百分比与累计写入推算剩余服役时长与总耐写 TBW；机械硬盘展示服役时长（含折算年份与精确通电小时数）、启停/磁头加载计数（`04/0C/C1`）、坏扇区（`05/C5/C6/C7`）及近 7 天坏道增量监测（`/data/disk_smart_daily.json`），默认开启 `-n standby` 避让休眠盘，并支持一键查看单盘长期日写入趋势。
- **极致轻量化、服务端配置中心与一键脱敏体检海报**：固定内存窗口（长期常驻堆内存约 `1~3 MB`）、无人浏览自动省电降频与默认静默轮询日志；支持在页面内持久化配置数据保留时长（`30/90/180/365 天`）、落盘合并周期、各项阈值与休眠策略（`/data/settings.json`）并查看实时轻量运行自检；一键导出自动脱敏（隐去 IP、账号手机号路径与序列号）的 **黑金典藏 / 瓷白画报手机长图海报 PNG** 及 Markdown / JSON 诊断报告。
- **长期磨损日历与深浅主题**：90 天每日状态热力图、12 个月磨损档位统计、健康事件流，内置 4 套高对比度深浅配色主题（黑金香槟 / 轻简青绿 × 深色 / 浅色）。

## 快速部署（Docker Compose）

支持极空间、飞牛、群晖、威联通及通用 Linux 主机。镜像已发布于 Docker Hub：`666uos/nasvital:latest`（支持 `linux/amd64`、`linux/arm64`）。

新建目录 `NasVital` 及子目录 `data`，保存以下 `docker-compose.yml` 后启动：

```yaml
services:
  nasvital:
    # 不要加 registry-1.docker.io/ 前缀，避免绕过 NAS 内置镜像加速源
    image: 666uos/nasvital:latest
    container_name: NasVital
    # 首次调试可暂改为 "no" 避免异常循环重启，确认稳定后改为 unless-stopped 实现开机自启
    restart: unless-stopped
    network_mode: bridge
    pid: host
    ports:
      - "15688:5000"
    volumes:
      # 极空间等 NAS 请将左边的 ./data 替换为通过“查询路径”复制的 data 绝对路径
      - ./data:/data
    environment:
      - TZ=Asia/Shanghai
      - EMMCGUARD_INTERVAL=5m
      - EMMCGUARD_RETAIN=4320h
    privileged: true
```

启动后在同一局域网浏览器访问：`http://你的NAS局域网IP:15688`

> - **无需手动挂载 `/sys` 或 `/proc`**：Linux 容器默认自带只读内核视图，程序会自动读取；避免部分 NAS（如极空间）Compose 表单拦截 `/sys` 挂载路径。
> - **`pid: host`**：用于在 `bridge` 网络模式下读取宿主机物理网卡实时上下行吞吐及活跃写入进程。
> - **`privileged: true`（可选）**：仅用于允许容器内 `smartctl` 读取 NVMe / SATA 硬盘 SMART 详情；若不希望开启特权模式，删掉此行即可，其余监控功能与盘级实时读写不受影响。
> - 极空间图形化图文步骤详见 [极空间 Docker Compose 部署说明](docs/DEPLOY-ZSPACE.md)。

## 端口或镜像拉取调整

- **端口冲突**：将 `"15688:5000"` 冒号左侧的 `15688` 改为任意空闲端口，右侧 `5000` 保持不变。
- **拉取报错 `registry-1.docker.io ... connection refused`**：请确认 `image:` 写的是 `666uos/nasvital:latest`（**不要带 `registry-1.docker.io/` 前缀**），加了前缀会导致 Docker 绕过极空间等 NAS 内置的国内镜像加速源而直连海外节点失败。若仍拉取超时，请在 NAS Docker 设置中检查加速源或代理配置。

## 所选 SSD 的近 24 小时写入归因

设置 `EMMCGUARD_ATTRIBUTION_DISK` 为整盘设备名（例如 `nvme0n1`、`sda`）即可启用；留空时关闭。打开面板的实时模式时约每 5 秒采样一次，无人查看时每分钟采样一次。面板显示最近采样时间和已有覆盖时长。

- **设备实际写入**来自所选整盘的 Linux `diskstats`。容器和服务按 cgroup v2 的同设备写入计数统计，排除根 cgroup，父子层级只计算一次。未归因包含内核写回、文件系统元数据、不可见或短命写入者等，无法从这些计数器进一步拆分原因。计数器的时间差或统计口径可能引起超额，每段的超额独立显示。
- **进程估算**使用跨采样的进程计数差，要求两端都观察到该进程的可写文件均在目标设备的直接挂载上。进程数字可能与 cgroup 重叠，单独展示。尚打开的文件是定位线索，面板不提供按文件计量的写入字节。
- **ZFS、overlay 和多设备文件系统**可能只能在整盘与未归因中看到写入。可将 `EMMCGUARD_ATTRIBUTION_PATH` 设为宿主机卷目录，显示同一个文件系统及容器绑定挂载中的相关可写文件，标注为物理盘未验证的路径线索。启用面板设置里的「进程 I/O」才会采集进程及文件。
- 归因窗口只保存在内存中。重启后重新建立基线，采样间断和设备重置期间不外推。历史健康数据仍由现有 `/data` 配置保存。
- 展开「查看宿主机 Cron 任务」可读到近期执行记录、系统计划和采样时的运行任务。任务写入表按名称合计最近 24 小时的线程 I/O 计数变化，区别所有磁盘的进程写入估算与前后两次均可验证目标挂载的 SSD 估算。短命任务和无法验证的映射会明确留下缺口。执行记录来自宿主机 journal 或传统日志，显示任务名称和时间。两处时间都使用服务器时区。

- 点击任务名可查看采样时仍在运行的进程、程序或脚本路径、父进程、最后一次进程写入及可写文件。可写文件附带最后修改时间和可读取的挂载信息。日志、数据库和索引提示来自路径特征。

极空间可使用 [Docker Compose 模板](docker-compose.zspace.yml)。从本分支的 GitHub Actions 下载 `nasvital-nvme-details-amd64`，解压 ZIP 后把 TAR 作为本地镜像导入极空间 Docker。沿用已有项目的数据目录和端口，停用旧实例后替换 Compose。容器使用宿主 PID 和特权模式读取归因数据，部署时将面板留在可信局域网。临时文件使用 tmpfs，镜像关闭容器磁盘日志。若希望减少旧版历史数据的落盘频次，可在面板设置中把合并周期改为 30 分钟。

## 本地开发与构建

需要 Go 1.25+，前端采用零构建原生 HTML/CSS/JS 并通过 `//go:embed` 打入单一二进制：

```bash
# 运行单元测试
go test -count=1 -v ./...

# 本地编译并在演示模式下预览界面（不读取真实硬件）
go build -o emmcguard ./cmd/emmcguard
./emmcguard -demo -listen 127.0.0.1:15699 -data /tmp/nasvital-demo

# 多架构 Docker 镜像构建
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-arg VERSION=0.3.2 -t yourname/nasvital:latest --push .
```

## 技术原理简述

eMMC 芯片按 JEDEC 标准维护两个与寿命相关的 EXT_CSD 寄存器，Linux 内核以只读 sysfs 文件暴露：

- `life_time`（`DEVICE_LIFE_TIME_EST_TYP_A/B`）：芯片自估磨损档位，`0x01 ~ 0x0A` 每档约对应 10% 已用寿命；`0x0B`（第 11 档）及以上代表已超出厂商预估上限。A/B 分别对应 SLC 缓存与主存储区，面板取较差档位预警。
- `pre_eol_info`（`PRE_EOL_INFO`）：三级预警（`0x01` 正常、`0x02` 警告、`0x03` 紧急）。部分主控在 `life_time` 超限后仍可能报告 `0x01`，面板会明确提示冲突并以更严格状态为准。

## 免责声明

- 本工具为个人独立开发的免费开源只读监测软件，非任何 NAS 厂商官方应用。
- 面板展示的全部寄存器读数、SMART 指标、负载统计及「剩余预估可用时长」**仅供日常运维参考**，受主控固件、写放大系数、温度与负载波动影响存在客观误差，**不构成专业硬件检测或可靠性鉴定报告，亦不可作为设备厂商质保（RMA）、退换货或售后维权凭证**。
- 本软件无法修复或逆转物理存储介质磨损，发现高危或坏道告警请务必立即自行备份重要数据。项目按 MIT 协议以“现状”提供，开发者不对任何数据丢失或硬件故障承担责任。

## 许可

[MIT License](LICENSE)
- 「Cron 实时文件写入」可在关闭网页后继续记录 `cron.service` / `crond.service` 的普通文件 `write` / `pwrite` 事件。用 `--build-arg CRON_TRACE=1` 构建镜像，设置 `EMMCGUARD_CRON_WRITE_TRACE=true`，并在面板开启进程采集。使用宿主机 PID 命名空间、cgroup v2 和具备 BTF、eBPF 挂载能力的内核。路径探针不可用时会尝试只记录文件名，面板显示采集状态。记录包含进程名、父进程名、最近 PID、逻辑写入量和可验证的设备关联。直接块设备挂载可关联到所选 SSD，多盘或间接挂载可能无法确认。`writev`、`mmap`、异步写入与刷盘等可能不经过此探针。记录只保留在内存，重启清空，丢失事件和省略明细分别显示。逻辑写入量不能与物理盘统计相加减。
