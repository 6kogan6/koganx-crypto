package handler

import (
	"errors"
	"net/http"
	"strconv"
	"wallet-service/internal/dto"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
)

type WalletHandler interface {
	PostCreateWallet(*gin.Context)
	GetWalletByID(*gin.Context)
	GetWalletsByUserID(*gin.Context)
	GetWalletByUserIDAndAsset(*gin.Context)
}

type WalletHandlerImpl struct {
	walletService service.WalletService
}

func NewWalletHandler(walletService service.WalletService) *WalletHandlerImpl {
	return &WalletHandlerImpl{
		walletService: walletService,
	}
}

func (wh *WalletHandlerImpl) PostCreateWallet(c *gin.Context) {
	var newWalletRequest dto.WalletRequest

	if err := c.ShouldBindJSON(&newWalletRequest); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid data format")
		return
	}

	newWalletResponse, err := wh.walletService.CreateWallet(c.Request.Context(), newWalletRequest)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserID) || errors.Is(err, service.ErrInvalidAssetSymbol) {
			sendError(c, http.StatusBadRequest, err.Error())
			return
		}

		if errors.Is(err, service.ErrWalletAlreadyExists) {
			sendError(c, http.StatusConflict, err.Error())
			return
		}

		sendError(c, http.StatusInternalServerError, "Internal server error")
		return
	}

	c.IndentedJSON(http.StatusCreated, newWalletResponse)
}

func (wh *WalletHandlerImpl) GetWalletByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		sendError(c, http.StatusBadRequest, "Invalid data format")
		return
	}

	walletResponse, err := wh.walletService.GetWalletByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrWalletNotFound) {
			sendError(c, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrInvalidWalletID) {
			sendError(c, http.StatusBadRequest, err.Error())
			return
		}

		sendError(c, http.StatusInternalServerError, "Internal server error")
		return

	}

	c.IndentedJSON(http.StatusOK, walletResponse)
}

func (wh *WalletHandlerImpl) GetWalletsByUserID(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		sendError(c, http.StatusBadRequest, "Invalid data format")
		return
	}

	walletsResponses, err := wh.walletService.GetWalletsByUserID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserID) {
			sendError(c, http.StatusBadRequest, err.Error())
			return
		}

		sendError(c, http.StatusInternalServerError, "Internal server error")
		return

	}

	c.IndentedJSON(http.StatusOK, walletsResponses)
}

func (wh *WalletHandlerImpl) GetWalletByUserIDAndAsset(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		sendError(c, http.StatusBadRequest, "Invalid data format")
		return
	}

	assetSymbol := c.Param("asset_symbol")

	walletResponse, err := wh.walletService.GetWalletByUserAndAsset(c.Request.Context(), userID, assetSymbol)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserID) || errors.Is(err, service.ErrInvalidAssetSymbol) {
			sendError(c, http.StatusBadRequest, err.Error())
			return
		}

		if errors.Is(err, service.ErrWalletNotFound) {
			sendError(c, http.StatusNotFound, err.Error())
			return
		}

		sendError(c, http.StatusInternalServerError, "Internal server error")
		return
	}

	c.IndentedJSON(http.StatusOK, walletResponse)
}
