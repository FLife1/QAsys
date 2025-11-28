package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// Question 问题实体
type Question struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Answer    string    `json:"answer"`
	Status    int32     `json:"status"` // 0: 待回答, 1: 已回答
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// QuestionRepo 问答数据仓库接口
type QuestionRepo interface {
	Create(ctx context.Context, q *Question) (*Question, error)
	Get(ctx context.Context, id int64) (*Question, error)
	List(ctx context.Context, page, pageSize int) ([]*Question, int64, error)
	Update(ctx context.Context, q *Question) (*Question, error)
	Delete(ctx context.Context, id int64) error
}

// QAUsecase 问答业务逻辑
type QAUsecase struct {
	repo QuestionRepo
	log  *log.Helper
}

// NewQAUsecase 创建问答业务逻辑实例
func NewQAUsecase(repo QuestionRepo, logger log.Logger) *QAUsecase {
	return &QAUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// CreateQuestion 创建问题
func (uc *QAUsecase) CreateQuestion(ctx context.Context, content string) (*Question, error) {
	uc.log.WithContext(ctx).Infof("CreateQuestion: %s", content)

	q := &Question{
		Content:   content,
		Status:    0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return uc.repo.Create(ctx, q)
}

// GetQuestion 获取问题详情
func (uc *QAUsecase) GetQuestion(ctx context.Context, id int64) (*Question, error) {
	uc.log.WithContext(ctx).Infof("GetQuestion: %d", id)
	return uc.repo.Get(ctx, id)
}

// ListQuestions 获取问题列表
func (uc *QAUsecase) ListQuestions(ctx context.Context, page, pageSize int) ([]*Question, int64, error) {
	uc.log.WithContext(ctx).Infof("ListQuestions: page=%d, pageSize=%d", page, pageSize)
	return uc.repo.List(ctx, page, pageSize)
}

// AnswerQuestion 回答问题（MVP 阶段使用简单的模拟回答）
func (uc *QAUsecase) AnswerQuestion(ctx context.Context, id int64) (*Question, error) {
	uc.log.WithContext(ctx).Infof("AnswerQuestion: %d", id)

	q, err := uc.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// MVP 阶段：使用简单的模拟回答逻辑
	// 后期可以接入 AI 模型（如 OpenAI、Claude 等）
	q.Answer = generateSimpleAnswer(q.Content)
	q.Status = 1
	q.UpdatedAt = time.Now()

	return uc.repo.Update(ctx, q)
}

// generateSimpleAnswer 生成简单的模拟回答
func generateSimpleAnswer(question string) string {
	// MVP 阶段的简单回答逻辑
	// 后期可以替换为真正的 AI 问答
	answers := map[string]string{
		"你好":    "你好！有什么可以帮助你的吗？",
		"hello": "Hello! How can I help you?",
	}

	if answer, ok := answers[question]; ok {
		return answer
	}

	return "这是一个智能问答系统的 MVP 版本。您的问题是：「" + question + "」。后期将接入 AI 模型提供更智能的回答。"
}

// DeleteQuestion 删除问题
func (uc *QAUsecase) DeleteQuestion(ctx context.Context, id int64) error {
	uc.log.WithContext(ctx).Infof("DeleteQuestion: %d", id)
	return uc.repo.Delete(ctx, id)
}
