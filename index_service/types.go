package index_service

import "github.com/yzletter/go-searchery/model"

type IndexerInterface interface {
	AddDoc(doc *model.Document) (int, error)
	UpdateDoc(doc *model.Document) (int, error)
	DeleteDoc(docId string) int
	Search(query *model.TermQuery, onFlag uint64, offFlag uint64, orFlags []uint64) []*model.Document
	Count() int
	Close() error
}

type LoadBalancer interface {
	Take([]string) string
}
