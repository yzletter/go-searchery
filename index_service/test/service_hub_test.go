package test

import (
	"fmt"
	"testing"

	"github.com/yzletter/go-searchery/index_service"
)

var (
	etcdServers = []string{"localhost:2379"}
	serviceName = "test_service"
)

func TestGetServiceEndpoints(t *testing.T) {
	hub := index_service.GetServiceHub(etcdServers, 3)
	endpoint := "127.0.0.1:5000"
	hub.Register(serviceName, endpoint, 0)
	defer hub.Unregister(serviceName, endpoint)
	endpoints := hub.GetServiceEndpoints(serviceName)
	fmt.Printf("endpoints %v\n", endpoints)

	endpoint = "127.0.0.2:5000"
	hub.Register(serviceName, endpoint, 0)
	defer hub.Unregister(serviceName, endpoint)
	endpoints = hub.GetServiceEndpoints(serviceName)
	fmt.Printf("endpoints %v\n", endpoints)

	endpoint = "127.0.0.3:5000"
	hub.Register(serviceName, endpoint, 0)
	defer hub.Unregister(serviceName, endpoint)
	endpoints = hub.GetServiceEndpoints(serviceName)
	fmt.Printf("endpoints %v\n", endpoints)
}

// go test -v ./index_service/test -run=^TestGetServiceEndpoints$ -count=1
