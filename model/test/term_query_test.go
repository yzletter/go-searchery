package test

import (
	"fmt"
	"testing"

	"github.com/yzletter/go-searchery/model"
)

const FIELD = ""

// ((A|B|C)&D)|E&((F|G)&H)

func TestTermQuery(t *testing.T) {
	A := model.NewTermQuery(FIELD, "") //空Expression
	B := model.NewTermQuery(FIELD, "B")
	C := model.NewTermQuery(FIELD, "C")
	D := model.NewTermQuery(FIELD, "D")
	E := &model.TermQuery{} //空Expression
	F := model.NewTermQuery(FIELD, "F")
	G := model.NewTermQuery(FIELD, "G")
	H := model.NewTermQuery(FIELD, "H")

	var q *model.TermQuery

	q = A
	fmt.Println(q.ToString()) //print函数会自动调用变量的String()方法

	q = B.Or(C)
	fmt.Println(q.ToString())

	// ((A|B|C)&D)|E&((F|G)&H)
	q = A.Or(B).Or(C).And(D).Or(E).And(F.Or(G)).And(H)
	fmt.Println(q.ToString())
}

// go test -v ./model/test -run=^TestTermQuery$ -count=1
//(B|C)
//(((((B)|C)&D)&(F|G))&H)
