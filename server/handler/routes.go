package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// RegisterRoutes は知恵袋 API のルートを登録する。
// 部員の確認は RequireMember で、e.Use で全体にかける。
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api")
	// GET の応答には閲覧者ごとのデータが含まれるため、キャッシュへの保存を禁止する。
	api.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Method == http.MethodGet {
				c.Response().Header().Set(echo.HeaderCacheControl, "private, no-store")
			}
			return next(c)
		}
	})

	api.GET("/me", h.GetMe)
	api.PATCH("/me", h.UpdateMe)
	api.GET("/me/interests", h.ListMyInterests)
	api.GET("/members/:traqId", h.GetMember)

	api.GET("/tags", h.ListTags)
	api.GET("/authors", h.ListAuthors)
	api.GET("/stamps", h.ListStamps)
	api.GET("/stamps/:stampId/image", h.GetStampImage)

	api.POST("/files", h.UploadFile)
	api.GET("/files/:fileId", h.GetFile)
	api.GET("/files/:fileId/meta", h.GetFileMeta)
	api.DELETE("/files/:fileId", h.DeleteFile)

	api.GET("/questions", h.ListQuestions)
	api.POST("/questions", h.CreateQuestion)
	api.GET("/questions/:questionId", h.GetQuestion)
	api.PATCH("/questions/:questionId", h.UpdateQuestion)
	api.PUT("/questions/:questionId/tags", h.ReplaceQuestionTags)
	api.POST("/questions/:questionId/close", h.CloseQuestion)
	api.POST("/questions/:questionId/interest", h.AddQuestionInterest)
	api.DELETE("/questions/:questionId/interest", h.RemoveQuestionInterest)
	api.POST("/questions/:questionId/read", h.MarkQuestionRead)
	api.POST("/questions/:questionId/stamps/:stampId", h.AddQuestionStamp)
	api.DELETE("/questions/:questionId/stamps/:stampId", h.RemoveQuestionStamp)
	api.POST("/questions/:questionId/answers", h.CreateAnswer)

	api.PATCH("/answers/:answerId", h.UpdateAnswer)
	api.POST("/answers/:answerId/heart", h.AddAnswerHeart)
	api.DELETE("/answers/:answerId/heart", h.RemoveAnswerHeart)
	api.POST("/answers/:answerId/stamps/:stampId", h.AddAnswerStamp)
	api.DELETE("/answers/:answerId/stamps/:stampId", h.RemoveAnswerStamp)

	// 未定義の /api/... が、画面配信用の e.File("/*") に拾われて index.html を返さないようにする。
	api.Any("/*", func(c echo.Context) error { return echo.ErrNotFound })
}
