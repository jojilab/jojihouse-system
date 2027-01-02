package handler

import (
	"errors"
	"jojihouse-system/api/model/request"
	"jojihouse-system/api/model/response"
	"jojihouse-system/internal/model"
	"jojihouse-system/internal/service"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type EntranceHandler struct {
	entranceService   *service.EntranceService
	userPortalService *service.UserPortalService
}

func NewEntranceHandler(entranceService *service.EntranceService, userPortalService *service.UserPortalService) *EntranceHandler {
	return &EntranceHandler{entranceService: entranceService, userPortalService: userPortalService}
}

// @Summary 入退室を記録
// @Tags 入退室管理
// @Description typeがautoの場合、在室中なら退室、それ以外なら入室として記録します。
// @Accept json
// @Produce json
// @Param entrance body request.Entrance true "打刻内容"
// @Success 200 {object} object{entrance_log=response.Entrance}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 404 {object} response.Error "バーコードに対応するユーザーが見つからない"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /entrance [post]
func (h *EntranceHandler) RecordEntrance(c *gin.Context) {
	var req request.Entrance
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid request",
			"detail": "リクエストの形式が間違っています。",
		})
		log.Print(err)
		return
	}

	var response response.Entrance
	var err error

	// autoの場合
	if req.Type == "auto" {
		// ユーザーの在室を確認
		isCurrent, err := h.userPortalService.IsCurrentUserByBarcode(req.Barcode)
		if err != nil {
			switch {
			case errors.Is(err, model.ErrUserNotFound):
				c.JSON(http.StatusNotFound, gin.H{
					"title":  "User not found",
					"detail": "バーコードに対応するユーザが見つかりませんでした。",
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"title":  "Failed to check current user",
					"detail": "ユーザが在室しているかを確認できませんでした。通常は起こり得ないエラーなので、管理者に連絡してください。",
				})
			}
			log.Print(err)
			return
		}
		if isCurrent {
			req.Type = "exit"
		} else {
			req.Type = "entry"
		}
	}

	switch req.Type {
	case "entry":
		response, err = h.entranceService.EnterUser(req.Barcode)
		if err != nil {
			switch {
			case errors.Is(err, model.ErrUserNotFound):
				c.JSON(http.StatusNotFound, gin.H{
					"title":  "User not found",
					"detail": "バーコードに対応するユーザが見つかりませんでした。",
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"title":  "Failed to record entry",
					"detail": "入室の記録に失敗しました。",
				})
			}
			log.Print(err)
			return
		}
	case "exit":
		response, err = h.entranceService.ExitUser(req.Barcode)
		if err != nil {
			switch {
			case errors.Is(err, model.ErrUserNotFound):
				c.JSON(http.StatusNotFound, gin.H{
					"title":  "User not found",
					"detail": "バーコードに対応するユーザが見つかりませんでした。",
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"title":  "Failed to record exit",
					"detail": "退室の記録に失敗しました。",
				})
			}
			log.Print(err)
			return
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid type",
			"detail": "typeは「entry」「exit」「auto」のいずれかで指定してください。",
		})
		log.Print("Invalid type. " + req.Type)
		return
	}

	c.JSON(http.StatusOK, gin.H{"entrance_log": response})
}

// @Summary 在室メンバーを取得
// @Tags 入退室管理
// @Produce json
// @Success 200 {object} object{current_users=[]model.CurrentUser}
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /entrance/current [get]
func (h *EntranceHandler) GetCurrentUsers(c *gin.Context) {
	currentUsers, err := h.userPortalService.GetCurrentUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":  "Failed to get current users",
			"detail": "現在ハウス内にいるユーザーの取得に失敗しました。",
		})
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"current_users": currentUsers})
}

// @Summary 入退室ログを取得
// @Tags 入退室管理
// @Description 新しい順に返します。
// @Produce json
// @Param last_id query string false "前回取得した最後のログID(ページネーション用)"
// @Param limit query int false "取得件数(最大50)" default(10)
// @Param date query string false "対象日(YYYY-MM-DD)。UTCの日付として扱うため、日本時間では9時から翌日9時までが対象"
// @Success 200 {object} object{access_logs=[]response.AccessLog}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /entrance/logs [get]
func (h *EntranceHandler) GetAccessLogs(c *gin.Context) {
	lastID := c.Query("last_id") // クエリパラメータから lastID を取得
	limitStr := c.Query("limit") // クエリパラメータから limit を取得

	// デフォルトの取得件数を設定（limit が指定されていなければ 10）
	limit := int64(10)
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil && parsedLimit > 0 {
			limit = int64(parsedLimit)
		}
	}

	dateStr := c.Query("date")

	var date time.Time
	var err error

	// 日付のバリデーション（YYYY-MM-DD の形式）
	if dateStr != "" {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"title":  "Invalid date format",
				"detail": "dateはYYYY-MM-DD形式で指定してください。",
			})
			log.Print(err)
			return
		}
	}

	options := model.AccessLogFilter{
		Limit:     limit,
		DayBefore: date,
		DayAfter:  date,
	}

	accessLogs, err := h.userPortalService.GetAccessLogsByAnyFilter(lastID, options)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":  "Failed to get access log",
			"detail": "入退室ログの取得に失敗しました。",
		})
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_logs": accessLogs})
}

// @Summary ユーザーの入退室ログを取得
// @Tags 入退室管理
// @Description 新しい順に返します。
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Param last_id query string false "前回取得した最後のログID(ページネーション用)"
// @Param limit query int false "取得件数(最大50)" default(10)
// @Success 200 {object} object{access_logs=[]response.AccessLog}
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /entrance/logs/{user_id} [get]
func (h *EntranceHandler) GetAccessLogsByUserID(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	lastID := c.Query("last_id") // クエリパラメータから lastID を取得
	limitStr := c.Query("limit") // クエリパラメータから limit を取得

	// デフォルトの取得件数を設定（limit が指定されていなければ 10）
	limit := int64(10)
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil && parsedLimit > 0 {
			limit = int64(parsedLimit)
		}
	}

	options := model.AccessLogFilter{
		Limit:  limit,
		UserID: userID,
	}

	accessLogs, err := h.userPortalService.GetAccessLogsByAnyFilter(lastID, options)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":  "Failed to get access log",
			"detail": "入退室ログの取得に失敗しました。",
		})
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_logs": accessLogs})
}
