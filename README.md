# infinitychan

一个高性能的无限缓冲 Go channel 实现，适用于高并发场景。

## 特性

-   无界缓冲，不会阻塞发送者
-   线程安全，支持高并发读写
-   内存高效，自动扩容/缩容
-   兼容标准 channel 接口

## 安装

```bash
go get github.com/rushairer/infinitychan
```

## 使用示例

```go
func TestInfinityChan(t *testing.T) {
	chIn, chOut := infinitychan.MakeInfinityChan()
	lastValue := -1
	go func() {
		for v := range chOut {
			vi := v.(int)
			if vi != lastValue+1 {
				log.Println("read:", vi, "lastValue:", lastValue)
			}
			lastValue = vi
		}
	}()
	for i := 0; i < 1000; i++ {
		chIn <- i
	}
	close(chIn)
	time.Sleep(time.Second * 3)
	if lastValue != 999 {
		t.Error("lastValue != 999")
	}
}
```

## 流程图

```mermaid
graph TD
    A[开始] --> B{从 chIn 读取数据?}
    B -- 是 --> C{chIn 已关闭?}
    C -- 是 --> D[跳出主循环]
    C -- 否 --> E{能立即写入 chOut?}
    E -- 是 --> F[继续循环]
    E -- 否 --> G[将数据添加到缓冲区]
    G --> H{缓冲区有数据?}
    H -- 是 --> I{从 chIn 读取数据?}
    I -- 是 --> J{chIn 已关闭?}
    J -- 是 --> D
    J -- 否 --> K[将数据添加到缓冲区]
    K --> H
    I -- 否 --> L{能立即从缓冲区写入 chOut?}
    L -- 是 --> M[从缓冲区移除数据并写入 chOut]
    M --> H
    L -- 否 --> I
    H -- 否 --> B
    D --> N{缓冲区有数据?}
    N -- 是 --> O[将缓冲区数据写入 chOut]
    O --> N
    N -- 否 --> P[关闭 chOut]
    P --> Q[结束]
```

## 性能基准

见项目中的 benchmark 测试结果

## 许可证

MIT
