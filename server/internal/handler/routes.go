package handler

import "github.com/labstack/echo/v4"

// RegisterRoutes は知恵袋 API のルートを登録する。
// 部員の確認は RequireMember で、e.Use で全体にかける。
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api")

	api.GET("/me", h.GetMe)
	api.PATCH("/me", h.UpdateMe)

	api.GET("/questions", h.ListQuestions)
	api.POST("/questions", h.CreateQuestion)
	api.GET("/questions/:questionId", h.GetQuestion)
	api.PATCH("/questions/:questionId", h.UpdateQuestion)
	api.PATCH("/questions/:questionId/status", h.UpdateQuestionStatus)
	api.POST("/questions/:questionId/answers", h.CreateAnswer)

	api.PATCH("/answers/:answerId", h.UpdateAnswer)

	// 未定義の /api/... が、画面配信用の e.File("/*") に拾われて index.html を返さないようにする。
	api.Any("/*", func(c echo.Context) error { return echo.ErrNotFound })
}
