package handler

import (
	"net/http"
	"strconv"

	"github.com/finance_app/backend/internal/domain"
	"github.com/finance_app/backend/internal/service"
	"github.com/finance_app/backend/pkg/appcontext"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/labstack/echo/v4"
)

type InvestmentHandler struct {
	investmentService service.InvestmentService
	linkService       service.InvestmentLinkService
}

func NewInvestmentHandler(services *service.Services) *InvestmentHandler {
	return &InvestmentHandler{investmentService: services.Investment, linkService: services.InvestmentLink}
}

// CreateInvestmentAssetRequest is the payload to add an asset to an existing
// investment account.
type CreateInvestmentAssetRequest struct {
	domain.InvestmentAssetInput

	// AddToAccountBalance adds the asset's current balance to the account
	// balance. Leave false when the asset was bought with money already in the
	// account.
	AddToAccountBalance bool `json:"add_to_account_balance"`
}

func parsePositiveIDParam(c echo.Context, name string) (int, error) {
	id, err := strconv.Atoi(c.Param(name))
	if err != nil || id <= 0 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}

// CreateAccount godoc
// @Summary      Create investment account
// @Description  Creates an account of type investment with its assets. The account initial balance is the sum of the assets' current balances.
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        account  body      domain.CreateInvestmentAccountRequest  true  "Account and assets"
// @Success      201      {object}  domain.Account
// @Failure      400      {object}  middleware.ErrorResponse
// @Failure      401      {object}  middleware.ErrorResponse
// @Failure      409      {object}  middleware.ErrorResponse
// @Router       /api/investments/accounts [post]
func (h *InvestmentHandler) CreateAccount(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	var req domain.CreateInvestmentAccountRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	account, err := h.investmentService.CreateAccount(c.Request().Context(), userID, &req)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusCreated, account)
}

// ConvertAccount godoc
// @Summary      Convert account to investment
// @Description  Turns an existing regular account into an investment account and registers its assets. The account balance is preserved unless adjust_balance is set: then the difference between the sum of the assets and the current balance is registered as appreciation or depreciation, split across the assets proportionally.
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id       path      int                                       true  "Account ID"
// @Param        request  body      domain.ConvertToInvestmentAccountRequest  true  "Assets"
// @Success      200      {object}  domain.Account
// @Failure      400      {object}  middleware.ErrorResponse
// @Failure      401      {object}  middleware.ErrorResponse
// @Failure      404      {object}  middleware.ErrorResponse
// @Failure      409      {object}  middleware.ErrorResponse
// @Router       /api/investments/accounts/{id}/convert [post]
func (h *InvestmentHandler) ConvertAccount(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	var req domain.ConvertToInvestmentAccountRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	account, err := h.investmentService.ConvertAccount(c.Request().Context(), userID, id, &req)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, account)
}

// ListAssets godoc
// @Summary      List investment assets
// @Description  Lists the user's assets with their computed summary (current balance, quantity, contributions, appreciation, dividends…).
// @Tags         investments
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        account_id  query  int  false  "Filter by investment account"
// @Success      200  {array}   domain.InvestmentAsset
// @Failure      400  {object}  middleware.ErrorResponse
// @Failure      401  {object}  middleware.ErrorResponse
// @Router       /api/investments/assets [get]
func (h *InvestmentHandler) ListAssets(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	var accountID *int
	if raw := c.QueryParam("account_id"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid account_id")
		}
		accountID = &parsed
	}

	assets, err := h.investmentService.ListAssets(c.Request().Context(), userID, accountID)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, assets)
}

// CreateAsset godoc
// @Summary      Add asset to investment account
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id     path      int                                   true  "Investment account ID"
// @Param        asset  body      handler.CreateInvestmentAssetRequest  true  "Asset"
// @Success      201    {object}  domain.InvestmentAsset
// @Failure      400    {object}  middleware.ErrorResponse
// @Failure      401    {object}  middleware.ErrorResponse
// @Failure      404    {object}  middleware.ErrorResponse
// @Failure      409    {object}  middleware.ErrorResponse
// @Router       /api/investments/accounts/{id}/assets [post]
func (h *InvestmentHandler) CreateAsset(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	accountID, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	var req CreateInvestmentAssetRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	asset, err := h.investmentService.CreateAsset(c.Request().Context(), userID, accountID, req.InvestmentAssetInput, req.AddToAccountBalance)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusCreated, asset)
}

// UpdateAsset godoc
// @Summary      Update investment asset
// @Description  Edits the asset's registration data. The account balance is not changed.
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id     path      int                          true  "Asset ID"
// @Param        asset  body      domain.InvestmentAssetInput  true  "Asset"
// @Success      200    {object}  domain.InvestmentAsset
// @Failure      400    {object}  middleware.ErrorResponse
// @Failure      401    {object}  middleware.ErrorResponse
// @Failure      404    {object}  middleware.ErrorResponse
// @Failure      409    {object}  middleware.ErrorResponse
// @Router       /api/investments/assets/{id} [put]
func (h *InvestmentHandler) UpdateAsset(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	var req domain.InvestmentAssetInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	asset, err := h.investmentService.UpdateAsset(c.Request().Context(), userID, id, req)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, asset)
}

// DeleteAsset godoc
// @Summary      Delete investment asset
// @Description  Removes the asset. Transactions registered for it are kept as regular transactions.
// @Tags         investments
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id  path  int  true  "Asset ID"
// @Success      204
// @Failure      400  {object}  middleware.ErrorResponse
// @Failure      401  {object}  middleware.ErrorResponse
// @Failure      404  {object}  middleware.ErrorResponse
// @Router       /api/investments/assets/{id} [delete]
func (h *InvestmentHandler) DeleteAsset(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	if err := h.investmentService.DeleteAsset(c.Request().Context(), userID, id); err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

// ListMovements godoc
// @Summary      List asset movements
// @Tags         investments
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id  path  int  true  "Asset ID"
// @Success      200  {array}   domain.InvestmentMovement
// @Failure      400  {object}  middleware.ErrorResponse
// @Failure      401  {object}  middleware.ErrorResponse
// @Failure      404  {object}  middleware.ErrorResponse
// @Router       /api/investments/assets/{id}/movements [get]
func (h *InvestmentHandler) ListMovements(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	movements, err := h.investmentService.ListMovements(c.Request().Context(), userID, id)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, movements)
}

// CreateMovement godoc
// @Summary      Register asset movement
// @Description  Registers an aporte (contribution, transfer from account_id), resgate (withdrawal, transfer to account_id), valorização (appreciation, income), desvalorização (depreciation, expense) or dividendo (dividend, income).
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id        path      int                                     true  "Asset ID"
// @Param        movement  body      domain.CreateInvestmentMovementRequest  true  "Movement"
// @Success      201       {object}  domain.InvestmentMovement
// @Failure      400       {object}  middleware.ErrorResponse
// @Failure      401       {object}  middleware.ErrorResponse
// @Failure      404       {object}  middleware.ErrorResponse
// @Router       /api/investments/assets/{id}/movements [post]
func (h *InvestmentHandler) CreateMovement(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	var req domain.CreateInvestmentMovementRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	movement, err := h.investmentService.CreateMovement(c.Request().Context(), userID, id, &req)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusCreated, movement)
}

// DeleteMovement godoc
// @Summary      Delete asset movement
// @Description  Deletes the movement and its backing transaction.
// @Tags         investments
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id  path  int  true  "Movement ID"
// @Success      204
// @Failure      400  {object}  middleware.ErrorResponse
// @Failure      401  {object}  middleware.ErrorResponse
// @Failure      404  {object}  middleware.ErrorResponse
// @Router       /api/investments/movements/{id} [delete]
func (h *InvestmentHandler) DeleteMovement(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	if err := h.investmentService.DeleteMovement(c.Request().Context(), userID, id); err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

// ListLinkableTransfers godoc
// @Summary      List transfers that can be linked to an asset
// @Description  Lists the transfers into (contribution) or out of (withdrawal) the asset's account that are not linked to any asset yet, e.g. made before the account was converted.
// @Tags         investments
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id  path  int  true  "Asset ID"
// @Success      200  {array}   domain.LinkableTransfer
// @Failure      400  {object}  middleware.ErrorResponse
// @Failure      401  {object}  middleware.ErrorResponse
// @Failure      404  {object}  middleware.ErrorResponse
// @Router       /api/investments/assets/{id}/linkable-transfers [get]
func (h *InvestmentHandler) ListLinkableTransfers(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	transfers, err := h.linkService.ListLinkableTransfers(c.Request().Context(), userID, id)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, transfers)
}

// LinkTransfers godoc
// @Summary      Link existing transfers to an asset
// @Description  Links existing transfers as contributions/withdrawals of the asset without creating transactions. Transfers made on or before the asset's registration move their amount out of the initial balance; remaining_is_gain classifies what is left of it as return (true) or invested principal (false).
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id       path      int                                     true  "Asset ID"
// @Param        request  body      domain.LinkInvestmentTransfersRequest  true  "Transfers to link"
// @Success      200      {object}  domain.InvestmentAsset
// @Failure      400      {object}  middleware.ErrorResponse
// @Failure      401      {object}  middleware.ErrorResponse
// @Failure      404      {object}  middleware.ErrorResponse
// @Router       /api/investments/assets/{id}/link-transfers [post]
func (h *InvestmentHandler) LinkTransfers(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	var req domain.LinkInvestmentTransfersRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	asset, err := h.linkService.LinkTransfers(c.Request().Context(), userID, id, &req)
	if err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, asset)
}

// UnlinkMovement godoc
// @Summary      Unlink a contribution/withdrawal from its asset
// @Description  Removes the movement from the asset and keeps its transfer as a plain transfer (the transaction is not deleted).
// @Tags         investments
// @Security     CookieAuth
// @Security     BearerAuth
// @Param        id  path  int  true  "Movement ID"
// @Success      204
// @Failure      400  {object}  middleware.ErrorResponse
// @Failure      401  {object}  middleware.ErrorResponse
// @Failure      404  {object}  middleware.ErrorResponse
// @Router       /api/investments/movements/{id}/unlink [post]
func (h *InvestmentHandler) UnlinkMovement(c echo.Context) error {
	userID := appcontext.GetUserIDFromContext(c.Request().Context())

	id, err := parsePositiveIDParam(c, "id")
	if err != nil {
		return err
	}

	if err := h.linkService.UnlinkMovement(c.Request().Context(), userID, id); err != nil {
		return pkgErrors.ToHTTPError(err)
	}
	return c.NoContent(http.StatusNoContent)
}
