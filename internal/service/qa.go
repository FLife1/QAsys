package service

import (
	"net/http"
	"strconv"

	"qasys/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// QAService 问答服务
type QAService struct {
	uc  *biz.QAUsecase
	log *log.Helper
}

// NewQAService 创建问答服务
func NewQAService(uc *biz.QAUsecase, logger log.Logger) *QAService {
	return &QAService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// CreateQuestionRequest 创建问题请求
type CreateQuestionRequest struct {
	Content string `json:"content"`
}

// QuestionResponse 问题响应
type QuestionResponse struct {
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	Answer    string `json:"answer"`
	Status    int32  `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ListResponse 列表响应
type ListResponse struct {
	Questions []*QuestionResponse `json:"questions"`
	Total     int64               `json:"total"`
}

// Response 通用响应
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// RegisterHTTPServer 注册 HTTP 路由
func (s *QAService) RegisterHTTPServer(srv *khttp.Server) {
	router := srv.Route("/")

	// 问答相关路由
	router.POST("/api/v1/questions", s.CreateQuestion)
	router.GET("/api/v1/questions", s.ListQuestions)
	router.GET("/api/v1/questions/{id}", s.GetQuestion)
	router.POST("/api/v1/questions/{id}/answer", s.AnswerQuestion)
	router.DELETE("/api/v1/questions/{id}", s.DeleteQuestion)

	// 健康检查
	router.GET("/health", s.Health)
}

// Health 健康检查
func (s *QAService) Health(ctx khttp.Context) error {
	return ctx.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "ok",
	})
}

// CreateQuestion 创建问题
func (s *QAService) CreateQuestion(ctx khttp.Context) error {
	var req CreateQuestionRequest
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, Response{
			Code:    -1,
			Message: "invalid request: " + err.Error(),
		})
	}

	if req.Content == "" {
		return ctx.JSON(http.StatusBadRequest, Response{
			Code:    -1,
			Message: "content is required",
		})
	}

	q, err := s.uc.CreateQuestion(ctx, req.Content)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, Response{
			Code:    -1,
			Message: err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    toQuestionResponse(q),
	})
}

// GetQuestion 获取问题
func (s *QAService) GetQuestion(ctx khttp.Context) error {
	idStr := ctx.Vars().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, Response{
			Code:    -1,
			Message: "invalid id",
		})
	}

	q, err := s.uc.GetQuestion(ctx, id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, Response{
			Code:    -1,
			Message: err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    toQuestionResponse(q),
	})
}

// ListQuestions 获取问题列表
func (s *QAService) ListQuestions(ctx khttp.Context) error {
	// 从 transport 获取原始请求
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return ctx.JSON(http.StatusInternalServerError, Response{
			Code:    -1,
			Message: "failed to get transport",
		})
	}

	// 获取查询参数
	httpTr, ok := tr.(*khttp.Transport)
	if !ok {
		return ctx.JSON(http.StatusInternalServerError, Response{
			Code:    -1,
			Message: "failed to get http transport",
		})
	}

	query := httpTr.Request().URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	pageSize, _ := strconv.Atoi(query.Get("page_size"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	questions, total, err := s.uc.ListQuestions(ctx, page, pageSize)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, Response{
			Code:    -1,
			Message: err.Error(),
		})
	}

	list := make([]*QuestionResponse, 0, len(questions))
	for _, q := range questions {
		list = append(list, toQuestionResponse(q))
	}

	return ctx.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: ListResponse{
			Questions: list,
			Total:     total,
		},
	})
}

// AnswerQuestion 回答问题
func (s *QAService) AnswerQuestion(ctx khttp.Context) error {
	idStr := ctx.Vars().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, Response{
			Code:    -1,
			Message: "invalid id",
		})
	}

	q, err := s.uc.AnswerQuestion(ctx, id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, Response{
			Code:    -1,
			Message: err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    toQuestionResponse(q),
	})
}

// DeleteQuestion 删除问题
func (s *QAService) DeleteQuestion(ctx khttp.Context) error {
	idStr := ctx.Vars().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, Response{
			Code:    -1,
			Message: "invalid id",
		})
	}

	if err := s.uc.DeleteQuestion(ctx, id); err != nil {
		return ctx.JSON(http.StatusNotFound, Response{
			Code:    -1,
			Message: err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
	})
}

// toQuestionResponse 转换为响应格式
func toQuestionResponse(q *biz.Question) *QuestionResponse {
	return &QuestionResponse{
		ID:        q.ID,
		Content:   q.Content,
		Answer:    q.Answer,
		Status:    q.Status,
		CreatedAt: q.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: q.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
