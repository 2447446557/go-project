package mysql

import (
	"context"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"testing"
)

func Test_BatchInsert(t *testing.T) {
	Init(context.Background())
	log.Printf("start")
	infos := []*Info{
		{Topic: "111", Message: "111"},
		{Topic: "222", Message: "222"},
		{Topic: "333", Message: "333"},
		{Topic: "444", Message: "444"},
		{Topic: "555", Message: "555"},
		{Topic: "666", Message: "666"},
	}
	err := DbWrapper.BatchInsert(context.Background(), infos)
	if err != nil {
		t.Error(err)
	}
}
