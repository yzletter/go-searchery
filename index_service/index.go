package index_service

import (
	"strings"
	"sync/atomic"

	"github.com/bytedance/sonic"
	"github.com/yzletter/go-searchery/internal/forward_index"
	"github.com/yzletter/go-searchery/internal/reverse_index"
	"github.com/yzletter/go-searchery/model"
	"golang.org/x/exp/slog"
)

// Index 搜索引擎索引
type Index struct {
	// 正倒排索引结合
	forwardIndex forward_index.ForwardIndex
	reverseIndex reverse_index.ReverseIndex
	maxIndexID   uint64
}

// Init 初始化索引
func (index *Index) Init(DocNumEstimate int, DataDir string) error {
	db, err := forward_index.NewForwardIndex(DataDir)
	if err != nil {
		return err
	}
	index.forwardIndex = db
	index.reverseIndex = reverse_index.NewSkipListReverseIndex(DocNumEstimate)
	return nil
}

// Close 关闭索引
func (index *Index) Close() error {
	return index.forwardIndex.Close()
}

func (index *Index) AddDoc(doc *model.Document) (int, error) {
	// 参数校验
	docID := strings.TrimSpace(doc.DocID)
	if len(docID) == 0 {
		return 0, nil
	}

	// 获取索引 ID
	doc.IndexID = atomic.AddUint64(&index.maxIndexID, 1)

	// 序列化后写入正排
	key := []byte(docID)
	value, _ := sonic.Marshal(doc)
	err := index.forwardIndex.Set(key, value)
	if err != nil {
		return 0, nil
	}

	// 写入倒排
	index.reverseIndex.Add(doc)
	return 1, nil
}

func (index *Index) UpdateDoc(doc *model.Document) (int, error) {
	docID := strings.TrimSpace(doc.DocID)
	if len(docID) == 0 {
		return 0, nil
	}

	index.DeleteDoc(docID)
	return index.AddDoc(doc)
}

func (index *Index) DeleteDoc(docID string) int {
	docBytes, err := index.forwardIndex.Get([]byte(docID))
	if err != nil {
		return 0
	} else if len(docBytes) == 0 {
		return 0
	}

	var document model.Document
	if err = sonic.Unmarshal(docBytes, &document); err != nil {
		return 0
	}

	// 删倒排
	for _, keyword := range document.Keywords {
		index.reverseIndex.Del(document.IndexID, keyword)
	}

	// 删正排
	if err = index.forwardIndex.Delete([]byte(docID)); err != nil {
		return 0
	}

	return 1
}

func (index *Index) Search(query *model.TermQuery, onFlag uint64, offFlag uint64, orFlags []uint64) []*model.Document {
	// 搜倒排
	docIDs := index.reverseIndex.Search(query, onFlag, offFlag, orFlags)
	if len(docIDs) == 0 {
		return nil
	}

	// 构造批量 Keys
	keys := make([][]byte, 0, len(docIDs))
	for _, docID := range docIDs {
		keys = append(keys, []byte(docID))
	}

	// 找正排
	docs, err := index.forwardIndex.BatchGet(keys)
	if err != nil {
		slog.Error("Read Forward Index Failed", "error", err)
		return nil
	}

	res := make([]*model.Document, 0, len(docIDs))
	for _, docBytes := range docs {
		var document model.Document
		err = sonic.Unmarshal(docBytes, &document)
		if err != nil {
			continue
		}
		res = append(res, &document)
	}

	return res
}

// Count 索引里有多少 Document
func (index *Index) Count() int {
	cnt := 0
	index.forwardIndex.IterKey(func(k []byte) error {
		cnt++
		return nil
	})
	return cnt
}

// LoadFromIndexFile 系统重启时，直接从正排里加载数据
func (index *Index) LoadFromIndexFile() int {

	cnt := index.forwardIndex.IterDB(func(k, v []byte) error {
		var document model.Document
		if err := sonic.Unmarshal(v, &document); err != nil {
			return err
		}

		index.reverseIndex.Add(&document)
		return nil
	})

	return int(cnt)
}
