package test

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/yzletter/go-searchery/index_service"
	"github.com/yzletter/go-searchery/model"
	"github.com/yzletter/go-searchery/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Book struct {
	ISBN    string
	Title   string
	Author  string
	Price   float64
	Content string
}

// Serialize 图书序列化。序列化和反序列化由调用方决定，这不是radic负责的范畴。
func (book *Book) Serialize() []byte {
	bs, _ := sonic.Marshal(book)
	return bs
}

// DeserializeBook  图书反序列化
func DeserializeBook(v []byte) *Book {
	var book Book
	err := sonic.Unmarshal(v, &book)
	if err != nil {
		fmt.Println(err)
	}
	return &book
}

var (
	servicePort = 5678
)

// 启动grpc server
func StartService() {
	// 监听本地的5678端口
	lis, err := net.Listen("tcp", "localhost:5678")
	if err != nil {
		panic(lis)
	}

	// 构造一个 Server
	server := grpc.NewServer()

	// 构造 Service
	service := new(index_service.IndexServiceWorker)
	service.Init(50000, util.RootPath+"data/local_db/book_bolt") //不进行服务注册，client直连server
	service.Indexer.LoadFromIndexFile()                          //从文件中加载索引数据

	// 注册实现 Service
	index_service.RegisterIndexServiceServer(server, service)

	go func() {
		// 启动服务
		err = server.Serve(lis) //Serve会一直阻塞，所以放到一个协程里异步执行
		if err != nil {
			panic(err)
		}
	}()
	fmt.Println("grpc Server 启动成功")
}

func StartClient() index_service.IndexServiceClient {
	// 构建 ClientConnection
	conn, err := grpc.NewClient(
		"localhost:5678",
		grpc.WithTransportCredentials(insecure.NewCredentials()), // 设置传输安全
		// 全局 Call 设置
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024), // 单次调用接收消息的最大字节
			grpc.MaxCallSendMsgSize(1024), // 单次调用发送消息的最大字节
		),
	)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	// 构建 Client
	client := index_service.NewIndexServiceClient(conn)
	fmt.Println("grpc Client 启动成功")
	return client
}

func TestIndexService(t *testing.T) {
	StartService()              // server和client分到不同的协程里去。实际中，server和client是部署在不同的机器上
	time.Sleep(1 * time.Second) // 等 server 启动完毕

	client := StartClient()

	// 测试Search接口

	// 构造 SearchRequest
	query := model.NewTermQuery("content", "文物")
	query = query.And(model.NewTermQuery("content", "唐朝"))
	req := &index_service.SearchRequest{
		TermQuery: query,
	}
	result, err := client.Search(context.Background(), req)
	if err != nil {
		fmt.Println(err)
		t.Fail()
	} else {
		docID := ""
		for _, doc := range result.Results {
			book := DeserializeBook(doc.Bytes) // 检索的结果是二进流，需要自反序列化
			if book != nil {
				fmt.Printf("%s %s %s %s %.1f\n", doc.DocID, book.ISBN, book.Title, book.Author, book.Price)
				docID = doc.DocID
			}
		}

		// 测试Delete接口
		if len(docID) > 0 {
			affect, err := client.DeleteDoc(context.Background(), &index_service.DocID{DocID: docID})
			if err != nil {
				fmt.Println(err)
				t.Fail()
			} else {
				fmt.Printf("删除%d个doc\n", affect.Count)
			}
		}

		// 测试Add接口
		book := Book{
			ISBN:    "436246383",
			Title:   "上下五千年",
			Author:  "李四",
			Price:   39.0,
			Content: "冰雪奇缘2 中文版电影原声带 (Frozen 2 (Mandarin Original Motion Picture",
		}
		doc := model.Document{
			DocID:       book.ISBN,
			BitsFeature: 0b10011, //二进制
			Keywords: []*model.Keyword{
				{Field: "content", Word: "唐朝"},
				{Field: "content", Word: "文物"},
				{Field: "title", Word: book.Title},
			},
			Bytes: book.Serialize(),
		}

		affect, err := client.AddDoc(context.Background(), &doc)
		if err != nil {
			fmt.Println(err)
			t.Fail()
		} else {
			fmt.Printf("添加%d个doc\n", affect.Count)
		}

		// 测试Search接口
		request := &index_service.SearchRequest{
			TermQuery: query,
		}
		result, err := client.Search(context.Background(), request)
		if err != nil {
			fmt.Println(err)
			t.Fail()
		} else {
			for _, doc := range result.Results {
				book := DeserializeBook(doc.Bytes) //检索的结果是二进流，需要自反序列化
				if book != nil {
					fmt.Printf("%s %s %s %s %.1f\n", doc.DocID, book.ISBN, book.Title, book.Author, book.Price)
				}
			}
		}
	}
}

// go test -v ./index_service/test -run=^TestIndexService$ -count=1
