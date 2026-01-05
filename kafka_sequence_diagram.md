# Kafka 生产者与消费者流程时序图

## 1. 生产者创建流程

```mermaid
sequenceDiagram
    participant Main as main.go
    participant Config as config.LoadConfig()
    participant Producer as kafka.NewProducer()
    participant Writer as kafka.Writer

    Main->>Config: 加载配置
    Config-->>Main: 返回 KafkaConfig
    Main->>Producer: NewProducer(&cfg.Kafka)
    Producer->>Writer: 创建 kafka.Writer<br/>配置: Addr, Topic, Balancer, Async=true
    Writer-->>Producer: 返回 writer 实例
    Producer-->>Main: 返回 Producer 实例
    Note over Main: defer kafkaProducer.Close()
```

## 2. 消费者创建流程

```mermaid
sequenceDiagram
    participant Main as main.go
    participant Config as config.LoadConfig()
    participant Consumer as kafka.NewConsumer()
    participant Reader as kafka.Reader
    participant Context as context.Context

    Main->>Config: 加载配置
    Config-->>Main: 返回 KafkaConfig
    Main->>Consumer: NewConsumer(&cfg.Kafka, groupID)
    Consumer->>Reader: 创建 kafka.Reader<br/>配置: Brokers, Topic, GroupID, MinBytes, MaxBytes
    Reader-->>Consumer: 返回 reader 实例
    Consumer->>Context: context.WithCancel()
    Context-->>Consumer: 返回 ctx 和 cancel
    Consumer-->>Main: 返回 Consumer 实例
    Main->>Consumer: Start(workerCount)
    loop 每个 worker (默认3个)
        Consumer->>Consumer: 启动 worker goroutine
        Consumer->>Consumer: wg.Add(1)
    end
    Note over Main: defer kafkaConsumer.Stop()
```

## 3. 发送消息流程（生产者）

```mermaid
sequenceDiagram
    participant Client as HTTP客户端
    participant Controller as NotificationController
    participant Service as NotificationService
    participant Producer as kafka.Producer
    participant Goroutine as 异步Goroutine
    participant Writer as kafka.Writer
    participant Kafka as Kafka Broker

    Client->>Controller: POST /api/notification/create
    Controller->>Service: CreateNotification(ctx, req)
    
    Note over Service: 1. 参数校验<br/>2. 验证用户存在<br/>3. 创建通知并保存到MySQL<br/>4. 更新Redis未读计数
    
    Service->>Producer: SendNotificationMessage(ctx, msg)
    Producer->>Goroutine: 启动 goroutine (异步)
    Producer-->>Service: 立即返回（不等待）
    Service-->>Controller: 返回响应
    Controller-->>Client: HTTP 200 OK
    
    Note over Goroutine: 在独立 goroutine 中执行
    Goroutine->>Goroutine: context.WithTimeout(30s)
    Goroutine->>Goroutine: json.Marshal(msg)
    alt 序列化成功
        Goroutine->>Writer: WriteMessages(ctx, message)
        Writer->>Kafka: 发送消息 (Key=UserID, Value=JSON)
        alt 发送成功
            Kafka-->>Writer: ACK
            Writer-->>Goroutine: 返回 nil
            Goroutine->>Goroutine: 记录成功日志
        else 发送失败
            Kafka-->>Writer: Error
            Writer-->>Goroutine: 返回错误
            Goroutine->>Goroutine: 记录失败日志
        end
    else 序列化失败
        Goroutine->>Goroutine: 记录序列化失败日志
    end
```

## 4. 消费消息流程（消费者）

```mermaid
sequenceDiagram
    participant Kafka as Kafka Broker
    participant Reader as kafka.Reader
    participant Worker as Worker Goroutine
    participant Handler as handleMessage

    loop 每个 Worker (并发执行)
        Worker->>Reader: ReadMessage(ctx)
        Reader->>Kafka: 拉取消息 (阻塞等待)
        alt 有消息
            Kafka-->>Reader: 返回消息
            Reader-->>Worker: kafka.Message
            Worker->>Handler: handleMessage(workerID, message)
            Handler->>Handler: json.Unmarshal(message.Value)
            alt 反序列化成功
                Handler->>Handler: 打印推送日志
                Handler-->>Worker: 返回 nil
            else 反序列化失败
                Handler-->>Worker: 返回错误
                Worker->>Worker: 记录错误日志，继续消费
            end
        else Context取消
            Kafka-->>Reader: context.Canceled
            Reader-->>Worker: 返回错误
            Worker->>Worker: 正常退出循环
        else 其他错误
            Kafka-->>Reader: 网络错误等
            Reader-->>Worker: 返回错误
            Worker->>Worker: 记录错误日志，继续重试
        end
    end
```

## 5. 生产者销毁流程

```mermaid
sequenceDiagram
    participant Main as main.go
    participant Signal as 系统信号
    participant Producer as kafka.Producer
    participant Writer as kafka.Writer
    participant Kafka as Kafka Broker

    Signal->>Main: SIGTERM/SIGINT
    Main->>Main: 执行 defer kafkaProducer.Close()
    Main->>Producer: Close()
    Producer->>Writer: Close()
    Writer->>Kafka: 关闭连接，刷新未发送消息
    Kafka-->>Writer: 确认关闭
    Writer-->>Producer: 返回 nil/error
    Producer-->>Main: 返回结果
    Note over Main: 生产者已关闭
```

## 6. 消费者销毁流程

```mermaid
sequenceDiagram
    participant Main as main.go
    participant Signal as 系统信号
    participant Consumer as kafka.Consumer
    participant Context as context.Context
    participant Worker1 as Worker Goroutine 1
    participant Worker2 as Worker Goroutine 2
    participant Worker3 as Worker Goroutine 3
    participant Reader as kafka.Reader
    participant Kafka as Kafka Broker

    Signal->>Main: SIGTERM/SIGINT
    Main->>Main: 执行 defer kafkaConsumer.Stop()
    Main->>Consumer: Stop()
    
    Note over Consumer: 1. 取消 Context
    Consumer->>Context: cancel()
    Context-->>Worker1: 发送取消信号
    Context-->>Worker2: 发送取消信号
    Context-->>Worker3: 发送取消信号
    
    Note over Consumer: 2. 等待所有 Worker 完成
    Consumer->>Consumer: wg.Wait()
    
    par Worker 1 退出
        Worker1->>Reader: ReadMessage(ctx) 检测到取消
        Reader-->>Worker1: context.Canceled
        Worker1->>Worker1: 记录日志，退出循环
        Worker1->>Consumer: wg.Done()
    and Worker 2 退出
        Worker2->>Reader: ReadMessage(ctx) 检测到取消
        Reader-->>Worker2: context.Canceled
        Worker2->>Worker2: 记录日志，退出循环
        Worker2->>Consumer: wg.Done()
    and Worker 3 退出
        Worker3->>Reader: ReadMessage(ctx) 检测到取消
        Reader-->>Worker3: context.Canceled
        Worker3->>Worker3: 记录日志，退出循环
        Worker3->>Consumer: wg.Done()
    end
    
    Note over Consumer: 3. 所有 Worker 已完成
    Consumer->>Reader: Close()
    Reader->>Kafka: 提交偏移量，关闭连接
    Kafka-->>Reader: 确认关闭
    Reader-->>Consumer: 返回 nil/error
    Consumer->>Consumer: 记录停止日志
    Consumer-->>Main: 返回
    Note over Main: 消费者已优雅关闭
```

## 7. 完整生命周期时序图

```mermaid
sequenceDiagram
    participant Main as main.go
    participant Producer as Producer
    participant Consumer as Consumer
    participant Service as NotificationService
    participant Kafka as Kafka Broker

    Note over Main: 应用启动阶段
    Main->>Producer: NewProducer() 创建生产者
    Main->>Consumer: NewConsumer() 创建消费者
    Main->>Consumer: Start(3) 启动3个Worker
    
    Note over Main: 运行阶段
    Service->>Producer: SendNotificationMessage()
    Producer->>Kafka: 异步发送消息
    Kafka->>Consumer: 推送消息
    Consumer->>Consumer: Worker处理消息
    
    Note over Main: 应用关闭阶段
    Main->>Consumer: Stop() 停止消费者
    Consumer->>Consumer: cancel() 取消Context
    Consumer->>Consumer: wg.Wait() 等待Worker完成
    Consumer->>Kafka: Close() 关闭Reader
    Main->>Producer: Close() 关闭生产者
    Producer->>Kafka: Close() 关闭Writer
```

## 关键点说明

### 生产者特性
- **异步发送**: `Async: true`，不阻塞业务逻辑
- **独立 Context**: 使用 `context.WithTimeout(30s)` 避免请求取消影响发送
- **Key 分区**: 使用 `UserID` 作为 Key，保证同一用户消息有序
- **错误处理**: 发送失败仅记录日志，不影响业务

### 消费者特性
- **多协程并发**: 默认3个 Worker 协程并发消费
- **优雅关闭**: 通过 Context 取消信号，等待所有 Worker 完成
- **错误重试**: 网络错误等会继续重试，只有 Context 取消才退出
- **偏移量管理**: Kafka Reader 自动管理消费偏移量

### 销毁流程
- **生产者**: 调用 `Close()` 关闭 Writer，刷新未发送消息
- **消费者**: 
  1. 调用 `cancel()` 取消 Context
  2. 所有 Worker 检测到取消信号后退出
  3. `wg.Wait()` 等待所有 Worker 完成
  4. 关闭 Reader，提交偏移量

