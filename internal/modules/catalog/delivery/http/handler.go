package http

import (
	"context"
	"errors"
	"io"

	"qalaim-backend/internal/modules/catalog/application/command"
	"qalaim-backend/internal/modules/catalog/application/query"
	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

// Handler implements catalog HTTP endpoints using the generated StrictServerInterface types.
type Handler struct {
	createCategory *command.CreateCategoryHandler
	updateCategory *command.UpdateCategoryHandler
	deleteCategory *command.DeleteCategoryHandler
	getCategory    *query.GetCategoryHandler
	listCategories *query.ListCategoriesHandler

	createItem  *command.CreateItemHandler
	updateItem  *command.UpdateItemHandler
	deleteItem  *command.DeleteItemHandler
	getItem     *query.GetItemHandler
	listItems   *query.ListItemsHandler
	uploadImage *command.UploadImageHandler
	previewLink *query.PreviewLinkHandler
}

// NewHandler constructs a catalog HTTP Handler.
func NewHandler(
	createCategory *command.CreateCategoryHandler,
	updateCategory *command.UpdateCategoryHandler,
	deleteCategory *command.DeleteCategoryHandler,
	getCategory *query.GetCategoryHandler,
	listCategories *query.ListCategoriesHandler,
	createItem *command.CreateItemHandler,
	updateItem *command.UpdateItemHandler,
	deleteItem *command.DeleteItemHandler,
	getItem *query.GetItemHandler,
	listItems *query.ListItemsHandler,
	uploadImage *command.UploadImageHandler,
	previewLink *query.PreviewLinkHandler,
) *Handler {
	return &Handler{
		createCategory: createCategory,
		updateCategory: updateCategory,
		deleteCategory: deleteCategory,
		getCategory:    getCategory,
		listCategories: listCategories,
		createItem:     createItem,
		updateItem:     updateItem,
		deleteItem:     deleteItem,
		getItem:        getItem,
		listItems:      listItems,
		uploadImage:    uploadImage,
		previewLink:    previewLink,
	}
}

// ListCatalogCategories handles GET /api/v1/catalog/categories.
func (h *Handler) ListCatalogCategories(ctx context.Context, _ generated.ListCatalogCategoriesRequestObject) (generated.ListCatalogCategoriesResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.ListCatalogCategories401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	categories, err := h.listCategories.ByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	out := make([]generated.CatalogCategory, 0, len(categories))
	for _, c := range categories {
		out = append(out, toCatalogCategory(c))
	}
	return generated.ListCatalogCategories200JSONResponse{Categories: out}, nil
}

// CreateCatalogCategory handles POST /api/v1/catalog/categories.
func (h *Handler) CreateCatalogCategory(ctx context.Context, req generated.CreateCatalogCategoryRequestObject) (generated.CreateCatalogCategoryResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.CreateCatalogCategory401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.CreateCatalogCategory400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	cat, err := h.createCategory.Handle(ctx, command.CreateCategoryCommand{
		UserID:      userID,
		Name:        req.Body.Name,
		Description: derefString(req.Body.Description),
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrCategoryAlreadyExists):
			return generated.CreateCatalogCategory409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "A category with this name already exists."),
			}, nil
		case isValidationError(err):
			return generated.CreateCatalogCategory422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.CreateCatalogCategory201JSONResponse(toCatalogCategory(cat)), nil
}

// GetCatalogCategory handles GET /api/v1/catalog/categories/{categoryId}.
func (h *Handler) GetCatalogCategory(ctx context.Context, req generated.GetCatalogCategoryRequestObject) (generated.GetCatalogCategoryResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.GetCatalogCategory401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	cat, err := h.getCategory.ByID(ctx, req.CategoryId, userID)
	if err != nil {
		if errors.Is(err, domain.ErrCategoryNotFound) {
			return generated.GetCatalogCategory404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Category not found."),
			}, nil
		}
		return nil, err
	}

	return generated.GetCatalogCategory200JSONResponse(toCatalogCategory(cat)), nil
}

// UpdateCatalogCategory handles PATCH /api/v1/catalog/categories/{categoryId}.
func (h *Handler) UpdateCatalogCategory(ctx context.Context, req generated.UpdateCatalogCategoryRequestObject) (generated.UpdateCatalogCategoryResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.UpdateCatalogCategory401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.UpdateCatalogCategory400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	cat, err := h.updateCategory.Handle(ctx, command.UpdateCategoryCommand{
		ID:          req.CategoryId,
		UserID:      userID,
		Name:        req.Body.Name,
		Description: req.Body.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrCategoryNotFound):
			return generated.UpdateCatalogCategory404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Category not found."),
			}, nil
		case errors.Is(err, domain.ErrCategoryAlreadyExists):
			return generated.UpdateCatalogCategory409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: conflictProb(ctx, "A category with this name already exists."),
			}, nil
		case isValidationError(err):
			return generated.UpdateCatalogCategory422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.UpdateCatalogCategory200JSONResponse(toCatalogCategory(cat)), nil
}

// DeleteCatalogCategory handles DELETE /api/v1/catalog/categories/{categoryId}.
func (h *Handler) DeleteCatalogCategory(ctx context.Context, req generated.DeleteCatalogCategoryRequestObject) (generated.DeleteCatalogCategoryResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.DeleteCatalogCategory401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	if err := h.deleteCategory.Handle(ctx, req.CategoryId, userID); err != nil {
		if errors.Is(err, domain.ErrCategoryNotFound) {
			return generated.DeleteCatalogCategory404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Category not found."),
			}, nil
		}
		return nil, err
	}

	return generated.DeleteCatalogCategory204Response{}, nil
}

// ListCatalogItems handles GET /api/v1/catalog/items.
func (h *Handler) ListCatalogItems(ctx context.Context, req generated.ListCatalogItemsRequestObject) (generated.ListCatalogItemsResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.ListCatalogItems401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	res, err := h.listItems.Handle(ctx, query.ListItemsQuery{
		UserID:        userID,
		CategoryID:    req.Params.CategoryId,
		Uncategorized: derefBool(req.Params.Uncategorized),
		Store:         req.Params.Store,
		Query:         req.Params.Q,
		Limit:         req.Params.Limit,
		Offset:        req.Params.Offset,
	})
	if err != nil {
		if isValidationError(err) {
			return generated.ListCatalogItems422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		}
		return nil, err
	}

	items := make([]generated.CatalogItem, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toCatalogItem(item))
	}

	return generated.ListCatalogItems200JSONResponse{
		Items:  items,
		Total:  res.Total,
		Limit:  res.Limit,
		Offset: res.Offset,
	}, nil
}

// CreateCatalogItem handles POST /api/v1/catalog/items.
func (h *Handler) CreateCatalogItem(ctx context.Context, req generated.CreateCatalogItemRequestObject) (generated.CreateCatalogItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.CreateCatalogItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.CreateCatalogItem400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	item, err := h.createItem.Handle(ctx, command.CreateItemCommand{
		UserID:     userID,
		CategoryID: req.Body.CategoryId,
		Title:      req.Body.Title,
		URL:        derefString(req.Body.Url),
		PriceMinor: req.Body.PriceMinor,
		Currency:   req.Body.Currency,
		Store:      derefString(req.Body.Store),
		ImageURL:   derefString(req.Body.ImageUrl),
		Notes:      derefString(req.Body.Notes),
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrCategoryNotFound):
			return generated.CreateCatalogItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Category not found."),
			}, nil
		case isValidationError(err):
			return generated.CreateCatalogItem422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.CreateCatalogItem201JSONResponse(toCatalogItem(item)), nil
}

// GetCatalogItem handles GET /api/v1/catalog/items/{itemId}.
func (h *Handler) GetCatalogItem(ctx context.Context, req generated.GetCatalogItemRequestObject) (generated.GetCatalogItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.GetCatalogItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	item, err := h.getItem.ByID(ctx, req.ItemId, userID)
	if err != nil {
		if errors.Is(err, domain.ErrItemNotFound) {
			return generated.GetCatalogItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Catalog item not found."),
			}, nil
		}
		return nil, err
	}

	return generated.GetCatalogItem200JSONResponse(toCatalogItem(item)), nil
}

// UpdateCatalogItem handles PATCH /api/v1/catalog/items/{itemId}.
func (h *Handler) UpdateCatalogItem(ctx context.Context, req generated.UpdateCatalogItemRequestObject) (generated.UpdateCatalogItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.UpdateCatalogItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.UpdateCatalogItem400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	item, err := h.updateItem.Handle(ctx, command.UpdateItemCommand{
		ID:            req.ItemId,
		UserID:        userID,
		CategoryID:    req.Body.CategoryId,
		ClearCategory: derefBool(req.Body.ClearCategory),
		Title:         req.Body.Title,
		URL:           req.Body.Url,
		PriceMinor:    req.Body.PriceMinor,
		Currency:      req.Body.Currency,
		ClearPrice:    derefBool(req.Body.ClearPrice),
		Store:         req.Body.Store,
		ImageURL:      req.Body.ImageUrl,
		Notes:         req.Body.Notes,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrItemNotFound):
			return generated.UpdateCatalogItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Catalog item not found."),
			}, nil
		case errors.Is(err, domain.ErrCategoryNotFound):
			return generated.UpdateCatalogItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Category not found."),
			}, nil
		case isValidationError(err):
			return generated.UpdateCatalogItem422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.UpdateCatalogItem200JSONResponse(toCatalogItem(item)), nil
}

// DeleteCatalogItem handles DELETE /api/v1/catalog/items/{itemId}.
func (h *Handler) DeleteCatalogItem(ctx context.Context, req generated.DeleteCatalogItemRequestObject) (generated.DeleteCatalogItemResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.DeleteCatalogItem401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}

	if err := h.deleteItem.Handle(ctx, req.ItemId, userID); err != nil {
		if errors.Is(err, domain.ErrItemNotFound) {
			return generated.DeleteCatalogItem404ApplicationProblemPlusJSONResponse{
				NotFoundApplicationProblemPlusJSONResponse: notFoundProb(ctx, "Catalog item not found."),
			}, nil
		}
		return nil, err
	}

	return generated.DeleteCatalogItem204Response{}, nil
}

// UploadCatalogImage handles POST /api/v1/catalog/images.
func (h *Handler) UploadCatalogImage(ctx context.Context, req generated.UploadCatalogImageRequestObject) (generated.UploadCatalogImageResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.UploadCatalogImage401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.UploadCatalogImage400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Multipart form body is required."),
		}, nil
	}

	var fileReader io.Reader
	for {
		part, err := req.Body.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return generated.UploadCatalogImage400ApplicationProblemPlusJSONResponse{
				BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Invalid multipart form data."),
			}, nil
		}
		if part.FormName() == "file" {
			fileReader = part
			break
		}
		_ = part.Close()
	}

	if fileReader == nil {
		return generated.UploadCatalogImage400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Form field 'file' is required."),
		}, nil
	}

	res, err := h.uploadImage.Handle(ctx, command.UploadImageCommand{
		UserID: userID,
		Body:   fileReader,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrImageStorageDisabled):
			return generated.UploadCatalogImage503ApplicationProblemPlusJSONResponse{
				ServiceUnavailableApplicationProblemPlusJSONResponse: serviceUnavailableProb(ctx, "Image storage is not configured."),
			}, nil
		case isValidationError(err):
			return generated.UploadCatalogImage422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.UploadCatalogImage201JSONResponse{
		Key:         res.Key,
		Url:         res.URL,
		ContentType: res.ContentType,
		Size:        res.Size,
	}, nil
}

// PreviewCatalogLink handles POST /api/v1/catalog/preview.
func (h *Handler) PreviewCatalogLink(ctx context.Context, req generated.PreviewCatalogLinkRequestObject) (generated.PreviewCatalogLinkResponseObject, error) {
	if _, ok := middleware.UserIDFromContext(ctx); !ok {
		return generated.PreviewCatalogLink401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: unauthorizedProb(ctx),
		}, nil
	}
	if req.Body == nil {
		return generated.PreviewCatalogLink400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: badRequestProb(ctx, "Request body is required."),
		}, nil
	}

	res, err := h.previewLink.Handle(ctx, req.Body.Url)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidURL), errors.Is(err, domain.ErrPreviewBlockedURL):
			return generated.PreviewCatalogLink422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: validationProb(ctx, err.Error()),
			}, nil
		case errors.Is(err, domain.ErrPreviewFetchFailed):
			return generated.PreviewCatalogLink502ApplicationProblemPlusJSONResponse{
				BadGatewayApplicationProblemPlusJSONResponse: badGatewayProb(ctx, "Failed to fetch product metadata from the provided URL."),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.PreviewCatalogLink200JSONResponse{
		Url:        res.URL,
		Title:      res.Title,
		Store:      res.Store,
		ImageUrl:   res.ImageURL,
		PriceMinor: res.PriceMinor,
		Currency:   res.Currency,
	}, nil
}

func isValidationError(err error) bool {
	return errors.Is(err, domain.ErrInvalidCategoryName) ||
		errors.Is(err, domain.ErrInvalidDescription) ||
		errors.Is(err, domain.ErrInvalidItemTitle) ||
		errors.Is(err, domain.ErrInvalidURL) ||
		errors.Is(err, domain.ErrInvalidPrice) ||
		errors.Is(err, domain.ErrInvalidCurrency) ||
		errors.Is(err, domain.ErrInvalidStore) ||
		errors.Is(err, domain.ErrInvalidNotes) ||
		errors.Is(err, domain.ErrInvalidPagination) ||
		errors.Is(err, domain.ErrInvalidFilter) ||
		errors.Is(err, domain.ErrEmptyImage) ||
		errors.Is(err, domain.ErrImageTooLarge) ||
		errors.Is(err, domain.ErrUnsupportedImageType)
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

func serviceUnavailableProb(ctx context.Context, detail string) generated.ServiceUnavailableApplicationProblemPlusJSONResponse {
	return generated.ServiceUnavailableApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.ServiceUnavailable(detail)),
	)
}

func badGatewayProb(ctx context.Context, detail string) generated.BadGatewayApplicationProblemPlusJSONResponse {
	return generated.BadGatewayApplicationProblemPlusJSONResponse(
		toProblemDetails(ctx, problem.BadGateway(detail)),
	)
}
