package handler

import "github.com/labstack/echo/v4"

// RegisterRoutes は知恵袋 API のルートを登録する。/api 以下はすべて部員だけが使える。
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api", h.requireMember)

	api.GET("/me", h.GetMe)
	api.PATCH("/me", h.UpdateMe)

	api.GET("/questions", h.ListQuestions)
	api.POST("/questions", h.CreateQuestion)
	api.GET("/questions/:questionId", h.GetQuestion)
	api.PATCH("/questions/:questionId", h.UpdateQuestion)
	api.PATCH("/questions/:questionId/status", h.UpdateQuestionStatus)
	api.POST("/questions/:questionId/answers", h.CreateAnswer)

	api.PATCH("/answers/:answerId", h.UpdateAnswer)
}
