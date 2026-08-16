# netcfg-diff 示例

对比两份网络设备配置快照，输出行级 unified diff。支持「两个文件」或「两个目录」。

## 文件对比

```bash
go run . -old example/a/router.cfg -new example/b/router.cfg
```

输出示例（节选）：

```
=== diff example/a/router.cfg -> example/b/router.cfg ===
  interface GigabitEthernet0/1
   ip address 10.0.0.1 255.255.255.0
-  description uplink
+  description uplink-to-dc
  !
  interface GigabitEthernet0/2
-  ip address 10.0.1.1 255.255.255.0
+  ip address 10.0.2.1 255.255.255.0
```

## 目录对比（逐文件，按扩展名过滤）

```bash
go run . -old example/a -new example/b
```

## 输出到文件

```bash
go run . -old example/a -new example/b -out changes.txt
```

> 缺 `-old`/`-new` 或路径不存在 → 受控报错（exit 1），不会 panic。
> 目录模式下只会比较两边都存在的文件名；仅在某一侧出现的文件会单独提示
> `REMOVED` / `ADDED`。
