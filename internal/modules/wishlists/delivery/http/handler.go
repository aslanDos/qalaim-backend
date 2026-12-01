package http

import (
	"context"
	"errors"

	"qalaim-backend/internal/modules/wishlists/application/command"
	"qalaim-backend/internal/modules/wishlists/application/query"
	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

// Handler implements wishlists HTTP endpoints using the generated StrictServerInterface types.
type Handler struct {
	createWishlist *command.CreateWishlistHandler
	updateWishlist *command.UpdateWishlistHandler
	deleteWishlist *command.DeleteWishlistHandler
	shareWishlist  *command.ShareWishlistHandler
	addItem        *command.AddWishlistItemHandler
	updateItem     *command.UpdateWishlistItemHandler
	removeItem     *command.RemoveWishlistItemHandler
	reserveItem    *command.ReserveWishlistItemHandler
	listWishlists  *query.ListWishlistsHandler
	getWishlist    *query.GetWishlistHandler
}

// NewHandler constructs a wishlists HTTP Handler.
func NewHandler(
	createWishlist *command.CreateWishlistHandler,
	updateWishlist *command.UpdateWishlistHandler,
	deleteWishlist *command.DeleteWishlistHandler,
	shareWishlist *command.ShareWishlistHandler,
	addItem *command.AddWishlistItemHandler,
	updateItem *command.UpdateWishlistItemHandler,
	removeItem *command.RemoveWishlistItemHandler,
	reserveItem *command.ReserveWishlistItemHandler,
	listWishlists *query.ListWishlistsHandler,
	getWishlist *query.GetWishlistHandler,
) *Handler {
	return &Handler{
		createWishlist: createWishlist,
		updateWishlist: updateWishlist,
		deleteWishlist: deleteWishlist,
		shareWishlist:  shareWishlist,
		addItem:        addItem,
		updateItem:     updateItem,
		removeItem:     removeItem,
		reserveItem:    reserveItem,
		listWishlists:  listWishlists,
		getWishlist:    getWishlist,
	}
}

// ListWishlists handles GET /api/v1/wishlists.
func (h *Handler) ListWishlists(ctx context.Context, _ generated.ListWishlistsRequestObject) (generated.ListWishlistsResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.ListWishlists401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	wishlists, err := h.listWishlists.ByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	out := make([]generated.Wishlist, 0, len(wishlists))
	for _, w := range wishlists {
		out = append(out, toWishlist(w))
	}
	return generated.ListWishlists200JSONResponse{Wishlists: out}, nil
}

// CreateWishlist handles POST /api/v1/wishlists.
func (h *Handler) CreateWishlist(ctx context.Context, req generated.CreateWishlistRequestObject) (generated.CreateWishlistResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.CreateWishlist401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.CreateWishlist400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	w, err := h.createWishlist.Handle(ctx, command.CreateWishlistCommand{
		UserID:                userID,
		Title:                 req.Body.Title,
		Description:           derefString(req.Body.Description),
		HideReservedFromOwner: derefBool(req.Body.HideReservedFromOwner),
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrWishlistAlreadyExists):
			return generated.CreateWishlist409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "A wishlist with this title already exists."),
			}, nil
		case isValidationError(err):
			return generated.CreateWishlist422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.CreateWishlist201JSONResponse(toWishlist(w)), nil
}

// GetWishlist handles GET /api/v1/wishlists/{wishlistId}.
func (h *Handler) GetWishlist(ctx context.Context, req generated.GetWishlistRequestObject) (generated.GetWishlistResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.GetWishlist401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	detail, err := h.getWishlist.ByID(ctx, req.WishlistId, userID, query.WishlistViewOptions{
		Status: statusPtrToStringPtr(req.Params.Status),
		Sort:   sortPtrToStringPtr(req.Params.Sort),
	})
	if err != nil {
		if errors.Is(err, domain.ErrWishlistNotFound) {
			return generated.GetWishlist404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist not found."),
			}, nil
		}
		return nil, err
	}

	return generated.GetWishlist200JSONResponse(toWishlistDetail(detail)), nil
}

// GetSharedWishlist handles GET /api/v1/wishlists/shared/{token} (public read-only).
func (h *Handler) GetSharedWishlist(ctx context.Context, req generated.GetSharedWishlistRequestObject) (generated.GetSharedWishlistResponseObject, error) {
	detail, err := h.getWishlist.ByShareToken(ctx, req.Token)
	if err != nil {
		if errors.Is(err, domain.ErrWishlistNotFound) {
			return generated.GetSharedWishlist404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Shared wishlist not found."),
			}, nil
		}
		return nil, err
	}

	return generated.GetSharedWishlist200JSONResponse(toSharedWishlist(detail)), nil
}

// ReserveSharedWishlistItem handles POST /api/v1/wishlists/shared/{token}/items/{itemId}/reserve.
func (h *Handler) ReserveSharedWishlistItem(ctx context.Context, req generated.ReserveSharedWishlistItemRequestObject) (generated.ReserveSharedWishlistItemResponseObject, error) {
	var guestName string
	if req.Body != nil {
		guestName = derefString(req.Body.GuestName)
	}

	res, err := h.reserveItem.Reserve(ctx, req.Token, req.ItemId, guestName)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrWishlistNotFound), errors.Is(err, domain.ErrWishlistItemNotFound), errors.Is(err, domain.ErrCatalogItemNotFound):
			return generated.ReserveSharedWishlistItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Shared wishlist item not found."),
			}, nil
		case errors.Is(err, domain.ErrWishlistItemNotAvailable):
			return generated.ReserveSharedWishlistItem409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "This item is already reserved or purchased."),
			}, nil
		case isValidationError(err):
			return generated.ReserveSharedWishlistItem422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.ReserveSharedWishlistItem200JSONResponse{
		Item:             toWishlistItem(res.Item),
		ReservationToken: res.ReservationToken,
	}, nil
}

// CancelSharedWishlistItemReservation handles DELETE /api/v1/wishlists/shared/{token}/items/{itemId}/reserve.
func (h *Handler) CancelSharedWishlistItemReservation(ctx context.Context, req generated.CancelSharedWishlistItemReservationRequestObject) (generated.CancelSharedWishlistItemReservationResponseObject, error) {
	err := h.reserveItem.Cancel(ctx, req.Token, req.ItemId, req.Params.XReservationToken)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidReservationToken):
			return generated.CancelSharedWishlistItemReservation401ApplicationProblemPlusJSONResponse{
				UnauthorizedApplicationProblemPlusJSONResponse: generated.UnauthorizedApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.Unauthorized("Invalid reservation token.")),
				),
			}, nil
		case errors.Is(err, domain.ErrWishlistNotFound), errors.Is(err, domain.ErrWishlistItemNotFound):
			return generated.CancelSharedWishlistItemReservation404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Shared wishlist item not found."),
			}, nil
		case errors.Is(err, domain.ErrWishlistItemNotReserved):
			return generated.CancelSharedWishlistItemReservation409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "This item is not currently reserved."),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.CancelSharedWishlistItemReservation204Response{}, nil
}

// UpdateWishlist handles PATCH /api/v1/wishlists/{wishlistId}.
func (h *Handler) UpdateWishlist(ctx context.Context, req generated.UpdateWishlistRequestObject) (generated.UpdateWishlistResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.UpdateWishlist401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.UpdateWishlist400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	w, err := h.updateWishlist.Handle(ctx, command.UpdateWishlistCommand{
		ID:                    req.WishlistId,
		UserID:                userID,
		Title:                 req.Body.Title,
		Description:           req.Body.Description,
		HideReservedFromOwner: req.Body.HideReservedFromOwner,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrWishlistNotFound):
			return generated.UpdateWishlist404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist not found."),
			}, nil
		case errors.Is(err, domain.ErrWishlistAlreadyExists):
			return generated.UpdateWishlist409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "A wishlist with this title already exists."),
			}, nil
		case isValidationError(err):
			return generated.UpdateWishlist422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.UpdateWishlist200JSONResponse(toWishlist(w)), nil
}

// DeleteWishlist handles DELETE /api/v1/wishlists/{wishlistId}.
func (h *Handler) DeleteWishlist(ctx context.Context, req generated.DeleteWishlistRequestObject) (generated.DeleteWishlistResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.DeleteWishlist401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	if err := h.deleteWishlist.Handle(ctx, req.WishlistId, userID); err != nil {
		if errors.Is(err, domain.ErrWishlistNotFound) {
			return generated.DeleteWishlist404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist not found."),
			}, nil
		}
		return nil, err
	}

	return generated.DeleteWishlist204Response{}, nil
}

// EnableWishlistShare handles POST /api/v1/wishlists/{wishlistId}/share.
func (h *Handler) EnableWishlistShare(ctx context.Context, req generated.EnableWishlistShareRequestObject) (generated.EnableWishlistShareResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.EnableWishlistShare401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	w, err := h.shareWishlist.Enable(ctx, req.WishlistId, userID)
	if err != nil {
		if errors.Is(err, domain.ErrWishlistNotFound) {
			return generated.EnableWishlistShare404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist not found."),
			}, nil
		}
		return nil, err
	}

	return generated.EnableWishlistShare200JSONResponse(toWishlist(w)), nil
}

// DisableWishlistShare handles DELETE /api/v1/wishlists/{wishlistId}/share.
func (h *Handler) DisableWishlistShare(ctx context.Context, req generated.DisableWishlistShareRequestObject) (generated.DisableWishlistShareResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.DisableWishlistShare401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	if err := h.shareWishlist.Disable(ctx, req.WishlistId, userID); err != nil {
		if errors.Is(err, domain.ErrWishlistNotFound) {
			return generated.DisableWishlistShare404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist not found."),
			}, nil
		}
		return nil, err
	}

	return generated.DisableWishlistShare204Response{}, nil
}

// AddWishlistItem handles POST /api/v1/wishlists/{wishlistId}/items.
func (h *Handler) AddWishlistItem(ctx context.Context, req generated.AddWishlistItemRequestObject) (generated.AddWishlistItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.AddWishlistItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.AddWishlistItem400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	detail, err := h.addItem.Handle(ctx, command.AddWishlistItemCommand{
		WishlistID:    req.WishlistId,
		UserID:        userID,
		CatalogItemID: req.Body.CatalogItemId,
		Status:        statusPtrToStringPtr(req.Body.Status),
		Priority:      priorityPtrToStringPtr(req.Body.Priority),
		Note:          derefString(req.Body.Note),
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrWishlistNotFound):
			return generated.AddWishlistItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist not found."),
			}, nil
		case errors.Is(err, domain.ErrCatalogItemNotFound):
			return generated.AddWishlistItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Catalog item not found."),
			}, nil
		case errors.Is(err, domain.ErrWishlistItemAlreadyExists):
			return generated.AddWishlistItem409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "Catalog item is already in this wishlist."),
			}, nil
		case isValidationError(err):
			return generated.AddWishlistItem422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.AddWishlistItem201JSONResponse(toWishlistItem(detail)), nil
}

// UpdateWishlistItem handles PATCH /api/v1/wishlists/{wishlistId}/items/{itemId}.
func (h *Handler) UpdateWishlistItem(ctx context.Context, req generated.UpdateWishlistItemRequestObject) (generated.UpdateWishlistItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.UpdateWishlistItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.UpdateWishlistItem400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	detail, err := h.updateItem.Handle(ctx, command.UpdateWishlistItemCommand{
		ID:         req.ItemId,
		WishlistID: req.WishlistId,
		UserID:     userID,
		Status:     statusPtrToStringPtr(req.Body.Status),
		Priority:   priorityPtrToStringPtr(req.Body.Priority),
		Note:       req.Body.Note,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrWishlistNotFound), errors.Is(err, domain.ErrWishlistItemNotFound), errors.Is(err, domain.ErrCatalogItemNotFound):
			return generated.UpdateWishlistItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist item not found."),
			}, nil
		case isValidationError(err):
			return generated.UpdateWishlistItem422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.UpdateWishlistItem200JSONResponse(toWishlistItem(detail)), nil
}

// RemoveWishlistItem handles DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}.
func (h *Handler) RemoveWishlistItem(ctx context.Context, req generated.RemoveWishlistItemRequestObject) (generated.RemoveWishlistItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.RemoveWishlistItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	if err := h.removeItem.Handle(ctx, req.ItemId, req.WishlistId, userID); err != nil {
		if errors.Is(err, domain.ErrWishlistItemNotFound) {
			return generated.RemoveWishlistItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Wishlist item not found."),
			}, nil
		}
		return nil, err
	}

	return generated.RemoveWishlistItem204Response{}, nil
}

func isValidationError(err error) bool {
	return errors.Is(err, domain.ErrInvalidWishlistTitle) ||
		errors.Is(err, domain.ErrInvalidDescription) ||
		errors.Is(err, domain.ErrInvalidItemStatus) ||
		errors.Is(err, domain.ErrInvalidOwnerItemStatus) ||
		errors.Is(err, domain.ErrInvalidItemPriority) ||
		errors.Is(err, domain.ErrInvalidNote) ||
		errors.Is(err, domain.ErrInvalidGuestName) ||
		errors.Is(err, domain.ErrInvalidSort)
}

func unauthorizedProb(ctx context.Context) generated.UnauthorizedApplicationProblemPlusJSONResponse {
	return generated.UnauthorizedApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.Unauthorized("Authentication is required.")),
	)
}

func badRequestProb(ctx context.Context, detail string) generated.BadRequestApplicationProblemPlusJSONResponse {
	return generated.BadRequestApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.BadRequest(detail)),
	)
}

func notFoundProb(ctx context.Context, detail string) generated.NotFoundApplicationProblemPlusJSONResponse {
	return generated.NotFoundApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.NotFound(detail)),
	)
}

func conflictProb(ctx context.Context, detail string) generated.ConflictApplicationProblemPlusJSONResponse {
	return generated.ConflictApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.Conflict(detail)),
	)
}

func validationProb(ctx context.Context, detail string) generated.ValidationFailedApplicationProblemPlusJSONResponse {
	return generated.ValidationFailedApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.ValidationFailed(detail)),
	)
}
