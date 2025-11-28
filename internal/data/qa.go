package data

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"qasys/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrQuestionNotFound = errors.New("question not found")
)

// questionRepo 问答数据仓库实现（内存存储）
type questionRepo struct {
	data *Data
	log  *log.Helper

	// 内存存储
	mu        sync.RWMutex
	questions map[int64]*biz.Question
	idCounter int64
}

// NewQuestionRepo 创建问答数据仓库
func NewQuestionRepo(data *Data, logger log.Logger) biz.QuestionRepo {
	return &questionRepo{
		data:      data,
		log:       log.NewHelper(logger),
		questions: make(map[int64]*biz.Question),
		idCounter: 0,
	}
}

// Create 创建问题
func (r *questionRepo) Create(ctx context.Context, q *biz.Question) (*biz.Question, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 生成自增 ID
	id := atomic.AddInt64(&r.idCounter, 1)
	q.ID = id

	// 存储到内存
	r.questions[id] = q
	r.log.WithContext(ctx).Infof("Created question: %d", id)

	return q, nil
}

// Get 获取问题
func (r *questionRepo) Get(ctx context.Context, id int64) (*biz.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	q, ok := r.questions[id]
	if !ok {
		return nil, ErrQuestionNotFound
	}

	return q, nil
}

// List 获取问题列表
func (r *questionRepo) List(ctx context.Context, page, pageSize int) ([]*biz.Question, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 收集所有问题
	all := make([]*biz.Question, 0, len(r.questions))
	for _, q := range r.questions {
		all = append(all, q)
	}

	total := int64(len(all))

	// 分页
	start := (page - 1) * pageSize
	if start >= len(all) {
		return []*biz.Question{}, total, nil
	}

	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}

	return all[start:end], total, nil
}

// Update 更新问题
func (r *questionRepo) Update(ctx context.Context, q *biz.Question) (*biz.Question, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.questions[q.ID]; !ok {
		return nil, ErrQuestionNotFound
	}

	r.questions[q.ID] = q
	r.log.WithContext(ctx).Infof("Updated question: %d", q.ID)

	return q, nil
}

// Delete 删除问题
func (r *questionRepo) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.questions[id]; !ok {
		return ErrQuestionNotFound
	}

	delete(r.questions, id)
	r.log.WithContext(ctx).Infof("Deleted question: %d", id)

	return nil
}
