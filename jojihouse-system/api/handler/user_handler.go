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

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userPortalService      *service.UserPortalService
	adminManagementService *service.AdminManagementService
}

func NewUserHandler(userPortalService *service.UserPortalService, adminManagementService *service.AdminManagementService) *UserHandler {
	return &UserHandler{userPortalService: userPortalService, adminManagementService: adminManagementService}
}

// @Summary ユーザーを作成
// @Tags ユーザー管理
// @Description barcodeは必須です。省略するか、登録済みの値を指定すると500を返します。
// @Accept json
// @Produce json
// @Param user body request.CreateUser true "ユーザー情報"
// @Success 200 {object} object{user=response.User}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req request.CreateUser
	// リクエストの解読
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid request",
			"detail": "リクエストの形式が間違っています。",
		})
		log.Print(err)
		return
	}

	res, err := h.adminManagementService.CreateUser(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":  "Failed to create user",
			"detail": "ユーザの作成に失敗しました。",
		})
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": res})
}

// @Summary ユーザーを取得
// @Tags ユーザー管理
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Success 200 {object} response.User
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 404 {object} response.Error "ユーザーが見つからない"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	// URLパラメータから user_id を取得
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	// サービス層でユーザー情報を取得
	user, err := h.userPortalService.GetUserByID(userID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to get user",
				"detail": "ユーザ情報の取得に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	// レスポンスを返す
	c.JSON(http.StatusOK, user)
}

// @Summary ユーザー一覧を取得
// @Tags ユーザー管理
// @Description barcodeを指定した場合、usersは配列ではなく、該当するユーザー1件のオブジェクトになります。
// @Produce json
// @Param barcode query string false "バーコード"
// @Success 200 {object} object{users=[]response.User}
// @Failure 404 {object} response.Error "バーコードに対応するユーザーが見つからない"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	// クエリパラメータからbarcodeを取得
	barcode := c.Query("barcode")

	if barcode != "" {
		// サービス層でユーザー情報を取得
		user, err := h.userPortalService.GetUserByBarcode(barcode)
		if err != nil {
			switch {
			case errors.Is(err, model.ErrUserNotFound):
				c.JSON(http.StatusNotFound, gin.H{
					"title":  "User not found",
					"detail": "バーコードに対応するユーザが見つかりませんでした。",
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"title":  "Failed to get user",
					"detail": "ユーザ情報の取得に失敗しました。",
				})
			}
			log.Print(err)
			return
		}

		// レスポンスを返す
		c.JSON(http.StatusOK, gin.H{"users": user})
		return
	}

	res, err := h.userPortalService.GetAllUsers()
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "ユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to get user",
				"detail": "ユーザ情報の取得に失敗しました。",
			})
		}
		log.Print(err)
	}

	c.JSON(http.StatusOK, gin.H{"users": res})
}

// @Summary ユーザーを更新
// @Tags ユーザー管理
// @Description 指定した項目だけを更新します。
// @Accept json
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Param user body request.UpdateUser true "更新する項目"
// @Success 200 {object} object{message=string}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 404 {object} response.Error "ユーザーが見つからない"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id} [patch]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	var req request.UpdateUser
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid request",
			"detail": "リクエストの形式が間違っています。",
		})
		log.Print(err)
		return
	}

	err = h.adminManagementService.UpdateUser(userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to update user",
				"detail": "ユーザ情報の更新に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success"})
}

// @Summary ユーザーを削除
// @Tags ユーザー管理
// @Description ロールが付いているユーザーは削除できず、500を返します。
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Success 200 {object} object{message=string}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 404 {object} response.Error "ユーザーが見つからない"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	err = h.adminManagementService.DeleteUser(userID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to delete user",
				"detail": "ユーザの削除に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success"})
}

// @Summary ユーザーのロールを取得
// @Tags ユーザー管理
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Success 200 {object} object{roles=[]response.Role}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id}/roles [get]
func (h *UserHandler) GetRolesByUserID(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	res, err := h.userPortalService.GetRolesByUserID(userID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to get user roles",
				"detail": "ユーザのロール情報の取得に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"roles": res})
}

// @Summary ユーザーにロールを追加
// @Tags ユーザー管理
// @Accept json
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Param role body request.AddRole true "追加するロール"
// @Success 200 {object} object{message=string}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id}/roles [post]
func (h *UserHandler) AddRoleToUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	var req request.AddRole
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid request",
			"detail": "リクエストの形式が間違っています。",
		})
		log.Print(err)
		return
	}

	if err := h.adminManagementService.AddRoleToUser(userID, req.RoleID); err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to add role to user",
				"detail": "ユーザへのロール追加に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success"})
}

// @Summary ユーザーからロールを削除
// @Tags ユーザー管理
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Param role_id path int true "ロールID"
// @Success 200 {object} object{message=string}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id}/roles/{role_id} [delete]
func (h *UserHandler) RemoveRoleFromUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	roleID, err := strconv.Atoi(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid role ID",
			"detail": "ロールIDが誤っています。ロールIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	if err := h.adminManagementService.RemoveRoleFromUser(userID, roleID); err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to remove role",
				"detail": "ユーザのロール削除に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success"})
}

// @Summary ユーザーの入場可能回数の変更ログを取得
// @Tags ユーザー管理
// @Description 1回に最大50件を返します。
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Param last_id query string false "前回取得した最後のログID(ページネーション用)"
// @Success 200 {object} object{logs=response.Logs}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id}/logs [get]
func (h *UserHandler) GetUserLogs(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	lastID := c.Query("last_id") // クエリパラメータから lastID を取得

	remLogs, err := h.userPortalService.GetRemainingEntriesLogsByUserID(userID, lastID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":  "Failed to get remaining entries logs",
			"detail": "入場可能回数の変更ログの取得に失敗しました。",
		})
		log.Print(err)
		return
	}

	logs := response.Logs{
		RemainingEntriesLog: remLogs,
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// @Summary 入場可能回数を増減
// @Tags ユーザー管理
// @Description deltaが正なら増やし、負なら減らします。0は指定できません。
// @Accept json
// @Produce json
// @Param user_id path int true "ユーザーID"
// @Param body body request.ChangeRemainingEntries true "増減する回数と理由"
// @Success 200 {object} object{message=string}
// @Failure 400 {object} response.Error "リクエストの内容が誤っている"
// @Failure 404 {object} response.Error "ユーザーが見つからない"
// @Failure 500 {object} response.Error "サーバー内部のエラー"
// @Router /users/{user_id}/remainingentries [post]
func (h *UserHandler) ChangeRemainingEntries(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid user ID",
			"detail": "ユーザIDが誤っています。ユーザIDは整数で指定してください。",
		})
		log.Print(err)
		return
	}

	var req request.ChangeRemainingEntries
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Invalid request",
			"detail": "リクエストの形式が間違っています。",
		})
		log.Print(err)
		return
	}

	if req.Delta == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Delta must be non-zero",
			"detail": "deltaは0以外の整数を指定してください。",
		})
		return
	}

	if req.Delta > 0 {
		_, err = h.adminManagementService.IncreaseRemainingEntries(userID, req.Delta, req.Readon, req.UpdatedBy)
	} else {
		_, err = h.adminManagementService.DecreaseRemainingEntries(userID, -req.Delta, req.Readon, req.UpdatedBy)
	}

	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"title":  "User not found",
				"detail": "指定されたユーザが見つかりませんでした。",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"title":  "Failed to change remaining entries",
				"detail": "入場可能回数の変更に失敗しました。",
			})
		}
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success"})
}
