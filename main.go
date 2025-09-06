package main

import (
    "log"
	"time"
    "github.com/spinninglight/order-service/handler"
	order "github.com/spinninglight/rpc-defs/kitex_gen/order"
    orderservice "github.com/spinninglight/rpc-defs/kitex_gen/order/orderservice"

    "github.com/cloudwego/kitex/client"
    "context"
)

func main() {
    go startServer()
	// 等服务端启动完成
    time.Sleep(2*time.Second) // 最少等待 1 秒，确保端口已经监听
    startClient()
}

func startServer() {
    svr := orderservice.NewServer(new(handler.OrderServiceImpl))
    if err := svr.Run(); err != nil {
        log.Fatal(err)
    }
}

func startClient() {
    cli, err := orderservice.NewClient("order-service", client.WithHostPorts("127.0.0.1:8888"))
    if err != nil {
        log.Fatal(err)
    }

    resp, err := cli.CreateOrder(context.Background(), &order.CreateOrderRequest{
        ItemId:   "item-001",
        Quantity: 2,
    })
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("CreateOrder response: %+v\n", resp)
}