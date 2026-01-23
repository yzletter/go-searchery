package test

import (
	"fmt"
	"testing"

	"github.com/yzletter/go-searchery/internal/forward_index"
	"github.com/yzletter/go-searchery/util"
)

func TestBolt(t *testing.T) {
	setup = func() {
		var err error
		fmt.Println(util.RootPath + "/data/bolt_db")
		db, err = forward_index.NewForwardIndex(util.RootPath + "/data/bolt_db") //使用工厂模式
		if err != nil {
			panic(err)
		}
	}

	t.Run("bolt_test", testPipeline)
}

// go test -v ./internal/forward_index/test -run=^TestBolt$ -count=1
